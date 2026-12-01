package llm

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/textx"
)

// Outcomes of one attempt, as stored in llm_calls.outcome.
const (
	OutcomeValid           = "valid"
	OutcomeInvalid         = "invalid"
	OutcomeUninterpretable = "uninterpretable"
	OutcomeRefusal         = "refusal"
	OutcomeMaxTokens       = "max_tokens"
	OutcomeRetryable       = "retryable_error"
	OutcomeTimeout         = "timeout"
	OutcomeRejected        = "rejected"
	OutcomeCanceled        = "canceled"
)

// Attempt kinds, as stored in llm_calls.kind.
const (
	KindInitial = "initial"
	KindRetry   = "retry"
	KindRepair  = "repair"
)

// CodeTruncated is the field code of an output cut at max_tokens; a partial
// output is never used (R26c).
const CodeTruncated = "OUTPUT_TRUNCATED"

// Budgets of one step (D6): at most 2 retries for transient errors and at
// most 2 repairs for invalid output, never more than 5 calls in all.
const (
	MaxRetries = 2
	MaxRepairs = 2
	MaxCalls   = 5
)

// Default timeouts (R26a). The generation lease of a campaign (120 s) is
// longer than a step, so a lease never expires under a running step.
const (
	DefaultCallTimeout = 30 * time.Second
	DefaultStepTimeout = 100 * time.Second
)

// MaxRawOutput bounds the output stored for audit (llm_calls.raw_output).
const MaxRawOutput = 64 << 10

// RecordTimeout bounds the write of one attempt; it runs on a context that
// is not canceled with the request (R32), so it needs its own limit.
const RecordTimeout = 5 * time.Second

// Observer follows a streamed step (content, R7): the start of every call,
// its text as it arrives, a hand-over to the fallback model and every
// finished attempt. A nil Observer means a call without streaming.
type Observer interface {
	// Call is called before call n; wait is the backoff that preceded it.
	Call(n int, kind string, wait time.Duration)
	// Text delivers the next piece of the model's text of call n.
	Text(n int, delta string)
	// Fallback reports that the fallback model continues call n.
	Fallback(n int, servedModel string)
	// Done reports the recorded attempt n, whatever its outcome.
	Done(n int, a Attempt)
}

// StreamTimers bound a streamed call (R26a): the first byte, the silence
// between bytes once text flows (thinking may be silent before it) and the
// whole call.
type StreamTimers struct {
	FirstActivity time.Duration
	Idle          time.Duration
	Total         time.Duration
}

// DefaultStreamTimers are R26a's values.
var DefaultStreamTimers = StreamTimers{FirstActivity: 20 * time.Second, Idle: 15 * time.Second, Total: 90 * time.Second}

// Step is one structured-output step (segment or content). The llm package
// knows nothing about the domain: the caller builds the prompt envelope and
// validates the output.
type Step struct {
	Name          string // "segment" or "content"
	PromptVersion string
	System        string
	Schema        map[string]any
	MaxTokens     int64
	// Envelope returns the user message for the first call (repair == nil)
	// and for each repair.
	Envelope func(repair *Repair) (string, error)
	// Validate checks the model output. It is mandatory: no output is used
	// without it (R30a).
	Validate func(output string) Verdict
	// Observer, when set, makes every call a stream and follows it.
	Observer Observer
}

// Repair is the feedback of a repair call: the rejected output and the issues
// the validator found, with JSON pointers (R25a).
type Repair struct {
	Round          int
	PreviousOutput string
	Issues         []jsonx.Issue
}

// Verdict is the validator's answer. Issues mean invalid (a repair follows);
// Final means a valid but final answer such as "uninterpretable", which is
// never repaired (D5).
type Verdict struct {
	Issues []jsonx.Issue
	Final  bool
	Value  any
}

// Attempt is one call, recorded in llm_calls whatever its outcome.
type Attempt struct {
	ID              string
	RunID           string
	Step            string
	Number          int
	Kind            string
	Provider        string
	PromptVersion   string
	Model           string
	ServedModel     string
	FallbackUsed    bool
	Effort          string
	Stream          bool
	Latency         time.Duration
	FirstEvent      time.Duration // streamed calls: until the first byte
	HTTPStatus      int
	InputTokens     int64
	OutputTokens    int64
	StopReason      string
	RefusalCategory string
	Outcome         string
	ErrorCode       string
	Issues          []jsonx.Issue
	RawOutput       string
}

// Recorder stores an attempt. The runner calls it with a context that is not
// canceled when the client goes away, so every attempt is recorded (R32).
type Recorder func(ctx context.Context, a Attempt) error

// Result is a step that ended with a usable answer.
type Result struct {
	RunID        string
	Attempts     int
	CallID       string // the attempt whose output was accepted
	Output       string
	Value        any
	Final        bool
	ServedModel  string
	FallbackUsed bool
}

// FailureKind classifies a step that ended without a usable answer.
type FailureKind string

// Failure kinds; the campaign service maps them to API error codes.
const (
	FailOutputInvalid FailureKind = "output_invalid"
	FailRefused       FailureKind = "refused"
	FailUnavailable   FailureKind = "unavailable"
	FailTimeout       FailureKind = "timeout"
	FailRejected      FailureKind = "rejected"
	FailAuth          FailureKind = "auth"
	FailCanceled      FailureKind = "canceled"
)

// Failure is the error of a step that produced no usable answer.
type Failure struct {
	Kind            FailureKind
	Attempts        int
	Issues          []jsonx.Issue // the last attempt's issues (output_invalid)
	RefusalCategory string
	HTTPStatus      int
}

func (f *Failure) Error() string {
	return "llm step failed: " + string(f.Kind) + " after " + strconv.Itoa(f.Attempts) + " call(s)"
}

// Config configures a Runner.
type Config struct {
	Client   anthropic.Client
	Provider string // "mock" or "claude"
	Model    string
	Effort   string
	Fallback bool
	// CallTimeout bounds one call, StepTimeout the whole step; zero means the
	// defaults.
	CallTimeout time.Duration
	StepTimeout time.Duration
	// Stream bounds streamed calls; zero values mean DefaultStreamTimers.
	Stream StreamTimers
	// Backoff is the wait before retry n (1-based) when the response names
	// no longer retry-after; nil means 1 s, 2 s with ±20% jitter.
	Backoff func(n int) time.Duration
}

// Runner runs steps: calls, retries, repairs and the call budget (D6).
type Runner struct {
	cfg Config
}

// NewRunner returns a runner.
func NewRunner(cfg Config) *Runner {
	if cfg.CallTimeout <= 0 {
		cfg.CallTimeout = DefaultCallTimeout
	}
	if cfg.StepTimeout <= 0 {
		cfg.StepTimeout = DefaultStepTimeout
	}
	if cfg.Stream.FirstActivity <= 0 {
		cfg.Stream.FirstActivity = DefaultStreamTimers.FirstActivity
	}
	if cfg.Stream.Idle <= 0 {
		cfg.Stream.Idle = DefaultStreamTimers.Idle
	}
	if cfg.Stream.Total <= 0 {
		cfg.Stream.Total = DefaultStreamTimers.Total
	}
	return &Runner{cfg: cfg}
}

// Provider returns the resolved provider ("mock" or "claude").
func (r *Runner) Provider() string { return r.cfg.Provider }

// Model returns the requested model.
func (r *Runner) Model() string { return r.cfg.Model }

// Run executes a step: the first call, then retries of transient errors and
// repairs of invalid output, within the budgets of D6 and the step timeout.
// Every call is recorded; a step that ends without a usable answer returns a
// *Failure.
func (r *Runner) Run(ctx context.Context, step Step, rec Recorder) (Result, error) {
	if step.Envelope == nil || step.Validate == nil {
		return Result{}, errors.New("llm: a step needs an envelope and a validator")
	}
	stepCtx, cancel := context.WithTimeout(ctx, r.cfg.StepTimeout)
	defer cancel()

	runID := ids.New()
	kind := KindInitial
	var (
		repair           *Repair
		retries, repairs int
		waited           time.Duration
	)
	for n := 1; n <= MaxCalls; n++ {
		user, err := step.Envelope(repair)
		if err != nil {
			return Result{}, fmt.Errorf("llm: build the %s envelope: %w", step.Name, err)
		}
		var (
			a   Attempt
			ans answer
		)
		countCall(ctx)
		if step.Observer != nil {
			step.Observer.Call(n, kind, waited)
			a, ans = r.callStream(ctx, stepCtx, step, n, user)
		} else {
			a, ans = r.call(ctx, stepCtx, step, user)
		}
		a.ID, a.RunID, a.Number, a.Kind = ids.New(), runID, n, kind
		a.Step, a.Provider, a.PromptVersion = step.Name, r.cfg.Provider, step.PromptVersion
		a.Model, a.Effort = r.cfg.Model, r.cfg.Effort
		// Recorded even when the client is gone, but never without a bound.
		recCtx, cancelRec := context.WithTimeout(context.WithoutCancel(ctx), RecordTimeout)
		err = rec(recCtx, a)
		cancelRec()
		if err != nil {
			return Result{}, fmt.Errorf("llm: record call: %w", err)
		}
		if step.Observer != nil {
			step.Observer.Done(n, a)
		}
		fail := func(k FailureKind) (Result, error) {
			f := &Failure{Kind: k, Attempts: n, HTTPStatus: a.HTTPStatus, RefusalCategory: a.RefusalCategory}
			if k == FailOutputInvalid {
				f.Issues = a.Issues
			}
			return Result{}, f
		}

		switch a.Outcome {
		case OutcomeValid, OutcomeUninterpretable:
			return Result{
				RunID: runID, Attempts: n, CallID: a.ID, Output: ans.text, Value: ans.value,
				Final: a.Outcome == OutcomeUninterpretable, ServedModel: a.ServedModel, FallbackUsed: a.FallbackUsed,
			}, nil
		case OutcomeInvalid, OutcomeMaxTokens:
			if repairs == MaxRepairs {
				return fail(FailOutputInvalid)
			}
			repairs++
			repair = &Repair{Round: repairs, PreviousOutput: ans.text, Issues: a.Issues}
			kind, waited = KindRepair, 0
		case OutcomeRefusal:
			return fail(FailRefused)
		case OutcomeCanceled:
			return fail(FailCanceled)
		case OutcomeRejected:
			if a.HTTPStatus == http.StatusUnauthorized {
				return fail(FailAuth)
			}
			return fail(FailRejected)
		case OutcomeRetryable, OutcomeTimeout:
			giveUp := FailUnavailable
			if a.Outcome == OutcomeTimeout {
				giveUp = FailTimeout
			}
			if ans.stepExpired || retries == MaxRetries {
				return fail(giveUp)
			}
			retries++
			wait := r.backoff(retries)
			if ans.retryAfter > wait {
				wait = ans.retryAfter
			}
			// A retry-after the step cannot honour ends the step now
			// instead of retrying early (R26b).
			if deadline, ok := stepCtx.Deadline(); ok && time.Until(deadline) <= wait {
				return fail(giveUp)
			}
			if err := sleep(stepCtx, wait); err != nil {
				if ctx.Err() != nil {
					return fail(FailCanceled)
				}
				return fail(FailTimeout)
			}
			waited = wait
			kind = KindRetry
		}
	}
	return Result{}, &Failure{Kind: FailUnavailable, Attempts: MaxCalls}
}

// answer is what the loop needs from one call beyond the recorded attempt.
type answer struct {
	text        string
	value       any
	retryAfter  time.Duration
	stepExpired bool
}

// call makes one request and classifies it. ctx is the caller's context
// (canceled when the client goes away), stepCtx carries the step deadline.
func (r *Runner) call(ctx, stepCtx context.Context, step Step, user string) (Attempt, answer) {
	callCtx, cancel := context.WithTimeout(stepCtx, r.cfg.CallTimeout)
	defer cancel()
	params := Call{
		Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
		User: user, Schema: step.Schema, Fallback: r.cfg.Fallback,
	}.Params()

	start := time.Now()
	msg, err := r.cfg.Client.Beta.Messages.New(callCtx, params)
	a := Attempt{Latency: time.Since(start)}
	var ans answer
	if err != nil {
		switch {
		case ctx.Err() != nil:
			a.Outcome, a.ErrorCode = OutcomeCanceled, "canceled"
		case stepCtx.Err() != nil:
			a.Outcome, a.ErrorCode = OutcomeTimeout, "step_timeout"
			ans.stepExpired = true
		case callCtx.Err() != nil:
			a.Outcome, a.ErrorCode = OutcomeTimeout, "call_timeout"
		default:
			ans.retryAfter = classify(err, &a)
		}
		return a, ans
	}

	a.HTTPStatus = http.StatusOK
	a.InputTokens, a.OutputTokens = msg.Usage.InputTokens, msg.Usage.OutputTokens
	a.StopReason = string(msg.StopReason)
	a.ServedModel = string(msg.Model)
	var text strings.Builder
	for _, b := range msg.Content {
		switch b.Type {
		case "text":
			text.WriteString(b.Text)
		case "fallback":
			// The answer after this block comes from the fallback model.
			a.FallbackUsed = true
			if to := string(b.To.Model); to != "" {
				a.ServedModel = to
			}
		}
	}
	ans.text = text.String()
	a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)

	r.finish(&a, &ans, step, msg.StopReason, string(msg.StopDetails.Category))
	return a, ans
}

// classify sorts an HTTP or transport error (D6, R26b, R26d): 408, 409, 429
// and 5xx (529 included) are transient; every other status is final.
// Transport errors are transient. It returns the server's retry-after.
func classify(err error, a *Attempt) time.Duration {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		a.Outcome, a.ErrorCode = OutcomeRetryable, "connection"
		return 0
	}
	a.HTTPStatus = apiErr.StatusCode
	a.ErrorCode = string(apiErr.Type())
	if a.ErrorCode == "" {
		a.ErrorCode = "http_" + strconv.Itoa(apiErr.StatusCode)
	}
	switch s := apiErr.StatusCode; {
	case s == http.StatusRequestTimeout, s == http.StatusConflict, s == http.StatusTooManyRequests, s >= 500:
		a.Outcome = OutcomeRetryable
	default:
		a.Outcome = OutcomeRejected
		return 0
	}
	if apiErr.Response == nil {
		return 0
	}
	return retryAfterAt(apiErr.Response.Header, time.Now())
}

// retryAfterLimit only keeps a huge retry-after from overflowing a Duration.
// It is not a cap on what is honoured: the step timeout is far shorter, and a
// wait that does not fit into the rest of the step ends the step (Run).
const retryAfterLimit = time.Hour

// retryAfterAt reads the server's wait (RFC 9110 §10.2.3): retry-after-ms or
// retry-after in whole milliseconds or seconds, or retry-after as an HTTP
// date relative to now. Anything else (negative, fractional, "inf") is
// ignored and the backoff applies; a value is never shortened.
func retryAfterAt(h http.Header, now time.Time) time.Duration {
	if d, ok := digits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
		return d
	}
	v := strings.TrimSpace(h.Get("Retry-After"))
	if d, ok := digits(v, time.Second); ok {
		return d
	}
	if t, err := http.ParseTime(v); err == nil {
		return min(max(t.Sub(now), 0), retryAfterLimit)
	}
	return 0
}

// digits parses a non-negative integer count of unit; a number too large
// for a Duration becomes retryAfterLimit.
func digits(v string, unit time.Duration) (time.Duration, bool) {
	if v == "" {
		return 0, false
	}
	for _, c := range v {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n > int64(retryAfterLimit/unit) {
		return retryAfterLimit, true
	}
	return time.Duration(n) * unit, true
}

// backoff is the wait before retry n: the configured function, or 1 s, 2 s
// with ±20% jitter.
func (r *Runner) backoff(n int) time.Duration {
	if r.cfg.Backoff != nil {
		return r.cfg.Backoff(n)
	}
	base := time.Second << (n - 1)
	return base - base/5 + time.Duration(rand.Int64N(int64(base)*2/5+1))
}

// sleep waits on a timer, or until ctx ends.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
