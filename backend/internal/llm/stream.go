package llm

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"scc/internal/jsonx"
	"scc/internal/textx"
)

// Causes of a streamed call cut by its timers (R26a); recorded as the
// attempt's error code.
var (
	errFirstActivity = errors.New("first_event_timeout")
	errIdle          = errors.New("idle_timeout")
	errTotal         = errors.New("total_timeout")
)

// watchdog cuts a streamed call that stays silent (R26a): no byte within
// first, or, once text flows, no byte within idle. Thinking may be silent
// before the first text, so idle starts with the text. The total limit is a
// context deadline set by the caller.
type watchdog struct {
	mu          sync.Mutex
	first, idle time.Duration
	cancel      context.CancelCauseFunc
	start, last time.Time
	firstAt     time.Duration
	gotByte     bool
	gotText     bool
	stopped     bool
	timer       *time.Timer
}

func newWatchdog(first, idle time.Duration, cancel context.CancelCauseFunc) *watchdog {
	w := &watchdog{first: first, idle: idle, cancel: cancel, start: time.Now()}
	w.timer = time.AfterFunc(first, w.fire)
	return w
}

// fire runs when the timer ends; a byte that arrived meanwhile re-arms it.
func (w *watchdog) fire() {
	w.mu.Lock()
	if w.stopped {
		w.mu.Unlock()
		return
	}
	var cause error
	switch {
	case !w.gotByte:
		cause = errFirstActivity
	case !w.gotText:
		w.mu.Unlock()
		return // thinking: only the total limit applies
	default:
		if quiet := time.Since(w.last); quiet < w.idle {
			w.timer.Reset(w.idle - quiet)
			w.mu.Unlock()
			return
		}
		cause = errIdle
	}
	w.stopped = true
	w.mu.Unlock()
	w.cancel(cause)
}

// byteSeen records bytes on the wire (pings included).
func (w *watchdog) byteSeen() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.last = time.Now()
	if !w.gotByte {
		w.gotByte = true
		w.firstAt = time.Since(w.start)
		w.timer.Stop()
	}
}

// textSeen records the first text delta: the idle timer starts.
func (w *watchdog) textSeen() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.last = time.Now()
	if !w.gotText {
		w.gotText = true
		w.gotByte = true
		w.timer.Reset(w.idle)
	}
}

// firstByte is how long the first byte took (zero before it).
func (w *watchdog) firstByte() time.Duration {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.firstAt
}

// stop ends the timers.
func (w *watchdog) stop() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stopped = true
	w.timer.Stop()
}

// activity carries, in a request context, the function the middleware calls
// for every byte read: the SDK's decoder drops `ping` events, so only the
// response body sees them.
type activityKey struct{}

func withActivity(ctx context.Context, touch func()) context.Context {
	return context.WithValue(ctx, activityKey{}, touch)
}

// activityMiddleware wraps the response body of requests that carry an
// activity function.
func activityMiddleware(req *http.Request, next option.MiddlewareNext) (*http.Response, error) {
	res, err := next(req)
	if err != nil || res == nil {
		return res, err
	}
	if touch, ok := req.Context().Value(activityKey{}).(func()); ok {
		res.Body = &activityBody{ReadCloser: res.Body, touch: touch}
	}
	return res, nil
}

type activityBody struct {
	io.ReadCloser
	touch func()
}

func (b *activityBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		b.touch()
	}
	return n, err
}

// callStream makes one streamed request: the text goes to the observer as it
// arrives; the attempt is classified like a non-streamed one, plus the
// stream's own failures: timers, an error event, a cut before message_stop.
func (r *Runner) callStream(ctx, stepCtx context.Context, step Step, n int, user string) (Attempt, answer) {
	totalCtx, cancelTotal := context.WithTimeoutCause(stepCtx, r.cfg.Stream.Total, errTotal)
	defer cancelTotal()
	callCtx, cancelCall := context.WithCancelCause(totalCtx)
	defer cancelCall(nil)
	w := newWatchdog(r.cfg.Stream.FirstActivity, r.cfg.Stream.Idle, cancelCall)
	defer w.stop()

	params := Call{
		Model: r.cfg.Model, Effort: r.cfg.Effort, MaxTokens: step.MaxTokens, System: step.System,
		User: user, Schema: step.Schema, Fallback: r.cfg.Fallback,
	}.Params()
	start := time.Now()
	stream := r.cfg.Client.Beta.Messages.NewStreaming(withActivity(callCtx, w.byteSeen), params)
	defer func() { _ = stream.Close() }()

	a := Attempt{Stream: true}
	var (
		text    strings.Builder
		stop    anthropic.BetaStopReason
		details anthropic.BetaRefusalStopDetails
		ended   bool
	)
	for stream.Next() {
		ev := stream.Current()
		switch ev.Type {
		case "message_start":
			a.ServedModel = string(ev.Message.Model)
			a.InputTokens = ev.Message.Usage.InputTokens
		case "content_block_start":
			if ev.ContentBlock.Type == "fallback" {
				a.FallbackUsed = true
				if to := string(ev.ContentBlock.To.Model); to != "" {
					a.ServedModel = to
				}
				step.Observer.Fallback(n, a.ServedModel)
			}
		case "content_block_delta":
			if ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
				w.textSeen()
				text.WriteString(ev.Delta.Text)
				step.Observer.Text(n, ev.Delta.Text)
			}
		case "message_delta":
			stop, details = ev.Delta.StopReason, ev.Delta.StopDetails
			a.OutputTokens = ev.Usage.OutputTokens
		case "message_stop":
			ended = true
		}
	}
	err := stream.Err()
	a.Latency, a.FirstEvent = time.Since(start), w.firstByte()
	var ans answer
	ans.text = text.String()
	a.RawOutput = textx.TruncateBytes(ans.text, MaxRawOutput)

	cause := context.Cause(callCtx)
	switch {
	case ctx.Err() != nil:
		a.Outcome, a.ErrorCode = OutcomeCanceled, "canceled"
	case stepCtx.Err() != nil:
		a.Outcome, a.ErrorCode = OutcomeTimeout, "step_timeout"
		ans.stepExpired = true
	case errors.Is(cause, errFirstActivity), errors.Is(cause, errIdle), errors.Is(cause, errTotal):
		a.Outcome, a.ErrorCode = OutcomeTimeout, cause.Error()
	case err != nil:
		ans.retryAfter = classifyStream(err, &a)
	case !ended:
		// The connection ended without message_stop: never a valid end.
		a.Outcome, a.ErrorCode = OutcomeRetryable, "stream_incomplete"
	default:
		a.HTTPStatus = http.StatusOK
		r.finish(&a, &ans, step, stop, string(details.Category))
	}
	return a, ans
}

// classifyStream sorts an error of a stream. An error event in the middle
// of a stream arrives after the 200 status: it is sorted by its type.
func classifyStream(err error, a *Attempt) time.Duration {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode >= 400 {
		return classify(err, a)
	}
	a.HTTPStatus = apiErr.StatusCode
	a.ErrorCode = string(apiErr.Type())
	switch a.ErrorCode {
	case "invalid_request_error", "permission_error", "not_found_error", "request_too_large":
		a.Outcome = OutcomeRejected
	case "authentication_error":
		a.Outcome, a.HTTPStatus = OutcomeRejected, http.StatusUnauthorized
	default: // overloaded_error, api_error, rate_limit_error, timeout_error, ...
		a.Outcome = OutcomeRetryable
	}
	return 0
}

// finish classifies a complete answer by its stop reason (shared by the
// streamed and the plain call).
func (r *Runner) finish(a *Attempt, ans *answer, step Step, stop anthropic.BetaStopReason, refusalCategory string) {
	a.StopReason = string(stop)
	switch stop {
	case anthropic.BetaStopReasonRefusal:
		a.Outcome = OutcomeRefusal
		a.RefusalCategory = refusalCategory
		if a.RefusalCategory == "" {
			a.RefusalCategory = "unspecified"
		}
	case anthropic.BetaStopReasonMaxTokens:
		// Even a complete-looking output is not used (R26c).
		a.Outcome = OutcomeMaxTokens
		a.Issues = []jsonx.Issue{{Code: CodeTruncated, Params: map[string]any{"max_tokens": step.MaxTokens}}}
	case anthropic.BetaStopReasonEndTurn:
		v := step.Validate(ans.text)
		switch {
		case len(v.Issues) > 0:
			a.Outcome, a.Issues = OutcomeInvalid, v.Issues
		case v.Final:
			a.Outcome, ans.value = OutcomeUninterpretable, v.Value
		default:
			a.Outcome, ans.value = OutcomeValid, v.Value
		}
	default:
		a.Outcome = OutcomeInvalid
		a.Issues = []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"stop_reason": a.StopReason}}}
	}
}
