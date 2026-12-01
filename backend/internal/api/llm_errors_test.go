package api_test

import (
	"testing"
	"time"

	"scc/internal/apperr"
	"scc/internal/llm"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R26f, R26b, R26d, R24b: every class of LLM failure, driven through HTTP
// with the mock, ends in its documented code and status (docs/api.md); final
// answers (400, 401, 402, 403, 404, refusal) are not retried, transient ones
// are, and nothing is saved. The Turkish texts are checked by errors.spec.
func TestEveryLLMFailureClassOverHTTP(t *testing.T) {
	cases := []struct {
		scenario string
		key      string
		code     string
		calls    int // LLM calls recorded; 0: not checked
	}{
		{scenario: "invalid_json", code: "LLM_OUTPUT_INVALID", calls: 3},
		{scenario: "empty", code: "LLM_OUTPUT_INVALID", calls: 3},
		{scenario: "schema_violation", code: "LLM_OUTPUT_INVALID", calls: 3},
		{scenario: "max_tokens", code: "LLM_OUTPUT_INVALID", calls: 3},
		{scenario: "refusal", code: "LLM_REFUSED", calls: 1},
		{scenario: "uninterpretable", code: "SEGMENT_UNINTERPRETABLE", calls: 1},
		{scenario: "rate_limited", code: "LLM_UNAVAILABLE", calls: 3},
		{scenario: "overloaded", code: "LLM_UNAVAILABLE", calls: 3},
		{scenario: "server_error", code: "LLM_UNAVAILABLE", calls: 3},
		{scenario: "bad_request", code: "LLM_REQUEST_REJECTED", calls: 1},
		{scenario: "billing", code: "LLM_REQUEST_REJECTED", calls: 1},
		{scenario: "forbidden", code: "LLM_REQUEST_REJECTED", calls: 1},
		{scenario: "model_not_found", code: "LLM_REQUEST_REJECTED", calls: 1},
		{scenario: "slow", code: "LLM_TIMEOUT", calls: 3},
		{scenario: "ok", key: "a-key-the-api-refuses", code: "LLM_AUTH_FAILED", calls: 1},
	}
	for _, c := range cases {
		t.Run(c.scenario+c.key, func(t *testing.T) {
			t.Parallel()
			d := testdb.Seeded(t)
			o := testkit.Options{APIKey: c.key, CallTimeout: 300 * time.Millisecond, StepTimeout: 10 * time.Second, SlowDelay: 5 * time.Second}
			s := startWith(t, d, o)
			id := s.create(sampleBrief + " [mock:" + c.scenario + "]").body["id"].(string)
			r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})
			if r.code() != c.code || r.status != apperr.Status(c.code) {
				t.Fatalf("got %d %s, want %d %s: %s", r.status, r.code(), apperr.Status(c.code), c.code, r.raw)
			}
			if c.calls > 0 {
				if n := scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1`, id); n != c.calls {
					t.Errorf("%d LLM calls, want %d", n, c.calls)
				}
			}
			if n := scalar(t, d, `SELECT count(*) FROM segment_versions WHERE campaign_id = $1`, id); n != 0 {
				t.Errorf("%d segment versions saved after a failure", n)
			}
			if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND version = 1 AND gen_lease_token IS NULL`, id); n != 1 {
				t.Error("the campaign changed or kept its generation lease")
			}
		})
	}
}

// R26f, R7d: the same classes in the streamed content step (the audience's
// "uninterpretable" has no content counterpart; the stream adds its own:
// an error event mid-stream, a stream that never sends) end the stream with
// an error event carrying the documented code; no content is saved.
func TestEveryLLMFailureClassInTheContentStream(t *testing.T) {
	cases := []struct{ scenario, key, code string }{
		{"invalid_json", "", "LLM_OUTPUT_INVALID"},
		{"empty", "", "LLM_OUTPUT_INVALID"},
		{"sms_too_long", "", "LLM_OUTPUT_INVALID"},
		{"refusal", "", "LLM_REFUSED"},
		{"stream_error", "", "LLM_UNAVAILABLE"},
		{"rate_limited", "", "LLM_UNAVAILABLE"},
		{"overloaded", "", "LLM_UNAVAILABLE"},
		{"server_error", "", "LLM_UNAVAILABLE"},
		{"bad_request", "", "LLM_REQUEST_REJECTED"},
		{"billing", "", "LLM_REQUEST_REJECTED"},
		{"forbidden", "", "LLM_REQUEST_REJECTED"},
		{"model_not_found", "", "LLM_REQUEST_REJECTED"},
		{"ok", "a-key-the-api-refuses", "LLM_AUTH_FAILED"},
		{"slow_thinking", "", "LLM_TIMEOUT"},
	}
	for _, c := range cases {
		t.Run(c.scenario+c.key, func(t *testing.T) {
			t.Parallel()
			d := testdb.Seeded(t)
			s := startWith(t, d, testkit.Options{APIKey: c.key, SlowDelay: 5 * time.Second, StepTimeout: 10 * time.Second,
				Stream: llm.StreamTimers{FirstActivity: 300 * time.Millisecond, Idle: 300 * time.Millisecond, Total: time.Second}})
			id := s.withSegment(sampleBrief + " [mock:" + c.scenario + "]")
			r, events := s.streamContent(id, `"2"`)
			if r.status != 200 || len(events) == 0 {
				t.Fatalf("stream: %d %s", r.status, r.raw)
			}
			e := last(t, events)
			if e.name != "error" || e.data["code"] != c.code {
				t.Fatalf("last event %s %v, want error %s", e.name, e.data, c.code)
			}
			if n := contentVersions(t, d, id); n != 0 {
				t.Errorf("%d content versions saved after a failure", n)
			}
		})
	}
}
