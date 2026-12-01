package llm_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/campaign"
	"scc/internal/content"
	"scc/internal/llm"
	"scc/internal/mockllm"
	"scc/internal/testkit"
)

// tape records what a streamed step shows the user.
type tape struct {
	mu        sync.Mutex
	start     time.Time
	calls     []string
	text      map[int]*strings.Builder
	deltas    map[int]int
	firstText time.Duration
	fallbacks []string
	done      []llm.Attempt
	onText    func()
}

func newTape() *tape {
	return &tape{start: time.Now(), text: map[int]*strings.Builder{}, deltas: map[int]int{}}
}

func (tp *tape) Call(n int, kind string, _ time.Duration) {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	tp.calls = append(tp.calls, kind)
}

func (tp *tape) Text(n int, d string) {
	tp.mu.Lock()
	if tp.text[n] == nil {
		tp.text[n] = &strings.Builder{}
	}
	if tp.firstText == 0 {
		tp.firstText = time.Since(tp.start)
	}
	tp.text[n].WriteString(d)
	tp.deltas[n]++
	f := tp.onText
	tp.mu.Unlock()
	if f != nil {
		f()
	}
}

func (tp *tape) Fallback(_ int, m string) {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	tp.fallbacks = append(tp.fallbacks, m)
}

func (tp *tape) Done(_ int, a llm.Attempt) {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	tp.done = append(tp.done, a)
}

func (tp *tape) textOf(n int) string {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	if tp.text[n] == nil {
		return ""
	}
	return tp.text[n].String()
}

var contentEnv = content.Env{
	SMS:   content.Bounds{"first_name": 40, "last_name": 9, "city": 10},
	Email: content.Bounds{"first_name": 40, "last_name": 9, "city": 10},
}

func runContent(ctx context.Context, t *testing.T, o testkit.Options, brief string, tp *tape) (llm.Result, *harness, error) {
	t.Helper()
	h := &harness{}
	o.OnRequest = h.onRequest
	r := testkit.NewRunner(testkit.StartMockLLM(t, o), o)
	step := campaign.ContentStep(contentEnv, brief, "city in [istanbul]", []string{"sms", "email"}, nil, tp)
	res, err := r.Run(ctx, step, h.record)
	return res, h, err
}

// R7d, R26b: an error event in the middle of a stream discards that draft
// and the call is retried; the user saw text of the discarded draft.
func TestStreamErrorMidwayIsRetried(t *testing.T) {
	tp := newTape()
	res, h, err := runContent(context.Background(), t, testkit.Options{Scenario: "stream_error_once"}, sampleBrief, tp)
	if err != nil || res.Attempts != 2 {
		t.Fatalf("run: %+v %v", res, err)
	}
	if !equal(tp.calls, []string{llm.KindInitial, llm.KindRetry}) {
		t.Errorf("calls = %v", tp.calls)
	}
	if a := h.attempts[0]; a.Outcome != llm.OutcomeRetryable || a.ErrorCode != "overloaded_error" || !a.Stream {
		t.Errorf("first attempt = %s %s stream=%v", a.Outcome, a.ErrorCode, a.Stream)
	}
	if tp.textOf(1) == "" {
		t.Error("no draft text before the error")
	}
}

func TestPersistentStreamErrorGivesUp(t *testing.T) {
	_, _, err := runContent(context.Background(), t, testkit.Options{Scenario: "stream_error"}, sampleBrief, newTape())
	if f := failure(t, err); f.Kind != llm.FailUnavailable || f.Attempts != 3 {
		t.Fatalf("failure = %+v", f)
	}
}

// A connection cut before message_stop is not a clean end: the text is never
// validated, the call is retried.
func TestCutStreamIsNotAValidEnd(t *testing.T) {
	_, h, err := runContent(context.Background(), t, testkit.Options{Scenario: "cut"}, sampleBrief, newTape())
	if f := failure(t, err); f.Kind != llm.FailUnavailable || f.Attempts != 3 {
		t.Fatalf("failure = %+v", f)
	}
	for _, a := range h.attempts {
		if a.Outcome != llm.OutcomeRetryable || a.ErrorCode != "stream_incomplete" {
			t.Errorf("attempt %d: %s %s", a.Number, a.Outcome, a.ErrorCode)
		}
	}
}

// R26a: first byte, idle and total limits of a stream; pings count as
// activity, silent thinking before the first text does not trip the idle
// limit.
func TestStreamTimers(t *testing.T) {
	for _, c := range []struct {
		name     string
		scenario string
		delay    time.Duration
		timers   llm.StreamTimers
		code     string // "" means success
	}{
		{"no first byte", "slow_stream", 2 * time.Second, llm.StreamTimers{FirstActivity: 300 * time.Millisecond, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, "first_event_timeout"},
		{"stalls after text", "stall", 2 * time.Second, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, "idle_timeout"},
		{"pings keep it alive", "ping_gap", 2 * time.Second, llm.StreamTimers{FirstActivity: time.Second, Idle: time.Second, Total: 5 * time.Second}, ""},
		{"silent thinking is not idle", "slow_thinking", 800 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 5 * time.Second}, ""},
		{"too long in all", "slow_thinking", 1500 * time.Millisecond, llm.StreamTimers{FirstActivity: time.Second, Idle: 300 * time.Millisecond, Total: 600 * time.Millisecond}, "total_timeout"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			start := time.Now()
			res, h, err := runContent(context.Background(), t, testkit.Options{
				Scenario: c.scenario, SlowDelay: c.delay, Stream: c.timers, StepTimeout: 10 * time.Second,
			}, sampleBrief, newTape())
			if c.code == "" {
				if err != nil || res.Attempts != 1 {
					t.Fatalf("want success in one call: %+v %v", res, err)
				}
				return
			}
			if f := failure(t, err); f.Kind != llm.FailTimeout {
				t.Fatalf("failure = %+v", f)
			}
			if a := h.attempts[0]; a.Outcome != llm.OutcomeTimeout || a.ErrorCode != c.code {
				t.Errorf("first attempt = %s %s, want timeout %s", a.Outcome, a.ErrorCode, c.code)
			}
			if took := time.Since(start); took > 8*time.Second {
				t.Errorf("took %v", took)
			}
		})
	}
}

// R26c: text that streamed before max_tokens is never used; repairs follow.
func TestStreamMaxTokensIsRepaired(t *testing.T) {
	tp := newTape()
	_, _, err := runContent(context.Background(), t, testkit.Options{Scenario: "max_tokens"}, sampleBrief, tp)
	f := failure(t, err)
	if f.Kind != llm.FailOutputInvalid || f.Attempts != 3 || !hasIssue(f.Issues, llm.CodeTruncated) {
		t.Fatalf("failure = %+v", f)
	}
	if tp.textOf(1) == "" {
		t.Error("nothing streamed before max_tokens")
	}
}

// R7c, R26c: a refusal in the middle of a stream ends the step; the partial
// text the user saw is not kept.
func TestStreamRefusalStops(t *testing.T) {
	tp := newTape()
	res, _, err := runContent(context.Background(), t, testkit.Options{Scenario: "refusal"}, sampleBrief, tp)
	if f := failure(t, err); f.Kind != llm.FailRefused || f.Attempts != 1 {
		t.Fatalf("failure = %+v", f)
	}
	if tp.textOf(1) == "" || res.Output != "" {
		t.Fatalf("partial text %q, output %q", tp.textOf(1), res.Output)
	}
}

// R26e, Y13: the client leaves in the middle: the stream is closed at once,
// the attempt is recorded as canceled.
func TestStreamCanceledMidway(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tp := newTape()
	var once sync.Once
	tp.onText = func() { once.Do(cancel) }
	start := time.Now()
	_, h, err := runContent(ctx, t, testkit.Options{ChunkDelay: 50 * time.Millisecond}, sampleBrief, tp)
	if f := failure(t, err); f.Kind != llm.FailCanceled || f.Attempts != 1 {
		t.Fatalf("failure = %+v", f)
	}
	if len(h.attempts) != 1 || h.attempts[0].Outcome != llm.OutcomeCanceled || h.deadCtx {
		t.Fatalf("attempts %+v (recorded with a canceled context: %v)", h.attempts, h.deadCtx)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("cancellation took %v", took)
	}
}

// R7b: with the mock, text arrives early and in many pieces, and the pieces
// add up to the validated answer.
func TestStreamDeliversEarlyAndOften(t *testing.T) {
	tp := newTape()
	res, h, err := runContent(context.Background(), t, testkit.Options{ChunkDelay: 5 * time.Millisecond}, sampleBrief, tp)
	if err != nil || res.Attempts != 1 {
		t.Fatalf("run: %+v %v", res, err)
	}
	if tp.deltas[1] < 5 || tp.firstText > time.Second {
		t.Fatalf("%d deltas, first after %v", tp.deltas[1], tp.firstText)
	}
	if tp.textOf(1) != res.Output {
		t.Fatalf("the streamed text differs from the validated output")
	}
	if a := h.attempts[0]; !a.Stream || a.FirstEvent <= 0 || a.Outcome != llm.OutcomeValid {
		t.Fatalf("attempt = %+v", a)
	}
}

// Decision 3: a refusal answered by the fallback model in the same stream;
// the text after the hand-over continues the draft.
func TestStreamFallback(t *testing.T) {
	tp := newTape()
	res, _, err := runContent(context.Background(), t, testkit.Options{Scenario: "fallback", Fallback: true}, sampleBrief, tp)
	if err != nil || !res.FallbackUsed || res.ServedModel != mockllm.FallbackModel {
		t.Fatalf("run: %+v %v", res, err)
	}
	if len(tp.fallbacks) != 1 || tp.fallbacks[0] != mockllm.FallbackModel {
		t.Fatalf("fallbacks = %v", tp.fallbacks)
	}
}

// R28e, R7f, R30d, D30: the content request on the wire is the golden one:
// the versioned prompt (content.v2), the stripped schema of the sets asked
// (here the Turkish one), effort, a stream, and an envelope
// with the brief as written (its tone included), the audience summary, the
// limits and, per variable, only the longest length, never a value.
func TestGoldenContentRequest(t *testing.T) {
	res, h, err := runContent(context.Background(), t, testkit.Options{}, sampleBrief, newTape())
	if err != nil || res.Attempts != 1 {
		t.Fatalf("run: %+v %v", res, err)
	}
	var schema map[string]any
	b, _ := json.Marshal(content.SetAPISchema([]string{content.SetTR}))
	_ = json.Unmarshal(b, &schema)
	envelope := `{"brief":"` + sampleBrief + `","audience":"city in [istanbul]","channels":["sms","email"],"sets":["tr"],` +
		`"limits":{"email_body":5000,"email_subject":80,"sms_text":160},` +
		`"variables":[{"name":"first_name","max_length":40},{"name":"last_name","max_length":9},{"name":"city","max_length":10}],` +
		`"sms_footer":""}`
	want := map[string]any{
		"model":      "claude-opus-5-5",
		"max_tokens": float64(campaign.ContentMaxTokens),
		"stream":     true,
		"system":     []any{map[string]any{"type": "text", "text": llm.Prompt(llm.PromptContentV2)}},
		"messages": []any{map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": envelope},
		}}},
		"output_config": map[string]any{
			"effort": "low",
			"format": map[string]any{"type": "json_schema", "schema": schema},
		},
	}
	got, _ := json.Marshal(h.requests[0].raw)
	exp, _ := json.Marshal(want)
	if string(got) != string(exp) {
		t.Fatalf("golden request differs:\n got %s\nwant %s", got, exp)
	}
}

// R26b: in a streamed step too, a 429 before the stream is retried, but not
// before retry-after has passed.
func TestStreamRateLimitHonoursRetryAfter(t *testing.T) {
	res, h, err := runContent(context.Background(), t, testkit.Options{Scenario: "rate_limited_once"}, sampleBrief, newTape())
	if err != nil || res.Attempts != 2 {
		t.Fatalf("run: %+v %v", res, err)
	}
	if !equal(h.kinds(), []string{llm.KindInitial, llm.KindRetry}) || h.attempts[0].HTTPStatus != 429 {
		t.Fatalf("kinds %v, first attempt %+v", h.kinds(), h.attempts[0])
	}
	if gap := h.requests[1].at.Sub(h.requests[0].at); gap < time.Second {
		t.Errorf("retried after %v, before retry-after (1 s)", gap)
	}
}

// D20: a retry-after beyond the rest of the step ends a streamed step at
// once as well.
func TestStreamRetryAfterBeyondTheStepEndsIt(t *testing.T) {
	start := time.Now()
	_, h, err := runContent(context.Background(), t, testkit.Options{Scenario: "rate_limited_long", StepTimeout: 3 * time.Second}, sampleBrief, newTape())
	f := failure(t, err)
	if f.Kind != llm.FailUnavailable || f.Attempts != 1 || f.HTTPStatus != 429 || len(h.requests) != 1 {
		t.Fatalf("failure %+v, requests %d", f, len(h.requests))
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("the step waited %v instead of ending", took)
	}
}

// D30, review V1 #6 and #10: a request with two sets names them in the
// envelope, requires every field of both in a fixed list, and tells the
// model the longest fallback of any language (English "your city" is
// longer than Turkish "şehriniz").
func TestContentRequestWithTwoSets(t *testing.T) {
	env := content.Env{SMS: content.Bounds{"first_name": 5, "city": 3}, Email: content.Bounds{"first_name": 5, "city": 3}}
	step := campaign.ContentStep(env, "Sepet hatırlatması gönder.", "city in [istanbul]", []string{"sms", "email"}, []string{"tr", "en"}, nil)
	required, _ := step.Schema["required"].([]any)
	want := []any{"sms_text", "email_subject", "email_body", "en__sms_text", "en__email_subject", "en__email_body"}
	if len(required) != len(want) {
		t.Fatalf("required %v", required)
	}
	for i := range want {
		if required[i] != want[i] {
			t.Fatalf("required %v, want %v", required, want)
		}
	}
	envelope, err := step.Envelope(nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(envelope, `"sets":["tr","en"]`) || !strings.Contains(envelope, `{"name":"city","max_length":9}`) ||
		!strings.Contains(envelope, `{"name":"first_name","max_length":18}`) {
		t.Fatalf("envelope %s", envelope)
	}
}
