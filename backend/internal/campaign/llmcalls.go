package campaign

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
)

// LLMCall is one recorded model call as the campaign page shows it (R32d):
// what the model produced and what the validators said about it. The raw
// output is data: the page prints it as text (R30b).
type LLMCall struct {
	ID               string          `json:"id"`
	Step             string          `json:"step"`
	RunID            string          `json:"run_id"`
	Attempt          int             `json:"attempt"`
	Kind             string          `json:"kind"`
	Outcome          string          `json:"outcome"`
	Provider         string          `json:"provider"`
	PromptVersion    string          `json:"prompt_version"`
	Model            string          `json:"model"`
	ServedModel      *string         `json:"served_model"`
	FallbackUsed     bool            `json:"fallback_used"`
	Effort           string          `json:"effort"`
	Stream           bool            `json:"stream"`
	LatencyMS        int64           `json:"latency_ms"`
	FirstEventMS     *int64          `json:"first_event_ms"`
	HTTPStatus       *int            `json:"http_status"`
	InputTokens      *int64          `json:"input_tokens"`
	OutputTokens     *int64          `json:"output_tokens"`
	StopReason       *string         `json:"stop_reason"`
	RefusalCategory  *string         `json:"refusal_category"`
	ErrorCode        *string         `json:"error_code"`
	ValidationErrors json.RawMessage `json:"validation_errors"`
	RawOutput        *string         `json:"raw_output"`
	CreatedAt        time.Time       `json:"created_at"`
}

// LLMCalls lists every recorded model call of a campaign, oldest first.
func (s *Service) LLMCalls(ctx context.Context, id string) ([]LLMCall, error) {
	var exists bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM campaigns WHERE id = $1)`, id).Scan(&exists); err != nil {
		return nil, fmt.Errorf("llm calls: %w", err)
	}
	if !exists {
		return nil, apperr.New(apperr.NotFound, "campaign not found")
	}
	rows, err := s.db.Query(ctx, `SELECT id::text, step, run_id::text, attempt, kind, outcome, provider, prompt_version,
			model, served_model, fallback_used, effort, stream, latency_ms, first_event_ms, http_status,
			input_tokens, output_tokens, stop_reason, refusal_category, error_code,
			coalesce(validation_errors, '[]'::jsonb), raw_output, created_at
		FROM llm_calls WHERE campaign_id = $1 ORDER BY created_at, attempt`, id)
	if err != nil {
		return nil, fmt.Errorf("llm calls: %w", err)
	}
	calls, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (LLMCall, error) {
		var c LLMCall
		err := row.Scan(&c.ID, &c.Step, &c.RunID, &c.Attempt, &c.Kind, &c.Outcome, &c.Provider, &c.PromptVersion,
			&c.Model, &c.ServedModel, &c.FallbackUsed, &c.Effort, &c.Stream, &c.LatencyMS, &c.FirstEventMS, &c.HTTPStatus,
			&c.InputTokens, &c.OutputTokens, &c.StopReason, &c.RefusalCategory, &c.ErrorCode,
			&c.ValidationErrors, &c.RawOutput, &c.CreatedAt)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("llm calls: %w", err)
	}
	return calls, nil
}
