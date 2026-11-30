package llm_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/campaign"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/mockllm"
	"scc/internal/segment"
	"scc/internal/testkit"
)

// The runner is tested through the real SDK against the in-process mock-llm:
// every case also checks the request shape the mock enforces (D6).

var testCities = []segment.City{
	{Code: "istanbul", Display: "İstanbul", Aliases: []string{"Istanbul"}},
	{Code: "ankara", Display: "Ankara"},
	{Code: "izmir", Display: "İzmir", Aliases: []string{"Izmir"}},
}

const (
	sampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
	injection   = "İstanbul'; DROP TABLE users;--"
)

type sent struct {
	at   time.Time
	raw  map[string]any
	user map[string]any // the JSON envelope of the user message
}

type harness struct {
	mu       sync.Mutex
	attempts []llm.Attempt
	requests []sent
	// deadCtx is set when the recorder got an already canceled context.
	deadCtx bool
}

func (h *harness) record(ctx context.Context, a llm.Attempt) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.attempts = append(h.attempts, a)
	if ctx.Err() != nil {
		h.deadCtx = true
	}
	return nil
}

func (h *harness) onRequest(body []byte) {
	var req struct {
		Messages []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"messages"`
	}
	_ = json.Unmarshal(body, &req)
	var user, raw map[string]any
	if len(req.Messages) > 0 && len(req.Messages[0].Content) > 0 {
		_ = json.Unmarshal([]byte(req.Messages[0].Content[0].Text), &user)
	}
	_ = json.Unmarshal(body, &raw)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.requests = append(h.requests, sent{at: time.Now(), raw: raw, user: user})
}

func (h *harness) kinds() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.attempts))
	for i, a := range h.attempts {
		out[i] = a.Kind
	}
	return out
}

func (h *harness) outcomes() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.attempts))
	for i, a := range h.attempts {
		out[i] = a.Outcome
	}
	return out
}

func runStep(t *testing.T, o testkit.Options, brief string) (llm.Result, *harness, error) {
	t.Helper()
	h := &harness{}
	o.OnRequest = h.onRequest
	r := testkit.NewRunner(testkit.StartMockLLM(t, o), o)
	v, err := segment.NewValidator(testCities)
	if err != nil {
		t.Fatal(err)
	}
	res, err := r.Run(context.Background(), campaign.SegmentStep(v, brief), h.record)
	return res, h, err
}

func failure(t *testing.T, err error) *llm.Failure {
	t.Helper()
	var f *llm.Failure
	if !errors.As(err, &f) {
		t.Fatalf("want *llm.Failure, got %v", err)
	}
	return f
}

func hasIssue(issues []jsonx.Issue, code string) bool {
	for _, is := range issues {
		if is.Code == code {
			return true
		}
	}
	return false
}

func equal(a, b []string) bool { return strings.Join(a, ",") == strings.Join(b, ",") }

// R24b, R25a, R25c: every class of broken output is repaired twice with its
// issues fed back, then the step fails with the last attempt's issues. No
// broken output is ever accepted.
func TestBrokenOutputIsRepairedThenRejected(t *testing.T) {
	for _, c := range []struct{ scenario, code, outcome string }{
		{"invalid_json", jsonx.CodeInvalidJSON, llm.OutcomeInvalid},
		{"markdown_fence", jsonx.CodeInvalidJSON, llm.OutcomeInvalid},
		{"extra_text", jsonx.CodeInvalidJSON, llm.OutcomeInvalid},
		{"empty", jsonx.CodeInvalidJSON, llm.OutcomeInvalid},
		{"schema_violation", jsonx.CodeUnknownField, llm.OutcomeInvalid},
		{"empty_rule", segment.CodeEmpty, llm.OutcomeInvalid},
		// A complete, valid JSON cut at max_tokens is still not used (R26c).
		{"max_tokens", llm.CodeTruncated, llm.OutcomeMaxTokens},
	} {
		t.Run(c.scenario, func(t *testing.T) {
			t.Parallel()
			_, h, err := runStep(t, testkit.Options{Scenario: c.scenario}, sampleBrief)
			f := failure(t, err)
			if f.Kind != llm.FailOutputInvalid || f.Attempts != 3 {
				t.Fatalf("failure = %+v, want output_invalid after 3 calls", f)
			}
			if !hasIssue(f.Issues, c.code) {
				t.Errorf("issues %+v lack %s", f.Issues, c.code)
			}
			if k := h.kinds(); !equal(k, []string{llm.KindInitial, llm.KindRepair, llm.KindRepair}) {
				t.Errorf("kinds = %v", k)
			}
			if o := h.outcomes(); !equal(o, []string{c.outcome, c.outcome, c.outcome}) {
				t.Errorf("outcomes = %v", o)
			}
			if len(h.requests) != 3 {
				t.Fatalf("requests = %d", len(h.requests))
			}
			if _, ok := h.requests[0].user["repair"]; ok {
				t.Error("the first call carries repair feedback")
			}
			for i, req := range h.requests[1:] {
				repair, _ := req.user["repair"].(map[string]any)
				errs, _ := repair["errors"].([]any)
				if _, ok := repair["previous_output"].(string); !ok || len(errs) == 0 {
					t.Errorf("repair %d lacks the previous output or its errors: %v", i+1, req.user)
				}
			}
		})
	}
}

// R25b: invalid first, valid after one repair: success, two attempts recorded.
func TestInvalidOnceIsRepaired(t *testing.T) {
	res, h, err := runStep(t, testkit.Options{Scenario: "invalid_json_once"}, sampleBrief)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Attempts != 2 || res.Final {
		t.Fatalf("result = %+v", res)
	}
	if o := h.outcomes(); !equal(o, []string{llm.OutcomeInvalid, llm.OutcomeValid}) {
		t.Errorf("outcomes = %v", o)
	}
	if res.CallID == "" || res.CallID != h.attempts[1].ID {
		t.Errorf("accepted call %q is not the valid attempt", res.CallID)
	}
}

// R26c: a refusal stops the step at once: no retry, no repair; the category
// is recorded.
func TestRefusalIsNotRetried(t *testing.T) {
	_, h, err := runStep(t, testkit.Options{Scenario: "refusal"}, sampleBrief)
	f := failure(t, err)
	if f.Kind != llm.FailRefused || f.Attempts != 1 || f.RefusalCategory == "" {
		t.Fatalf("failure = %+v", f)
	}
	if len(h.requests) != 1 || h.attempts[0].Outcome != llm.OutcomeRefusal || h.attempts[0].RefusalCategory == "" {
		t.Fatalf("requests %d, attempts %+v", len(h.requests), h.attempts)
	}
}

// Decision 3: with the fallback on, a refused request is answered by the
// fallback model in the same call; the answer passes the same validator and
// the serving model is recorded. With the fallback off it is a refusal.
func TestRefusalFallback(t *testing.T) {
	res, h, err := runStep(t, testkit.Options{Scenario: "fallback", Fallback: true}, sampleBrief)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Attempts != 1 || !res.FallbackUsed || res.ServedModel != mockllm.FallbackModel {
		t.Fatalf("result = %+v", res)
	}
	if a := h.attempts[0]; !a.FallbackUsed || a.ServedModel != mockllm.FallbackModel || a.Outcome != llm.OutcomeValid {
		t.Fatalf("attempt = %+v", a)
	}

	_, _, err = runStep(t, testkit.Options{Scenario: "fallback"}, sampleBrief)
	if f := failure(t, err); f.Kind != llm.FailRefused {
		t.Fatalf("fallback off: %+v", f)
	}
}

// R29d: a "_once" scenario breaks the first call of every generation, so the
// recovery shows again when the same brief is generated again.
func TestOnceScenariosRepeatPerGeneration(t *testing.T) {
	for _, scenario := range []string{"invalid_json_once", "sql_injection_once", "rate_limited_once"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			h := &harness{}
			o := testkit.Options{Scenario: scenario, OnRequest: h.onRequest}
			r := testkit.NewRunner(testkit.StartMockLLM(t, o), o)
			v, _ := segment.NewValidator(testCities)
			for i := 1; i <= 2; i++ {
				res, err := r.Run(context.Background(), campaign.SegmentStep(v, sampleBrief), h.record)
				if err != nil || res.Attempts != 2 {
					t.Fatalf("generation %d: %+v %v", i, res, err)
				}
			}
		})
	}
}

// R26b: a 429 is retried, but not before retry-after has passed.
func TestRateLimitHonoursRetryAfter(t *testing.T) {
	res, h, err := runStep(t, testkit.Options{Scenario: "rate_limited_once"}, sampleBrief)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if res.Attempts != 2 || !equal(h.kinds(), []string{llm.KindInitial, llm.KindRetry}) {
		t.Fatalf("attempts %d, kinds %v", res.Attempts, h.kinds())
	}
	if h.attempts[0].HTTPStatus != 429 || h.attempts[0].Outcome != llm.OutcomeRetryable {
		t.Errorf("first attempt = %+v", h.attempts[0])
	}
	if gap := h.requests[1].at.Sub(h.requests[0].at); gap < time.Second {
		t.Errorf("retried after %v, before retry-after (1 s)", gap)
	}
}

// D20: a retry-after that does not fit into the rest of the step (here an
// HTTP date two minutes ahead) ends the step at once; the call is not
// repeated before the server's time.
func TestRetryAfterBeyondTheStepEndsIt(t *testing.T) {
	start := time.Now()
	_, h, err := runStep(t, testkit.Options{Scenario: "rate_limited_long", StepTimeout: 3 * time.Second}, sampleBrief)
	f := failure(t, err)
	if f.Kind != llm.FailUnavailable || f.Attempts != 1 || f.HTTPStatus != 429 || len(h.requests) != 1 {
		t.Fatalf("failure %+v, requests %d", f, len(h.requests))
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("the step waited %v instead of ending", took)
	}
}

// R26b: persistent 529 or 500: at most two retries, then LLM_UNAVAILABLE.
func TestPersistentServerErrorsGiveUp(t *testing.T) {
	for _, c := range []struct {
		scenario string
		status   int
	}{{"overloaded", 529}, {"server_error", 500}, {"rate_limited", 429}} {
		t.Run(c.scenario, func(t *testing.T) {
			t.Parallel()
			_, h, err := runStep(t, testkit.Options{Scenario: c.scenario}, sampleBrief)
			f := failure(t, err)
			if f.Kind != llm.FailUnavailable || f.Attempts != 3 || f.HTTPStatus != c.status {
				t.Fatalf("failure = %+v", f)
			}
			if !equal(h.kinds(), []string{llm.KindInitial, llm.KindRetry, llm.KindRetry}) {
				t.Errorf("kinds = %v", h.kinds())
			}
		})
	}
}

// R26d: a wrong key (401) and a rejected request (400) are never retried and
// never fall back to anything.
func TestAuthAndRejectedRequestsAreNotRetried(t *testing.T) {
	_, h, err := runStep(t, testkit.Options{APIKey: "not-the-mock-key"}, sampleBrief)
	if f := failure(t, err); f.Kind != llm.FailAuth || f.Attempts != 1 || f.HTTPStatus != 401 {
		t.Fatalf("wrong key: %+v", f)
	}
	if len(h.requests) != 0 {
		t.Errorf("the mock answered %d requests with a wrong key", len(h.requests))
	}

	// A schema keyword structured outputs reject (minLength) is a 400.
	h = &harness{}
	o := testkit.Options{OnRequest: h.onRequest}
	r := testkit.NewRunner(testkit.StartMockLLM(t, o), o)
	v, _ := segment.NewValidator(testCities)
	step := campaign.SegmentStep(v, sampleBrief)
	step.Schema = map[string]any{
		"type": "object", "additionalProperties": false, "required": []any{"x"},
		"properties": map[string]any{"x": map[string]any{"type": "string", "minLength": 3}},
	}
	_, err = r.Run(context.Background(), step, h.record)
	if f := failure(t, err); f.Kind != llm.FailRejected || f.Attempts != 1 || f.HTTPStatus != 400 {
		t.Fatalf("rejected request: %+v", f)
	}
	if len(h.attempts) != 1 || h.attempts[0].Outcome != llm.OutcomeRejected {
		t.Fatalf("attempts = %+v", h.attempts)
	}
}

// D6: retries and repairs share one budget of five calls per step.
func TestCallBudgetIsFive(t *testing.T) {
	_, h, err := runStep(t, testkit.Options{Scenario: "flaky"}, sampleBrief)
	f := failure(t, err)
	if f.Attempts != llm.MaxCalls || len(h.requests) != llm.MaxCalls {
		t.Fatalf("calls: failure %d, requests %d, want %d", f.Attempts, len(h.requests), llm.MaxCalls)
	}
	want := []string{llm.KindInitial, llm.KindRetry, llm.KindRepair, llm.KindRetry, llm.KindRepair}
	if !equal(h.kinds(), want) {
		t.Errorf("kinds = %v, want %v", h.kinds(), want)
	}
}

// R26a: a call that does not answer in time is a timeout; the step gives up
// within its own budget.
func TestSlowAnswerTimesOut(t *testing.T) {
	start := time.Now()
	_, h, err := runStep(t, testkit.Options{
		Scenario: "slow", SlowDelay: 10 * time.Second,
		CallTimeout: 200 * time.Millisecond, StepTimeout: 3 * time.Second,
	}, sampleBrief)
	f := failure(t, err)
	if f.Kind != llm.FailTimeout {
		t.Fatalf("failure = %+v", f)
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("the step took %v, over its budget", took)
	}
	for _, o := range h.outcomes() {
		if o != llm.OutcomeTimeout {
			t.Errorf("outcomes = %v", h.outcomes())
			break
		}
	}
}

// R26b: a connection error is transient: two retries, then LLM_UNAVAILABLE;
// every attempt is recorded as a connection failure.
func TestConnectionErrorsAreRetried(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens there any more
	h := &harness{}
	r := testkit.NewRunner(url, testkit.Options{})
	v, _ := segment.NewValidator(testCities)
	_, err := r.Run(context.Background(), campaign.SegmentStep(v, sampleBrief), h.record)
	f := failure(t, err)
	if f.Kind != llm.FailUnavailable || f.Attempts != 3 || f.HTTPStatus != 0 {
		t.Fatalf("failure = %+v", f)
	}
	if !equal(h.kinds(), []string{llm.KindInitial, llm.KindRetry, llm.KindRetry}) {
		t.Errorf("kinds = %v", h.kinds())
	}
	for _, a := range h.attempts {
		if a.Outcome != llm.OutcomeRetryable || a.ErrorCode != "connection" {
			t.Errorf("attempt %d: %s %s", a.Number, a.Outcome, a.ErrorCode)
		}
	}
}

// R26a: when the step's own deadline passes during a call, the step ends at
// once with LLM_TIMEOUT; there is no retry after it.
func TestStepTimeoutEndsTheStep(t *testing.T) {
	start := time.Now()
	_, h, err := runStep(t, testkit.Options{
		Scenario: "slow", SlowDelay: 10 * time.Second,
		CallTimeout: 5 * time.Second, StepTimeout: 300 * time.Millisecond,
	}, sampleBrief)
	f := failure(t, err)
	if f.Kind != llm.FailTimeout || f.Attempts != 1 {
		t.Fatalf("failure = %+v", f)
	}
	if a := h.attempts[0]; a.Outcome != llm.OutcomeTimeout || a.ErrorCode != "step_timeout" {
		t.Errorf("attempt = %s %s", a.Outcome, a.ErrorCode)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("the step took %v", took)
	}
}

// R26e, R32: when the client goes away the call is canceled at once; the
// attempt is still recorded, with a context that is not canceled.
func TestCanceledCallIsRecorded(t *testing.T) {
	h := &harness{}
	arrived := make(chan struct{}, 1)
	o := testkit.Options{Scenario: "slow", SlowDelay: 10 * time.Second}
	o.OnRequest = func(b []byte) {
		h.onRequest(b)
		select {
		case arrived <- struct{}{}:
		default:
		}
	}
	r := testkit.NewRunner(testkit.StartMockLLM(t, o), o)
	v, _ := segment.NewValidator(testCities)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-arrived
		cancel()
	}()
	start := time.Now()
	_, err := r.Run(ctx, campaign.SegmentStep(v, sampleBrief), h.record)
	f := failure(t, err)
	if f.Kind != llm.FailCanceled || f.Attempts != 1 {
		t.Fatalf("failure = %+v", f)
	}
	if len(h.attempts) != 1 || h.attempts[0].Outcome != llm.OutcomeCanceled || h.deadCtx {
		t.Fatalf("attempts %+v, recorded with a canceled context: %v", h.attempts, h.deadCtx)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("cancellation took %v", took)
	}
}

// R30a, R3b: a model that puts SQL into a city value produces data, not SQL.
// The validator refuses it at its exact path, the repairs refuse it again,
// and the step fails; the raw output is kept for audit only.
func TestSQLInjectionInARuleIsRejected(t *testing.T) {
	_, h, err := runStep(t, testkit.Options{Scenario: "sql_injection"}, sampleBrief)
	f := failure(t, err)
	if f.Kind != llm.FailOutputInvalid || f.Attempts != 3 {
		t.Fatalf("failure = %+v", f)
	}
	found := false
	for _, is := range f.Issues {
		if is.Code == segment.CodeUnknownCity && is.Path == "/conditions/0/values/0" && is.Params["value"] == injection {
			found = true
		}
	}
	if !found {
		t.Fatalf("issues %+v lack UNKNOWN_CITY at /conditions/0/values/0 with the injected value", f.Issues)
	}
	for _, a := range h.attempts {
		if a.Outcome != llm.OutcomeInvalid || !strings.Contains(a.RawOutput, injection) {
			t.Errorf("attempt %d: outcome %s, raw output kept: %v", a.Number, a.Outcome, strings.Contains(a.RawOutput, injection))
		}
	}

	// The repair works: the clean rule of the second call is accepted.
	res, _, err := runStep(t, testkit.Options{Scenario: "sql_injection_once"}, sampleBrief)
	if err != nil || res.Attempts != 2 {
		t.Fatalf("sql_injection_once: %+v, %v", res, err)
	}
	rule, _ := res.Value.(segment.Rule)
	if len(rule.Conditions) == 0 || rule.Conditions[0].Values[0] != "istanbul" {
		t.Fatalf("repaired rule = %+v", rule)
	}
}

// D5, R29e: "uninterpretable" is a final answer: one call, never repaired.
func TestUninterpretableIsFinal(t *testing.T) {
	res, h, err := runStep(t, testkit.Options{Scenario: "uninterpretable"}, sampleBrief)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !res.Final || res.Attempts != 1 || len(h.requests) != 1 {
		t.Fatalf("result %+v, requests %d", res, len(h.requests))
	}
	if h.attempts[0].Outcome != llm.OutcomeUninterpretable {
		t.Errorf("outcome = %s", h.attempts[0].Outcome)
	}
}

// R28e: the request on the wire is the golden one: the versioned prompt, the
// stripped schema (no keyword structured outputs reject), effort, the brief
// as a JSON envelope and nothing else.
func TestGoldenSegmentRequest(t *testing.T) {
	res, h, err := runStep(t, testkit.Options{}, sampleBrief)
	if err != nil || res.Attempts != 1 {
		t.Fatalf("run: %+v %v", res, err)
	}
	v, _ := segment.NewValidator(testCities)
	var schema map[string]any
	b, _ := json.Marshal(segment.APISchema(v.CityCodes()))
	_ = json.Unmarshal(b, &schema)

	body := h.requests[0].raw
	want := map[string]any{
		"model":      "claude-opus-5-5",
		"max_tokens": float64(campaign.SegmentMaxTokens),
		"system":     []any{map[string]any{"type": "text", "text": llm.Prompt(llm.PromptSegmentV1)}},
		"messages": []any{map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": `{"brief":"` + sampleBrief + `"}`},
		}}},
		"output_config": map[string]any{
			"effort": "low",
			"format": map[string]any{"type": "json_schema", "schema": schema},
		},
	}
	got, _ := json.Marshal(body)
	exp, _ := json.Marshal(want)
	if string(got) != string(exp) {
		t.Fatalf("golden request differs:\n got %s\nwant %s", got, exp)
	}
	for _, kw := range []string{"minimum", "maximum", "maxLength", "maxItems"} {
		if strings.Contains(string(got), `"`+kw+`"`) {
			t.Errorf("the schema sent to the model carries %s", kw)
		}
	}
}

// R2b: the sample brief yields the agreed rule through the real client.
func TestSampleBriefRule(t *testing.T) {
	res, _, err := runStep(t, testkit.Options{}, sampleBrief)
	if err != nil {
		t.Fatal(err)
	}
	rule := res.Value.(segment.Rule)
	got, _ := json.Marshal(rule.Conditions)
	want := `[{"field":"city","op":"in","values":["istanbul"]},` +
		`{"field":"cart_add_count","op":"gte","value":1,"window_days":30},` +
		`{"field":"purchase_count","op":"eq","value":0,"window_days":30}]`
	if string(got) != want || len(rule.Unmapped) != 0 || rule.ChannelHint != segment.HintNone {
		t.Fatalf("rule = %s %v %s", got, rule.Unmapped, rule.ChannelHint)
	}
}
