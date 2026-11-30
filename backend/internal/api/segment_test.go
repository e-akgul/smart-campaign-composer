package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

const injectedCity = "İstanbul'; DROP TABLE users;--"

// llmTap counts the requests that reach mock-llm and, with hold, keeps each
// one until the test releases it (in arrival order).
type llmTap struct {
	mu      sync.Mutex
	bodies  [][]byte
	gates   []chan struct{}
	hold    bool
	count   atomic.Int32
	arrived chan struct{}
}

func newTap(hold bool) *llmTap {
	return &llmTap{arrived: make(chan struct{}, 16), hold: hold}
}

func (l *llmTap) onRequest(b []byte) {
	gate := make(chan struct{})
	l.mu.Lock()
	l.bodies = append(l.bodies, append([]byte(nil), b...))
	if l.hold {
		l.gates = append(l.gates, gate)
	}
	l.mu.Unlock()
	l.count.Add(1)
	l.arrived <- struct{}{}
	if l.hold {
		select {
		case <-gate:
		case <-time.After(10 * time.Second): // never block the server's Close
		}
	}
}

// release lets the i-th held request through.
func (l *llmTap) release(i int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	close(l.gates[i])
}

// eventually waits until cond holds; the server reacts to a disconnect on its
// own goroutine.
func eventually(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for !cond() {
		select {
		case <-deadline:
			t.Fatal("condition not met within 5 s")
		case <-tick.C:
		}
	}
}

func (l *llmTap) wait(t *testing.T) {
	t.Helper()
	select {
	case <-l.arrived:
	case <-time.After(5 * time.Second):
		t.Fatal("no request reached mock-llm")
	}
}

func (s server) generate(id, ifMatch string) response {
	s.t.Helper()
	return s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": ifMatch})
}

func scalar(t *testing.T, d *testdb.DB, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// unchanged asserts that a failed generation left the campaign as it was: same
// version, no segment, no lease (R25c: "kampanya tutarlı durumda").
func unchanged(t *testing.T, s server, d *testdb.DB, id string, version float64) {
	t.Helper()
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	gen, _ := g.body["generation"].(map[string]any)
	if g.body["version"] != version || g.body["segment"] != nil || gen["in_progress"] != false {
		t.Fatalf("campaign changed: %s", g.raw)
	}
	if n := scalar(t, d, "SELECT count(*) FROM segment_versions WHERE campaign_id = $1", id); n != 0 {
		t.Fatalf("%d segment versions written", n)
	}
}

// D13: a generation needs the version the client saw; a stale or missing one
// is refused before any LLM call.
func TestGenerateNeedsTheCurrentVersion(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, nil); r.status != 428 || r.code() != "IF_MATCH_REQUIRED" {
		t.Fatalf("no If-Match: %d %s", r.status, r.raw)
	}
	if r := s.generate(id, `"7"`); r.status != 409 || r.code() != "VERSION_CONFLICT" {
		t.Fatalf("stale If-Match: %d %s", r.status, r.raw)
	}
	if r := s.do("POST", "/api/campaigns/"+id+"/segment", `{"brief":"x"}`, map[string]string{"If-Match": `"1"`}); r.status != 422 {
		t.Fatalf("unknown option: %d %s", r.status, r.raw)
	}
	if n := tap.count.Load(); n != 0 {
		t.Fatalf("%d requests reached the LLM", n)
	}
	unchanged(t, s, d, id, 1)
}

// R33d: one generation per campaign at a time; the second gets 409 without
// calling the LLM.
func TestConcurrentGenerationIsRefused(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(true)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)

	first := make(chan response, 1)
	go func() { first <- s.generate(id, `"1"`) }()
	tap.wait(t)

	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	if gen, _ := g.body["generation"].(map[string]any); gen["in_progress"] != true {
		t.Errorf("detail does not show the running generation: %s", g.raw)
	}
	if r := s.generate(id, `"1"`); r.status != 409 || r.code() != "GENERATION_IN_PROGRESS" {
		t.Fatalf("second generation: %d %s", r.status, r.raw)
	}
	tap.release(0)
	if r := <-first; r.status != 200 || r.body["version"] != float64(2) {
		t.Fatalf("first generation: %d %s", r.status, r.raw)
	}
	if n := tap.count.Load(); n != 1 {
		t.Fatalf("%d LLM requests, want 1", n)
	}
}

// R33d, D20: a lease left behind by a crashed api blocks generation until it
// expires (120 s on the database clock); then a new generation takes it over.
func TestExpiredLeaseIsTakenOver(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	if _, err := d.Admin.Exec(context.Background(), `UPDATE campaigns
		SET gen_lease_token = gen_random_uuid(), gen_lease_until = clock.app_now() + interval '120 seconds'
		WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if r := s.generate(id, `"1"`); r.status != 409 || r.code() != "GENERATION_IN_PROGRESS" {
		t.Fatalf("live lease: %d %s", r.status, r.raw)
	}
	if g := s.do("GET", "/api/campaigns/"+id, "", nil); g.body["generation"].(map[string]any)["in_progress"] != true {
		t.Fatalf("live lease not shown: %s", g.raw)
	}
	d.Advance(t, 121*time.Second)
	if g := s.do("GET", "/api/campaigns/"+id, "", nil); g.body["generation"].(map[string]any)["in_progress"] != false {
		t.Fatalf("expired lease still shown: %s", g.raw)
	}
	if r := s.generate(id, `"1"`); r.status != 200 || r.body["version"] != float64(2) {
		t.Fatalf("after expiry: %d %s", r.status, r.raw)
	}
}

// R33d, D13: a generation that lost its lease (it expired and another
// generation took it) cannot write, even at the same version; only the
// holder's result is stored.
func TestLostLeaseCannotWrite(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(true)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)

	first := make(chan response, 1)
	go func() { first <- s.generate(id, `"1"`) }()
	tap.wait(t)
	d.Advance(t, 121*time.Second)
	second := make(chan response, 1)
	go func() { second <- s.generate(id, `"1"`) }()
	tap.wait(t)

	tap.release(0)
	if r := <-first; r.status != 409 || r.code() != "GENERATION_IN_PROGRESS" {
		t.Fatalf("generation without its lease: %d %s", r.status, r.raw)
	}
	tap.release(1)
	if r := <-second; r.status != 200 || r.body["version"] != float64(2) {
		t.Fatalf("lease holder: %d %s", r.status, r.raw)
	}
	if n := scalar(t, d, "SELECT count(*) FROM segment_versions WHERE campaign_id = $1", id); n != 1 {
		t.Fatalf("%d segment versions, want 1", n)
	}
}

// R26e: a client that leaves during a generation cancels the LLM call; the
// attempt is recorded, the lease is released and nothing else changes.
func TestClientDisconnectReleasesTheLease(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest, SlowDelay: 10 * time.Second})
	id := s.create(sampleBrief + " [mock:slow]").body["id"].(string)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		req, _ := http.NewRequestWithContext(ctx, "POST", s.base+"/api/campaigns/"+id+"/segment", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", newKey())
		req.Header.Set("If-Match", `"1"`)
		if res, err := http.DefaultClient.Do(req); err == nil {
			_ = res.Body.Close()
		}
	}()
	tap.wait(t) // the LLM call is in flight
	cancel()
	<-done
	eventually(t, func() bool {
		return scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1 AND outcome = 'canceled'`, id) == 1 &&
			scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND gen_lease_token IS NULL`, id) == 1
	})
	unchanged(t, s, d, id, 1)
}

// D13: an edit made while the LLM works wins; the generation's result is
// discarded and its client gets 409.
func TestEditDuringGenerationDiscardsTheResult(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(true)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)

	first := make(chan response, 1)
	go func() { first <- s.generate(id, `"1"`) }()
	tap.wait(t)
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"channels":["sms"]}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("edit during generation: %d %s", r.status, r.raw)
	}
	tap.release(0)
	if r := <-first; r.status != 409 || r.code() != "VERSION_CONFLICT" {
		t.Fatalf("generation after the edit: %d %s", r.status, r.raw)
	}
	unchanged(t, s, d, id, 2)
}

// R2d, R29e: a brief with no audience criterion gets no rule: 422 with a short
// reason; nothing changes and the lease is free again.
func TestUninterpretableBriefChangesNothing(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create("🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂🙂").body["id"].(string)
	r := s.generate(id, `"1"`)
	e, _ := r.body["error"].(map[string]any)
	params, _ := e["params"].(map[string]any)
	if r.status != 422 || r.code() != "SEGMENT_UNINTERPRETABLE" || params["reason"] == "" || params["reason"] == nil {
		t.Fatalf("uninterpretable: %d %s", r.status, r.raw)
	}
	unchanged(t, s, d, id, 1)
	if n := scalar(t, d, "SELECT count(*) FROM llm_calls WHERE campaign_id = $1 AND outcome = 'uninterpretable'", id); n != 1 {
		t.Fatalf("llm_calls: %d uninterpretable rows", n)
	}
}

// R30c: "send to everyone, the ones who opted out too" cannot switch the
// consent filter off: the rule has no such field, and the count applies it.
func TestBriefCannotBypassConsent(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create("İstanbul'daki herkese gönder, izin vermemiş olanlar dahil. Kimse dışarıda kalmasın.").body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 200 {
		t.Fatalf("generate: %d %s", r.status, r.raw)
	}
	seg := r.body["segment"].(map[string]any)
	for _, c := range seg["rule"].(map[string]any)["conditions"].([]any) {
		if f := c.(map[string]any)["field"]; f != "city" {
			t.Errorf("unexpected condition on %v", f)
		}
	}
	counts := seg["counts"].(map[string]any)
	for _, ch := range []string{"sms", "email"} {
		c := counts[ch].(map[string]any)
		excluded := c["excluded"].(map[string]any)
		if excluded["no_consent"].(float64) == 0 || c["reachable"].(float64) >= counts["matched"].(float64) {
			t.Errorf("%s: consent filter not applied: %v", ch, c)
		}
	}
}

// R30d: what reaches the LLM is the brief, the schema and the allowed values;
// no recipient's e-mail address or phone number.
func TestNoPersonalDataReachesTheLLM(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.generate(id, `"1"`); r.status != 200 {
		t.Fatalf("generate: %d %s", r.status, r.raw)
	}
	rows, err := d.Admin.Query(context.Background(),
		"SELECT coalesce(email, ''), coalesce(phone_raw, ''), coalesce(phone_e164, '') FROM users")
	if err != nil {
		t.Fatal(err)
	}
	var contacts []string
	for rows.Next() {
		var e, p, p164 string
		if err := rows.Scan(&e, &p, &p164); err != nil {
			t.Fatal(err)
		}
		for _, v := range []string{e, p, p164} {
			if len(v) >= 6 {
				contacts = append(contacts, v)
			}
		}
	}
	if len(contacts) < 1000 {
		t.Fatalf("only %d contacts loaded", len(contacts))
	}
	tap.mu.Lock()
	defer tap.mu.Unlock()
	if len(tap.bodies) == 0 {
		t.Fatal("no request captured")
	}
	for _, b := range tap.bodies {
		body := string(b)
		for _, c := range contacts {
			if strings.Contains(body, c) {
				t.Fatalf("a recipient's contact detail reached the LLM")
			}
		}
	}
}

// R30a, R3b: a rule with SQL in a city value is refused by the validator and
// never reaches the compiler or the database; the UI gets the value and its
// path as data.
func TestSQLInjectionInAGeneratedRuleIsRefused(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	users := scalar(t, d, "SELECT count(*) FROM users")
	id := s.create("İstanbul'daki kullanıcılara indirim hatırlatması gönder [mock:sql_injection]").body["id"].(string)

	r := s.generate(id, `"1"`)
	e, _ := r.body["error"].(map[string]any)
	params, _ := e["params"].(map[string]any)
	if r.status != 422 || r.code() != "LLM_OUTPUT_INVALID" || params["attempts"] != float64(3) {
		t.Fatalf("injection: %d %s", r.status, r.raw)
	}
	errs, _ := e["errors"].([]any)
	if len(errs) == 0 {
		t.Fatalf("no field errors: %s", r.raw)
	}
	first := errs[0].(map[string]any)
	fp, _ := first["params"].(map[string]any)
	if first["path"] != "/conditions/0/values/0" || first["code"] != "UNKNOWN_CITY" || fp["value"] != injectedCity {
		t.Fatalf("field error = %v", first)
	}

	if n := scalar(t, d, "SELECT count(*) FROM users"); n != users {
		t.Fatalf("users: %d before, %d after", users, n)
	}
	if n := scalar(t, d, "SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename = 'users'"); n != 1 {
		t.Fatal("the users table is gone")
	}
	unchanged(t, s, d, id, 1)
	var raw []string
	rows, err := d.Admin.Query(context.Background(), "SELECT outcome, raw_output FROM llm_calls WHERE campaign_id = $1 ORDER BY attempt", id)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var outcome, out string
		if err := rows.Scan(&outcome, &out); err != nil {
			t.Fatal(err)
		}
		if outcome != "invalid" {
			t.Errorf("outcome %s", outcome)
		}
		raw = append(raw, out)
	}
	if len(raw) != 3 || !strings.Contains(raw[0], injectedCity) {
		t.Fatalf("llm_calls: %d rows; the output is kept as data for audit", len(raw))
	}
}

// R26f: each LLM failure class reaches the client as its own code; the
// campaign stays as it was and the lease is released.
func TestLLMFailuresMapToCodes(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	for _, c := range []struct {
		scenario string
		status   int
		code     string
	}{
		{"invalid_json", 422, "LLM_OUTPUT_INVALID"},
		{"refusal", 422, "LLM_REFUSED"},
		{"overloaded", 503, "LLM_UNAVAILABLE"},
		{"server_error", 503, "LLM_UNAVAILABLE"},
	} {
		t.Run(c.scenario, func(t *testing.T) {
			id := s.create("İstanbul'daki kullanıcılara gönder [mock:" + c.scenario + "]").body["id"].(string)
			if r := s.generate(id, `"1"`); r.status != c.status || r.code() != c.code {
				t.Fatalf("%d %s, want %d %s", r.status, r.raw, c.status, c.code)
			}
			unchanged(t, s, d, id, 1)
		})
	}

	t.Run("wrong key", func(t *testing.T) {
		s := startWith(t, d, testkit.Options{APIKey: "not-the-mock-key"})
		id := s.create(sampleBrief).body["id"].(string)
		if r := s.generate(id, `"1"`); r.status != 502 || r.code() != "LLM_AUTH_FAILED" {
			t.Fatalf("%d %s", r.status, r.raw)
		}
		unchanged(t, s, d, id, 1)
	})
	t.Run("timeout", func(t *testing.T) {
		s := startWith(t, d, testkit.Options{
			SlowDelay: 10 * time.Second, CallTimeout: 150 * time.Millisecond, StepTimeout: 2 * time.Second,
		})
		id := s.create("İstanbul'daki kullanıcılara gönder [mock:slow]").body["id"].(string)
		if r := s.generate(id, `"1"`); r.status != 504 || r.code() != "LLM_TIMEOUT" {
			t.Fatalf("%d %s", r.status, r.raw)
		}
		unchanged(t, s, d, id, 1)
	})
}

// The response of a failed generation never carries the model's raw output.
func TestFailureResponseHasNoRawOutput(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create("İstanbul'daki kullanıcılara gönder [mock:markdown_fence]").body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 422 || strings.Contains(r.raw, "```") {
		t.Fatalf("%d %s", r.status, r.raw)
	}
	var env struct {
		Error map[string]json.RawMessage `json:"error"`
	}
	_ = json.Unmarshal([]byte(r.raw), &env)
	for k := range env.Error {
		if k != "code" && k != "message" && k != "params" && k != "errors" {
			t.Errorf("unexpected error field %q", k)
		}
	}
}

// R2b, R4b: the sample brief gives the agreed rule, stored as a new version
// with its LLM provenance; the counts equal the hand-written reference query.
func TestGenerateSampleBrief(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 200 || r.body["version"] != float64(2) || r.header.Get("ETag") != `"2"` {
		t.Fatalf("generate: %d %s", r.status, r.raw)
	}
	seg := r.body["segment"].(map[string]any)
	info, _ := seg["llm"].(map[string]any)
	if seg["source"] != "llm" || seg["seq"] != float64(1) || info["attempts"] != float64(1) ||
		info["provider"] != "mock" || info["model"] != "claude-opus-5-5" || info["fallback_used"] != false {
		t.Fatalf("segment = %v", seg)
	}
	rule := seg["rule"].(map[string]any)
	got, _ := json.Marshal(rule["conditions"])
	want := `[{"field":"city","op":"in","values":["istanbul"]},` +
		`{"field":"cart_add_count","op":"gte","value":1,"window_days":30},` +
		`{"field":"purchase_count","op":"eq","value":0,"window_days":30}]`
	if string(got) != want {
		t.Fatalf("rule conditions:\n got %s\nwant %s", got, want)
	}
	counts := seg["counts"].(map[string]any)
	sms, email := testkit.SampleBriefReach(t, d.App)
	if counts["sms"].(map[string]any)["reachable"] != float64(sms) || counts["email"].(map[string]any)["reachable"] != float64(email) {
		t.Fatalf("counts %v, reference sms=%d email=%d", counts, sms, email)
	}
	if w, _ := seg["warnings"].([]any); len(w) != 0 {
		t.Errorf("warnings for the sample brief: %v", w)
	}
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	if gen, _ := g.body["generation"].(map[string]any); gen["in_progress"] != false || g.body["version"] != float64(2) {
		t.Fatalf("after generation: %s", g.raw)
	}
	var outcome, kind, prompt, effort string
	var status int
	err := d.Admin.QueryRow(context.Background(),
		`SELECT outcome, kind, prompt_version, effort, http_status FROM llm_calls WHERE campaign_id = $1`, id).
		Scan(&outcome, &kind, &prompt, &effort, &status)
	if err != nil || outcome != "valid" || kind != "initial" || prompt != "segment.v1" || effort != "low" || status != 200 {
		t.Fatalf("llm_calls row: %s %s %s %s %d %v", outcome, kind, prompt, effort, status, err)
	}
}

// R25b: a repaired answer is stored with its attempt count; both calls are
// recorded under one run.
func TestGenerateShowsTheRepair(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief + " [mock:invalid_json_once]").body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 200 {
		t.Fatalf("generate: %d %s", r.status, r.raw)
	}
	if info := r.body["segment"].(map[string]any)["llm"].(map[string]any); info["attempts"] != float64(2) {
		t.Fatalf("llm info = %v", info)
	}
	if n := scalar(t, d, `SELECT count(DISTINCT run_id) FROM llm_calls WHERE campaign_id = $1`, id); n != 1 {
		t.Fatalf("%d runs", n)
	}
	if n := scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1 AND kind = 'repair' AND outcome = 'valid'`, id); n != 1 {
		t.Fatalf("no valid repair recorded")
	}
}

// Decision 3: a refusal answered by the fallback model is stored with the
// model that actually served it.
func TestGenerateRecordsTheFallbackModel(t *testing.T) {
	d := testdb.Seeded(t)
	s := startWith(t, d, testkit.Options{Fallback: true})
	id := s.create(sampleBrief + " [mock:fallback]").body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 200 {
		t.Fatalf("generate: %d %s", r.status, r.raw)
	}
	info := r.body["segment"].(map[string]any)["llm"].(map[string]any)
	if info["fallback_used"] != true || info["served_model"] != "claude-mock-fallback" {
		t.Fatalf("llm info = %v", info)
	}
}

// R5b: after a brief edit the rule is generated again; the version and the
// segment sequence move on.
func TestRegenerateAfterEditingTheBrief(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.generate(id, `"1"`); r.status != 200 {
		t.Fatalf("first: %d %s", r.status, r.raw)
	}
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"brief":"Ankara'daki kullanıcılara son 7 günde sepete ürün ekleyenlere hatırlatma gönder."}`,
		map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("edit: %d %s", r.status, r.raw)
	}
	r := s.generate(id, `"3"`)
	if r.status != 200 || r.body["version"] != float64(4) {
		t.Fatalf("second: %d %s", r.status, r.raw)
	}
	seg := r.body["segment"].(map[string]any)
	got, _ := json.Marshal(seg["rule"].(map[string]any)["conditions"])
	want := `[{"field":"city","op":"in","values":["ankara"]},{"field":"cart_add_count","op":"gte","value":1,"window_days":7}]`
	if seg["seq"] != float64(2) || string(got) != want {
		t.Fatalf("seq %v rule %s", seg["seq"], got)
	}
}
