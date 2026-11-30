package api_test

import (
	"context"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R22b, R22c, R32a, D25: after a repaired rule (two calls) and a streamed
// content, the api's LLM series equal llm_calls: calls by step, kind and
// outcome, tokens, validation failures, first-event observations; every
// call has its latency and tokens, every streamed one its first event.
func TestLLMMetricsMatchTheCallRecords(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{Scenario: "invalid_json_once"})
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	if r, events := s.streamContent(id, `"2"`); r.status != 200 || last(t, events).name != "result" {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	m := testkit.ScrapeURL(t, s.base)

	ctx := context.Background()
	rows, err := d.Admin.Query(ctx, `SELECT step, kind, outcome, count(*) FROM llm_calls GROUP BY 1, 2, 3`)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	for rows.Next() {
		var step, kind, outcome string
		var n int
		if err := rows.Scan(&step, &kind, &outcome, &n); err != nil {
			t.Fatal(err)
		}
		calls += n
		if got := m.Sum("scc_llm_calls_total", "step", step, "kind", kind, "outcome", outcome); int(got) != n {
			t.Errorf("calls %s/%s/%s: metric %v, records %d", step, kind, outcome, got, n)
		}
	}
	rows.Close()
	if calls < 3 || int(m.Sum("scc_llm_calls_total")) != calls {
		t.Fatalf("calls: metric %v, records %d (want a repair and a stream)", m.Sum("scc_llm_calls_total"), calls)
	}

	var in, out, invalid, streamed, firstEvents, missing int
	if err := d.Admin.QueryRow(ctx, `SELECT sum(input_tokens), sum(output_tokens),
			count(*) FILTER (WHERE outcome = 'invalid'), count(*) FILTER (WHERE stream),
			count(first_event_ms),
			count(*) FILTER (WHERE latency_ms IS NULL OR input_tokens IS NULL OR output_tokens IS NULL
				OR (stream AND first_event_ms IS NULL) OR (NOT stream AND first_event_ms IS NOT NULL))
		FROM llm_calls`).Scan(&in, &out, &invalid, &streamed, &firstEvents, &missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Errorf("%d calls without latency, tokens or (streamed) first event", missing)
	}
	if int(m.Sum("scc_llm_tokens_total", "direction", "input")) != in || int(m.Sum("scc_llm_tokens_total", "direction", "output")) != out {
		t.Errorf("tokens: metric %v/%v, records %d/%d",
			m.Sum("scc_llm_tokens_total", "direction", "input"), m.Sum("scc_llm_tokens_total", "direction", "output"), in, out)
	}
	if invalid == 0 || int(m.Sum("scc_llm_validation_failures_total")) != invalid {
		t.Errorf("validation failures: metric %v, records %d", m.Sum("scc_llm_validation_failures_total"), invalid)
	}
	if streamed == 0 || firstEvents != streamed || int(m.Sum("scc_llm_first_event_seconds")) != streamed {
		t.Errorf("first events: metric %v, records %d of %d streamed", m.Sum("scc_llm_first_event_seconds"), firstEvents, streamed)
	}
	if int(m.Sum("scc_llm_call_duration_seconds")) != calls {
		t.Errorf("duration observations %v, calls %d", m.Sum("scc_llm_call_duration_seconds"), calls)
	}
	for _, step := range []string{"segment", "content"} {
		if m.Sum("scc_llm_runs_total", "step", step, "result", "ok") != 1 {
			t.Errorf("%s runs: %v", step, m["scc_llm_runs_total"])
		}
	}
	if m.Sum("scc_http_requests_total", "route", "POST /api/campaigns/{id}/segment", "code", "200") != 1 {
		t.Errorf("http requests: %v", m["scc_http_requests_total"])
	}
}

// R22b: a run that ends in an error is counted with its code.
func TestFailedRunsAreCountedByCode(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{Scenario: "refusal"})
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`}); r.status == 200 {
		t.Fatalf("segment succeeded under refusal: %s", r.raw)
	}
	m := testkit.ScrapeURL(t, s.base)
	if m.Sum("scc_llm_runs_total", "step", "segment", "result", "LLM_REFUSED") != 1 {
		t.Fatalf("runs: %v", m["scc_llm_runs_total"])
	}
	if m.Sum("scc_llm_calls_total", "outcome", "refusal") != 1 {
		t.Fatalf("calls: %v", m["scc_llm_calls_total"])
	}
}
