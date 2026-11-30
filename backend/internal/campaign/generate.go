package campaign

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/metrics"
	"scc/internal/segment"
)

// cleanupTimeout bounds the work done after the client may have left.
const cleanupTimeout = 5 * time.Second

// LeaseDuration is the generation lease in seconds (R33d). It outlasts a
// whole LLM step (llm.DefaultStepTimeout), so a running step never loses its
// lease; a crashed api frees the campaign when it expires.
const LeaseDuration = 120

// LLMInfo describes how an LLM-made version was produced.
type LLMInfo struct {
	Attempts     int    `json:"attempts"`
	Provider     string `json:"provider"`
	Model        string `json:"model"`
	ServedModel  string `json:"served_model"`
	FallbackUsed bool   `json:"fallback_used"`
}

// GenerateSegment asks the LLM for the audience rule of the campaign's brief
// (R2) at the version the client saw:
//  1. take the generation lease with one conditional UPDATE (version, status
//     and a free lease); a stale version never reaches the LLM;
//  2. run the step with no transaction open; every call is recorded;
//  3. store a valid rule with a CAS on the version and the lease token; an
//     edit made meanwhile wins and the result is discarded (D13).
//
// A failure or an uninterpretable brief releases the lease and changes
// nothing else.
func (s *Service) GenerateSegment(ctx context.Context, id string, version int) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	if s.runner == nil {
		return Detail{}, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
	}
	v, err := s.catalog.Validator(ctx)
	if err != nil {
		return Detail{}, err
	}
	token := ids.New()
	l, err := acquireLease(ctx, s.db, id, version, token)
	if err != nil {
		return Detail{}, err
	}
	brief := l.brief
	// The lease is released whatever happens to the request (the client may
	// be gone), within a bound; the CAS below releases it in the same
	// statement on success.
	release := func() { s.release(ctx, id, token) }

	res, err := s.runner.Run(ctx, SegmentStep(v, brief), s.recorder(id))
	if err != nil {
		release()
		return Detail{}, s.ran("segment", llmError(err))
	}
	rule, _ := res.Value.(segment.Rule)
	if res.Final {
		release()
		return Detail{}, s.ran("segment", apperr.New(apperr.SegmentUninterpretable, "the brief could not be turned into an audience rule").
			With("reason", rule.Reason).With("unmapped", rule.Unmapped))
	}
	_ = s.ran("segment", nil)

	var d Detail
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		callID := res.CallID
		sv := SegmentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Rule: rule}
		if _, err := editLeased(ctx, tx, id, version, token, []assign{setSegmentVersion(sv.ID)}); err != nil {
			return err
		}
		counts, err := segment.Count(ctx, tx, rule)
		if err != nil {
			return err
		}
		sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
		if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
			return err
		}
		d, err = s.detail(ctx, tx, id)
		return err
	})
	if err != nil {
		release()
		return Detail{}, err
	}
	return d, nil
}

// release frees a generation lease within a bound, even when the client is
// gone.
func (s *Service) release(ctx context.Context, id, token string) {
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()
	_ = releaseLease(rctx, s.db, id, token)
}

// recorder writes every attempt of a step to llm_calls (R32).
func (s *Service) recorder(campaignID string) llm.Recorder {
	return func(ctx context.Context, a llm.Attempt) error {
		if err := insertLLMCall(ctx, s.db, campaignID, a); err != nil {
			return err
		}
		s.metrics.Recorded(metrics.Call{
			Step: a.Step, Kind: a.Kind, Outcome: a.Outcome, Latency: a.Latency, FirstEvent: a.FirstEvent,
			InputTokens: int(a.InputTokens), Output: int(a.OutputTokens), Fallback: a.FallbackUsed,
		})
		return nil
	}
}

// ran counts a finished run of step: "ok", or the code it ended with.
func (s *Service) ran(step string, err error) error {
	result := "ok"
	if err != nil {
		result = "error"
		var ae *apperr.Error
		if errors.As(err, &ae) {
			result = ae.Code
		}
	}
	s.metrics.Run(step, result)
	return err
}

// llmError maps a failed step to its API code (R26f). The raw output never
// goes to the client; the last attempt's issues do (R25c).
func llmError(err error) error {
	var f *llm.Failure
	if !errors.As(err, &f) {
		return err
	}
	switch f.Kind {
	case llm.FailOutputInvalid:
		return apperr.New(apperr.LLMOutputInvalid, "the model produced no valid output").
			With("attempts", f.Attempts).WithFields(Fields(f.Issues))
	case llm.FailRefused:
		return apperr.New(apperr.LLMRefused, "the model declined the request").With("category", f.RefusalCategory)
	case llm.FailTimeout:
		return apperr.New(apperr.LLMTimeout, "the model did not answer in time").With("attempts", f.Attempts)
	case llm.FailRejected:
		return apperr.New(apperr.LLMRequestRejected, "the LLM API rejected the request").With("status", f.HTTPStatus)
	case llm.FailAuth:
		return apperr.New(apperr.LLMAuthFailed, "the LLM API key was not accepted")
	case llm.FailCanceled:
		return context.Canceled
	default:
		return apperr.New(apperr.LLMUnavailable, "the LLM API is unavailable").
			With("attempts", f.Attempts).With("status", f.HTTPStatus)
	}
}

// SegmentMaxTokens bounds the segment answer, thinking included (phase 4
// plan, decision 6).
const SegmentMaxTokens = 16000

// envelope is the user message: the brief as data (so text in it cannot
// change the prompt's structure) and, on a repair, the rejected output with
// its issues (R25a).
type envelope struct {
	Brief  string       `json:"brief"`
	Repair *repairInput `json:"repair,omitempty"`
}

type repairInput struct {
	Round          int           `json:"round"`
	PreviousOutput string        `json:"previous_output"`
	Errors         []jsonx.Issue `json:"errors"`
}

func marshalEnvelope(e any) (string, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(e); err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(b.Bytes())), nil
}

// SegmentStep is the segment.v1 step for a brief: the prompt, the schema sent
// to the model, the JSON envelope and the validator every answer must pass.
// Only the brief, the schema and its allowed values reach the model (R30d).
func SegmentStep(v *segment.Validator, brief string) llm.Step {
	return llm.Step{
		Name:          "segment",
		PromptVersion: llm.PromptSegmentV1,
		System:        llm.Prompt(llm.PromptSegmentV1),
		Schema:        segment.APISchema(v.CityCodes()),
		MaxTokens:     SegmentMaxTokens,
		Envelope: func(r *llm.Repair) (string, error) {
			e := envelope{Brief: brief}
			if r != nil {
				e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
			}
			return marshalEnvelope(e)
		},
		Validate: func(out string) llm.Verdict {
			rule, issues := v.Parse([]byte(out))
			if len(issues) > 0 {
				return llm.Verdict{Issues: issues}
			}
			return llm.Verdict{Value: rule, Final: rule.Status == segment.StatusUninterpretable}
		},
	}
}
