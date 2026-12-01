package api_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

type server struct {
	t    *testing.T
	base string
}

func start(t *testing.T, d *testdb.DB) server {
	t.Helper()
	return startWith(t, d, testkit.Options{})
}

// startWith runs the api and mock-llm in process (testkit.StartStack).
func startWith(t *testing.T, d *testdb.DB, o testkit.Options) server {
	t.Helper()
	return server{t: t, base: testkit.StartStack(t, d.App, o).URL}
}

func newKey() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type response struct {
	status int
	header http.Header
	body   map[string]any
	raw    string
}

func (r response) code() string {
	e, _ := r.body["error"].(map[string]any)
	c, _ := e["code"].(string)
	return c
}

// do sends a request; for unsafe methods it adds the JSON content type and a
// fresh Idempotency-Key unless headers override them ("" removes a header).
func (s server) do(method, path, body string, headers map[string]string) response {
	s.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, s.base+path, strings.NewReader(body))
	if err != nil {
		s.t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", newKey())
	}
	for k, v := range headers {
		if k == "Host" {
			req.Host = v
			continue
		}
		if v == "" {
			req.Header.Del(k)
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := response{status: res.StatusCode, header: res.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func (s server) create(brief string) response {
	s.t.Helper()
	b, _ := json.Marshal(map[string]any{"brief": brief})
	r := s.do(http.MethodPost, "/api/campaigns", string(b), nil)
	if r.status != http.StatusCreated {
		s.t.Fatalf("create: %d %s", r.status, r.raw)
	}
	return r
}

const sampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

// R36b, D10: every way a foreign page or a broken client could reach the API
// is refused before a handler runs.
func TestGateRefusesForeignAndMalformedRequests(t *testing.T) {
	s := start(t, testdb.New(t))
	host := strings.TrimPrefix(s.base, "http://")
	brief := `{"brief":"` + sampleBrief + `"}`
	for _, c := range []struct {
		name, method, path, body string
		headers                  map[string]string
		status                   int
		code                     string
	}{
		{"dns rebinding host", "GET", "/api/meta", "", map[string]string{"Host": "evil.example"}, 403, "HOST_NOT_ALLOWED"},
		{"foreign origin", "POST", "/api/campaigns", brief, map[string]string{"Origin": "http://evil.example"}, 403, "ORIGIN_NOT_ALLOWED"},
		{"other local port", "POST", "/api/campaigns", brief, map[string]string{"Origin": "http://localhost:3000"}, 403, "ORIGIN_NOT_ALLOWED"},
		{"cross-site fetch", "POST", "/api/campaigns", brief, map[string]string{"Sec-Fetch-Site": "cross-site"}, 403, "ORIGIN_NOT_ALLOWED"},
		{"form post", "POST", "/api/campaigns", "brief=x", map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, 415, "UNSUPPORTED_MEDIA_TYPE"},
		{"no idempotency key", "POST", "/api/campaigns", brief, map[string]string{"Idempotency-Key": ""}, 400, "IDEMPOTENCY_KEY_REQUIRED"},
		{"bad idempotency key", "POST", "/api/campaigns", brief, map[string]string{"Idempotency-Key": "short"}, 400, "IDEMPOTENCY_KEY_INVALID"},
		{"body too large", "POST", "/api/campaigns", `{"brief":"` + strings.Repeat("a", 70<<10) + `"}`, nil, 413, "BODY_TOO_LARGE"},
		{"duplicate key", "POST", "/api/campaigns", `{"brief":"aaaaaaaaaaaa","brief":"bbbbbbbbbbbb"}`, nil, 400, "INVALID_JSON"},
		{"nul character", "POST", "/api/campaigns", `{"brief":"aaaaaaaaaaaa\u0000"}`, nil, 400, "INVALID_JSON"},
		{"unknown field", "POST", "/api/campaigns", `{"brief":"aaaaaaaaaaaa","status":"sending"}`, nil, 422, "VALIDATION_FAILED"},
		{"unknown channel", "POST", "/api/campaigns", `{"brief":"aaaaaaaaaaaa","channels":["push"]}`, nil, 422, "VALIDATION_FAILED"},
		{"wrong method", "DELETE", "/api/campaigns", "", nil, 405, "METHOD_NOT_ALLOWED"},
		{"preflight", "OPTIONS", "/api/campaigns", "", nil, 405, "METHOD_NOT_ALLOWED"},
		{"unknown route", "GET", "/api/nope", "", nil, 404, "NOT_FOUND"},
		{"not a campaign id", "GET", "/api/campaigns/not-a-uuid", "", nil, 404, "NOT_FOUND"},
		{"unknown campaign", "GET", "/api/campaigns/00000000-0000-4000-8000-000000000000", "", nil, 404, "NOT_FOUND"},
		{"unknown campaign stats", "GET", "/api/campaigns/00000000-0000-4000-8000-000000000000/stats", "", nil, 404, "NOT_FOUND"},
		{"unknown campaign events", "GET", "/api/campaigns/00000000-0000-4000-8000-000000000000/events", "", nil, 404, "NOT_FOUND"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := s.do(c.method, c.path, c.body, c.headers)
			if r.status != c.status || r.code() != c.code {
				t.Fatalf("got %d %s, want %d %s", r.status, r.raw, c.status, c.code)
			}
			if r.header.Get("Access-Control-Allow-Origin") != "" {
				t.Fatal("the API must not send CORS headers")
			}
		})
	}
	// The SPA itself (same origin, port included) passes.
	if r := s.do("POST", "/api/campaigns", brief, map[string]string{"Origin": "http://" + host, "Sec-Fetch-Site": "same-origin"}); r.status != 201 {
		t.Fatalf("same-origin create: %d %s", r.status, r.raw)
	}
	if r := s.do("DELETE", "/api/campaigns", "", nil); r.header.Get("Allow") != "GET, POST" {
		t.Fatalf("Allow = %q", r.header.Get("Allow"))
	}
}

// R33a, S1: a repeated create with the same key returns the first campaign;
// the same key with another body is refused.
func TestCreateIsIdempotent(t *testing.T) {
	s := start(t, testdb.New(t))
	key := newKey()
	body := `{"brief":"` + sampleBrief + `"}`
	first := s.do("POST", "/api/campaigns", body, map[string]string{"Idempotency-Key": key})
	again := s.do("POST", "/api/campaigns", body, map[string]string{"Idempotency-Key": key})
	if first.status != 201 || again.status != 201 || first.body["id"] != again.body["id"] || first.raw != again.raw {
		t.Fatalf("replay differs:\n%s\n%s", first.raw, again.raw)
	}
	if first.header.Get("Location") != "/api/campaigns/"+first.body["id"].(string) || again.header.Get("ETag") != `"1"` {
		t.Fatalf("headers: %v", again.header)
	}
	other := s.do("POST", "/api/campaigns", `{"brief":"Başka bir kampanya metni"}`, map[string]string{"Idempotency-Key": key})
	if other.status != 422 || other.code() != "IDEMPOTENCY_KEY_REUSED" {
		t.Fatalf("reused key: %d %s", other.status, other.raw)
	}
	list := s.do("GET", "/api/campaigns", "", nil)
	if items, _ := list.body["items"].([]any); len(items) != 1 {
		t.Fatalf("campaigns: %s", list.raw)
	}
}

// R1, Y4: the brief is NFC-normalized, trimmed and measured in code points.
func TestBriefRules(t *testing.T) {
	s := start(t, testdb.New(t))
	for brief, code := range map[string]string{
		"":                        "BRIEF_EMPTY",
		"   \n\t ":                "BRIEF_EMPTY",
		"çok kısa":                "BRIEF_TOO_SHORT",
		strings.Repeat("ş", 2001): "BRIEF_TOO_LONG",
		strings.Repeat("ş", 9):   "BRIEF_TOO_SHORT",
	} {
		b, _ := json.Marshal(map[string]any{"brief": brief})
		r := s.do("POST", "/api/campaigns", string(b), nil)
		if r.status != 422 || r.code() != code {
			t.Errorf("%q: %d %s, want %s", brief, r.status, r.raw, code)
		}
	}
	// 2,000 "ş" are 2,000 code points (4,000 bytes): accepted.
	r := s.create(strings.Repeat("ş", 2000))
	if r.body["brief"] != strings.Repeat("ş", 2000) {
		t.Fatal("brief changed")
	}
	// NFD input is stored as NFC.
	r = s.create(strings.Repeat("ş", 10))
	if r.body["brief"] != strings.Repeat("ş", 10) {
		t.Fatalf("brief not normalized: %q", r.body["brief"])
	}
}

// D13, S7: edits need the version the client saw.
func TestPatchNeedsTheCurrentVersion(t *testing.T) {
	s := start(t, testdb.New(t))
	id := s.create(sampleBrief).body["id"].(string)
	path := "/api/campaigns/" + id
	if r := s.do("PATCH", path, `{"channels":["sms"]}`, nil); r.status != 428 || r.code() != "IF_MATCH_REQUIRED" {
		t.Fatalf("no If-Match: %d %s", r.status, r.raw)
	}
	if r := s.do("PATCH", path, `{"channels":["sms"]}`, map[string]string{"If-Match": "1"}); r.status != 400 || r.code() != "IF_MATCH_INVALID" {
		t.Fatalf("unquoted If-Match: %d %s", r.status, r.raw)
	}
	r := s.do("PATCH", path, `{"channels":["email","sms"],"cta_url":"https://example.com/kampanya"}`, map[string]string{"If-Match": `"1"`})
	if r.status != 200 || r.body["version"] != float64(2) || r.header.Get("ETag") != `"2"` {
		t.Fatalf("patch: %d %s", r.status, r.raw)
	}
	if ch := r.body["channels"].([]any); len(ch) != 2 || ch[0] != "sms" {
		t.Fatalf("channels not canonical: %v", ch)
	}
	stale := s.do("PATCH", path, `{"channels":["sms"]}`, map[string]string{"If-Match": `"1"`})
	params, _ := stale.body["error"].(map[string]any)["params"].(map[string]any)
	if stale.status != 409 || stale.code() != "VERSION_CONFLICT" || params["current_version"] != float64(2) {
		t.Fatalf("stale: %d %s", stale.status, stale.raw)
	}
	for body, code := range map[string]string{
		`{}`:                          "VALIDATION_FAILED",
		`{"cta_url":"http://x.test"}`: "CTA_URL_INVALID",
		`{"channels":[]}`:             "VALIDATION_FAILED",
	} {
		if r := s.do("PATCH", path, body, map[string]string{"If-Match": `"2"`}); r.status != 422 || r.code() != code {
			t.Errorf("%s: %d %s, want %s", body, r.status, r.raw, code)
		}
	}
}

// S7, R33b: of two concurrent edits at the same version exactly one wins.
func TestConcurrentEditsOneWins(t *testing.T) {
	s := start(t, testdb.New(t))
	id := s.create(sampleBrief).body["id"].(string)
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		statuses = map[int]int{}
	)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			channels := `["sms"]`
			if i%2 == 0 {
				channels = `["email"]`
			}
			req, _ := http.NewRequestWithContext(context.Background(), "PATCH", s.base+"/api/campaigns/"+id, strings.NewReader(`{"channels":`+channels+`}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", newKey())
			req.Header.Set("If-Match", `"1"`)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			_ = res.Body.Close()
			mu.Lock()
			statuses[res.StatusCode]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if statuses[200] != 1 || statuses[409] != 7 {
		t.Fatalf("statuses = %v, want one 200 and seven 409", statuses)
	}
}

// R5c, R4b: a rule written by a person goes through the validator; the counts
// equal the hand-written reference query.
func TestPutSegmentCountsTheAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	path := "/api/campaigns/" + id + "/segment"
	rule := `{"conditions":[{"field":"city","op":"in","values":["İSTANBUL"]},
		{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
		{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}`
	r := s.do("PUT", path, rule, map[string]string{"If-Match": `"1"`})
	if r.status != 200 || r.body["version"] != float64(2) {
		t.Fatalf("put segment: %d %s", r.status, r.raw)
	}
	seg := r.body["segment"].(map[string]any)
	counts := seg["counts"].(map[string]any)
	sms, email := testkit.SampleBriefReach(t, d.App)
	if counts["sms"].(map[string]any)["reachable"] != float64(sms) || counts["email"].(map[string]any)["reachable"] != float64(email) {
		t.Fatalf("counts %v, reference sms=%d email=%d", counts, sms, email)
	}
	if seg["source"] != "human" || seg["seq"] != float64(1) {
		t.Fatalf("segment %v", seg)
	}
	if v := seg["rule"].(map[string]any)["conditions"].([]any)[0].(map[string]any)["values"].([]any)[0]; v != "istanbul" {
		t.Fatalf("city not canonicalized: %v", v)
	}

	bad := s.do("PUT", path, `{"conditions":[{"field":"cart_add_count","op":"gte","value":1,"window_days":400}]}`, map[string]string{"If-Match": `"2"`})
	errs, _ := bad.body["error"].(map[string]any)["errors"].([]any)
	if bad.status != 422 || bad.code() != "SEGMENT_INVALID" || len(errs) == 0 || errs[0].(map[string]any)["path"] != "/conditions/0" {
		t.Fatalf("invalid rule: %d %s", bad.status, bad.raw)
	}
	if empty := s.do("PUT", path, `{"conditions":[]}`, map[string]string{"If-Match": `"2"`}); empty.code() != "SEGMENT_INVALID" {
		t.Fatalf("empty rule: %s", empty.raw)
	}
	// A refused rule changes nothing.
	if g := s.do("GET", "/api/campaigns/"+id, "", nil); g.body["version"] != float64(2) {
		t.Fatalf("version moved: %s", g.raw)
	}
}

// R21a-c: stats and the live stream; a change reaches the stream within 2 s
// (R20b).
func TestStatsAndEvents(t *testing.T) {
	s := start(t, testdb.New(t))
	id := s.create(sampleBrief).body["id"].(string)
	st := s.do("GET", "/api/campaigns/"+id+"/stats", "", nil)
	if st.status != 200 || st.body["status"] != "draft" || st.body["totals"].(map[string]any)["total"] != float64(0) {
		t.Fatalf("stats: %d %s", st.status, st.raw)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", s.base+"/api/campaigns/"+id+"/events", nil)
	res, err := http.DefaultClient.Do(req) //nolint:bodyclose // closed by the defer below; the reader goroutine ends with it
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Type") != "text/event-stream" || res.Header.Get("X-Accel-Buffering") != "no" {
		t.Fatalf("headers: %v", res.Header)
	}
	events := make(chan map[string]any, 4)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
				var m map[string]any
				_ = json.Unmarshal([]byte(data), &m)
				events <- m
			}
		}
	}()
	next := func() map[string]any {
		select {
		case e := <-events:
			return e
		case <-time.After(2 * time.Second):
			t.Fatal("no snapshot within 2 s")
			return nil
		}
	}
	if first := next(); first["seq"] != float64(1) || first["version"] != float64(1) {
		t.Fatalf("first snapshot %v", first)
	}
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"channels":["sms"]}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatal(r.raw)
	}
	if second := next(); second["seq"] != float64(2) || second["version"] != float64(2) {
		t.Fatalf("second snapshot %v", second)
	}
}

func TestListPagesNewestFirst(t *testing.T) {
	s := start(t, testdb.New(t))
	var ids []string
	for i := range 3 {
		ids = append(ids, s.create(sampleBrief + strings.Repeat("!", i)).body["id"].(string))
	}
	page := s.do("GET", "/api/campaigns?limit=2", "", nil)
	items := page.body["items"].([]any)
	next, _ := page.body["next_cursor"].(string)
	if len(items) != 2 || items[0].(map[string]any)["id"] != ids[2] || next == "" {
		t.Fatalf("first page: %s", page.raw)
	}
	page = s.do("GET", "/api/campaigns?limit=2&cursor="+next, "", nil)
	if items := page.body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != ids[0] {
		t.Fatalf("second page: %s", page.raw)
	}
	if bad := s.do("GET", "/api/campaigns?cursor=not-a-cursor", "", nil); bad.status != 422 {
		t.Fatalf("bad cursor: %d", bad.status)
	}
}

// D29: the list filters by status on the server, so every page of a filter
// holds only that status; an unknown status is a validation error.
func TestListFiltersByStatus(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	older := s.create(sampleBrief).body["id"].(string)
	approved := s.approved()
	newer := s.create(sampleBrief + "!").body["id"].(string)
	page := s.do("GET", "/api/campaigns?status=approved", "", nil)
	items := page.body["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["id"] != approved {
		t.Fatalf("approved filter: %s", page.raw)
	}
	// Filter and cursor together: the second page of drafts skips the
	// approved campaign created between them.
	page = s.do("GET", "/api/campaigns?status=draft&limit=1", "", nil)
	next, _ := page.body["next_cursor"].(string)
	if items := page.body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != newer || next == "" {
		t.Fatalf("first draft page: %s", page.raw)
	}
	page = s.do("GET", "/api/campaigns?status=draft&limit=1&cursor="+next, "", nil)
	if items := page.body["items"].([]any); len(items) != 1 || items[0].(map[string]any)["id"] != older {
		t.Fatalf("second draft page: %s", page.raw)
	}
	expectCode(t, s.do("GET", "/api/campaigns?status=nope", "", nil), 422, "VALIDATION_FAILED")
}

// R28g: the UI can show which LLM provider is active.
func TestMeta(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	m := s.do("GET", "/api/meta", "", nil)
	if m.status != 200 || m.body["llm"].(map[string]any)["provider"] != "mock" {
		t.Fatalf("meta: %s", m.raw)
	}
	if !strings.Contains(m.raw, `"code":"istanbul"`) || !strings.Contains(m.raw, `"cart_add_count"`) {
		t.Fatalf("meta lacks cities or fields: %s", m.raw)
	}
}

// D15, R10g: a link written with an upper-case scheme is stored in the form
// the database accepts; a link with template braces is refused, because it
// would reach the e-mail with {{ in it.
func TestCTALinkForms(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	r := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","cta_url":"HTTPS://Shop.example.com/Sepet"}`, nil)
	if r.status != 201 || r.body["cta_url"] != "https://Shop.example.com/Sepet" {
		t.Fatalf("upper-case scheme: %d %s", r.status, r.raw)
	}
	id, _ := r.body["id"].(string)
	expectCode(t, s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","cta_url":"https://shop.example.com/?u={{first_name}}"}`, nil),
		422, "CTA_URL_INVALID")
	expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com/{x}"}`, map[string]string{"If-Match": `"1"`}),
		422, "CTA_URL_INVALID")
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"Https://shop.example.com/yeni"}`, map[string]string{"If-Match": `"1"`}); r.status != 200 || r.body["cta_url"] != "https://shop.example.com/yeni" {
		t.Fatalf("patch with a mixed-case scheme: %d %s", r.status, r.raw)
	}
}
