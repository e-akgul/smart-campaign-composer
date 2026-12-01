package api_test

import (
	"net/http"
	"strings"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R36g, D19 (phase 5 revision): each client may start N LLM generations in
// a row and N per minute on average (here 2). The third gets 429
// RATE_LIMITED with Retry-After 30 and the wait in its params, on the audience
// and the content route alike; another client is not affected, and nothing
// else is limited.
func TestLLMRequestsAreLimitedPerClient(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{LLMRatePerMinute: 2})
	a := map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.10"}
	b := map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.20"}
	var ids []string
	for range 4 {
		ids = append(ids, s.create(sampleBrief + " [mock:uninterpretable]").body["id"].(string))
	}
	for i := range 2 {
		if r := s.do("POST", "/api/campaigns/"+ids[i]+"/segment", `{}`, a); r.code() == "RATE_LIMITED" {
			t.Fatalf("request %d limited too early", i+1)
		}
	}
	r := s.do("POST", "/api/campaigns/"+ids[2]+"/segment", `{}`, a)
	expectCode(t, r, http.StatusTooManyRequests, "RATE_LIMITED")
	if got := r.header.Get("Retry-After"); got != "30" {
		t.Fatalf("Retry-After %q, want 30", got)
	}
	if !strings.Contains(r.raw, `"retry_after":30`) {
		t.Fatalf("no wait in the params: %s", r.raw)
	}
	// The content route shares the client's turns.
	c := s.do("POST", "/api/campaigns/"+ids[0]+"/content", `{}`, map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.10"})
	expectCode(t, c, http.StatusTooManyRequests, "RATE_LIMITED")
	if n := scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1`, ids[2]); n != 0 {
		t.Fatalf("a limited request reached the LLM (%d calls)", n)
	}
	if r := s.do("POST", "/api/campaigns/"+ids[3]+"/segment", `{}`, b); r.code() == "RATE_LIMITED" {
		t.Fatal("another client was limited")
	}
	if r := s.do("GET", "/api/campaigns/"+ids[2], "", map[string]string{"X-Real-IP": "192.0.2.10"}); r.status != 200 {
		t.Fatalf("a read was limited: %d", r.status)
	}
}

// R36g (review of M3): a request that never reaches the model (a stale
// version, here) gives its turn back: three of them in a row do not use up
// the client's two turns.
func TestARequestThatNeverReachedTheModelIsNotCharged(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{LLMRatePerMinute: 2})
	stale := map[string]string{"If-Match": `"9"`, "X-Real-IP": "192.0.2.30"}
	id := s.create(sampleBrief + " [mock:uninterpretable]").body["id"].(string)
	for i := range 3 {
		expectCode(t, s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, stale), http.StatusConflict, "VERSION_CONFLICT")
		_ = i
	}
	ok := map[string]string{"If-Match": `"1"`, "X-Real-IP": "192.0.2.30"}
	for i := range 2 {
		if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, ok); r.code() == "RATE_LIMITED" {
			t.Fatalf("request %d limited after refused ones", i+1)
		}
	}
}
