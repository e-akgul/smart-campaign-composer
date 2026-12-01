package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/seed"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

type sseEvent struct {
	name string
	data map[string]any
}

// streamContent POSTs /content and reads the whole answer: the events of a
// stream, or the JSON error of a request refused before the stream.
func (s server) streamContent(id, ifMatch string) (response, []sseEvent) {
	s.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), "POST", s.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
	if err != nil {
		s.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", newKey())
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	out := response{status: res.StatusCode, header: res.Header}
	if !strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
		raw, _ := io.ReadAll(res.Body)
		out.raw = string(raw)
		_ = json.Unmarshal(raw, &out.body)
		return out, nil
	}
	return out, readEvents(res.Body)
}

func readEvents(r io.Reader) []sseEvent {
	var events []sseEvent
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var cur sseEvent
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			_ = json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &cur.data)
		case line == "":
			if cur.name != "" {
				events = append(events, cur)
			}
			cur = sseEvent{}
		}
	}
	return events
}

func count(events []sseEvent, name string) int {
	n := 0
	for _, e := range events {
		if e.name == name {
			n++
		}
	}
	return n
}

func last(t *testing.T, events []sseEvent) sseEvent {
	t.Helper()
	if len(events) == 0 {
		t.Fatal("no events")
	}
	return events[len(events)-1]
}

const sampleRule = `{"conditions":[{"field":"city","op":"in","values":["istanbul"]},
	{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
	{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}`

// withSegment gives a new campaign the sample audience by hand (no LLM call):
// version 2.
func (s server) withSegment(brief string) string {
	s.t.Helper()
	id := s.create(brief).body["id"].(string)
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		s.t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	return id
}

func contentVersions(t *testing.T, d *testdb.DB, id string) int {
	return scalar(t, d, "SELECT count(*) FROM content_versions WHERE campaign_id = $1", id)
}

// R7, D13: a stale version or a missing audience is refused before any LLM
// call, as a plain JSON error.
func TestContentNeedsTheVersionAndAnAudience(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.create(sampleBrief).body["id"].(string)
	if r, _ := s.streamContent(id, ""); r.status != 428 {
		t.Fatalf("no If-Match: %d %s", r.status, r.raw)
	}
	if r, _ := s.streamContent(id, `"7"`); r.status != 409 || r.code() != "VERSION_CONFLICT" {
		t.Fatalf("stale: %d %s", r.status, r.raw)
	}
	if r, _ := s.streamContent(id, `"1"`); r.status != 409 || r.code() != "SEGMENT_REQUIRED" {
		t.Fatalf("no audience: %d %s", r.status, r.raw)
	}
	if n := tap.count.Load(); n != 0 {
		t.Fatalf("%d LLM calls", n)
	}
	unchanged(t, s, d, id, 1)
}

// R33d: one generation at a time, content included.
func TestConcurrentContentGenerationIsRefused(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(true)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.withSegment(sampleBrief)
	type answer struct {
		r      response
		events []sseEvent
	}
	first := make(chan answer, 1)
	go func() {
		r, ev := s.streamContent(id, `"2"`)
		first <- answer{r, ev}
	}()
	tap.wait(t)
	if r, _ := s.streamContent(id, `"2"`); r.status != 409 || r.code() != "GENERATION_IN_PROGRESS" {
		t.Fatalf("second: %d %s", r.status, r.raw)
	}
	tap.release(0)
	a := <-first
	if a.r.status != 200 || last(t, a.events).name != "result" {
		t.Fatalf("first: %d %v", a.r.status, a.events)
	}
}

// D13: an edit made while the content streams wins; the stream ends with
// VERSION_CONFLICT and nothing is saved.
func TestEditDuringContentGenerationDiscardsTheResult(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(true)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.withSegment(sampleBrief)
	done := make(chan []sseEvent, 1)
	go func() {
		_, ev := s.streamContent(id, `"2"`)
		done <- ev
	}()
	tap.wait(t)
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"channels":["sms"]}`, map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("edit: %d %s", r.status, r.raw)
	}
	tap.release(0)
	ev := <-done
	end := last(t, ev)
	if end.name != "error" || end.data["code"] != "VERSION_CONFLICT" {
		t.Fatalf("end = %s %v", end.name, end.data)
	}
	if n := contentVersions(t, d, id); n != 0 {
		t.Fatalf("%d content versions written", n)
	}
}

// R7d: an error in the middle of the stream: drafts are discarded, the
// stream ends with an error, nothing is saved and the lease is free.
func TestMidStreamErrorSavesNothing(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief + " [mock:stream_error]")
	r, ev := s.streamContent(id, `"2"`)
	if r.status != 200 || ev[0].name != "started" {
		t.Fatalf("status %d, events %v", r.status, ev)
	}
	end := last(t, ev)
	if end.name != "error" || end.data["code"] != "LLM_UNAVAILABLE" || count(ev, "draft_discarded") != 3 || count(ev, "field_delta") == 0 {
		t.Fatalf("end %s %v; discarded %d, deltas %d", end.name, end.data, count(ev, "draft_discarded"), count(ev, "field_delta"))
	}
	if n := contentVersions(t, d, id); n != 0 {
		t.Fatalf("%d content versions written", n)
	}
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	if g.body["version"] != float64(2) || g.body["generation"].(map[string]any)["in_progress"] != false {
		t.Fatalf("campaign after the failure: %s", g.raw)
	}
}

// R26e, Y13: a client that leaves during the stream cancels the LLM call; the
// attempt is recorded, the lease is released, nothing is saved.
func TestContentClientDisconnect(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest, SlowDelay: 10 * time.Second})
	id := s.withSegment(sampleBrief + " [mock:slow_thinking]")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		req, _ := http.NewRequestWithContext(ctx, "POST", s.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", newKey())
		req.Header.Set("If-Match", `"2"`)
		if res, err := http.DefaultClient.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
		}
	}()
	tap.wait(t)
	cancel()
	<-done
	eventually(t, func() bool {
		return scalar(t, d, `SELECT count(*) FROM llm_calls WHERE campaign_id = $1 AND outcome = 'canceled'`, id) == 1 &&
			scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND gen_lease_token IS NULL`, id) == 1
	})
	if n := contentVersions(t, d, id); n != 0 {
		t.Fatalf("%d content versions written", n)
	}
}

// R8a, R10b, R10e, R11b: a person's text goes through the same checks, in the
// worst case of the audience (its longest name has 40 code points).
func TestPutContentChecks(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief)
	put := func(sms string) response {
		b, _ := json.Marshal(map[string]string{"sms_text": sms, "email_subject": "Sepetin seni bekliyor", "email_body": "Merhaba,\n\nSepetin seni bekliyor."})
		return s.do("PUT", "/api/campaigns/"+id+"/content", string(b), map[string]string{"If-Match": `"2"`})
	}
	for _, c := range []struct{ sms, code string }{
		{strings.Repeat("ş", 161), "SMS_TOO_LONG"},
		{"{{first_name}}, " + strings.Repeat("a", 125), "SMS_TOO_LONG"},
		{"Merhaba {{phone}}", "UNKNOWN_VARIABLE"},
		{"Merhaba {{first_name}", "BROKEN_VARIABLE"},
	} {
		r := put(c.sms)
		errs, _ := r.body["error"].(map[string]any)["errors"].([]any)
		if r.status != 422 || r.code() != "CONTENT_INVALID" || len(errs) == 0 || errs[0].(map[string]any)["code"] != c.code {
			t.Fatalf("%.30q: %d %s", c.sms, r.status, r.raw)
		}
	}
	if n := contentVersions(t, d, id); n != 0 {
		t.Fatalf("%d versions written by refused edits", n)
	}
	r := put("{{first_name}}, sepetin %30 indirimle seni bekliyor.")
	if r.status != 200 || r.body["version"] != float64(3) {
		t.Fatalf("valid edit: %d %s", r.status, r.raw)
	}
	c := r.body["content"].(map[string]any)
	if c["source"] != "human" || c["seq"] != float64(1) {
		t.Fatalf("content = %v", c)
	}
}

// R7f, R30d: the content request carries the brief's tone and no recipient's
// contact details.
func TestContentRequestCarriesToneAndNoPersonalData(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest})
	id := s.withSegment(sampleBrief)
	if r, ev := s.streamContent(id, `"2"`); r.status != 200 || last(t, ev).name != "result" {
		t.Fatalf("generate: %d %v", r.status, ev)
	}
	tap.mu.Lock()
	defer tap.mu.Unlock()
	if len(tap.bodies) != 1 || !strings.Contains(string(tap.bodies[0]), "Samimi ama kısa olsun") {
		t.Fatalf("the tone is not in the request")
	}
	var leak string
	err := d.Admin.QueryRow(context.Background(), `SELECT coalesce(string_agg(email, ','), '') FROM users
		WHERE position(email IN $1) > 0 OR position(phone_e164 IN $1) > 0`, string(tap.bodies[0])).Scan(&leak)
	if err != nil || leak != "" {
		t.Fatalf("contact details reached the LLM (%v)", err)
	}
	// Only the longest lengths go out, never a value: neither the audience's
	// 40 code point name nor any full name is in the request.
	if strings.Contains(string(tap.bodies[0]), seed.LongFirstName) {
		t.Fatal("the longest first name reached the LLM")
	}
	err = d.Admin.QueryRow(context.Background(), `SELECT coalesce(string_agg(id::text, ','), '') FROM users
		WHERE last_name <> '' AND position(first_name || ' ' || last_name IN $1) > 0`, string(tap.bodies[0])).Scan(&leak)
	if err != nil || leak != "" {
		t.Fatalf("names of users %s reached the LLM (%v)", leak, err)
	}
}

// R33c, D22: a person's edit with a stale version is refused and writes
// nothing; without an audience there is nothing to measure the texts against.
func TestPutContentNeedsCurrentVersionAndAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	body := `{"sms_text":"Merhaba","email_subject":"Konu","email_body":"Gövde"}`
	id := s.withSegment(sampleBrief)
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", body, map[string]string{"If-Match": `"1"`}); r.status != 409 || r.code() != "VERSION_CONFLICT" {
		t.Fatalf("stale version: %d %s", r.status, r.raw)
	}
	if n := contentVersions(t, d, id); n != 0 {
		t.Fatalf("%d content versions written", n)
	}
	bare := s.create(sampleBrief).body["id"].(string)
	if r := s.do("PUT", "/api/campaigns/"+bare+"/content", body, map[string]string{"If-Match": `"1"`}); r.status != 409 || r.code() != "SEGMENT_REQUIRED" {
		t.Fatalf("no audience: %d %s", r.status, r.raw)
	}
}

// R7c, D23: a discarded draft is described by codes and numbers, never by
// the model's text: the schema checker's message quotes it ("html" is the
// model's made-up field), so it goes out neither with the discarded drafts
// nor with the final error.
func TestDiscardedDraftCarriesNoRawOutput(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief + " [mock:schema_violation]")
	r, ev := s.streamContent(id, `"2"`)
	if r.status != 200 || count(ev, "draft_discarded") != 3 || last(t, ev).name != "error" {
		t.Fatalf("stream: %d %v", r.status, ev)
	}
	for _, e := range ev {
		if e.name != "draft_discarded" && e.name != "error" {
			continue
		}
		raw, _ := json.Marshal(e.data)
		for _, bad := range []string{"html", "<b>", `"detail"`} {
			if strings.Contains(string(raw), bad) {
				t.Errorf("%s carries %s: %s", e.name, bad, raw)
			}
		}
	}
}

// lockedBuffer collects log lines written from several goroutines.
type lockedBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// R26e, Y24, D23: a shutdown ends a running content stream with UNAVAILABLE,
// which the client may retry, and is not logged as a failed request.
func TestShutdownEndsTheContentStream(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	logs := &lockedBuffer{}
	shutdown, begin := context.WithCancel(context.Background())
	defer begin()
	s := startWith(t, d, testkit.Options{
		OnRequest: tap.onRequest, SlowDelay: 10 * time.Second,
		Log: slog.New(slog.NewTextHandler(logs, nil)), Shutdown: shutdown,
	})
	id := s.withSegment(sampleBrief + " [mock:slow_thinking]")
	got := make(chan []sseEvent, 1)
	go func() {
		req, _ := http.NewRequestWithContext(context.Background(), "POST", s.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", newKey())
		req.Header.Set("If-Match", `"2"`)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			got <- nil
			return
		}
		defer res.Body.Close()
		got <- readEvents(res.Body)
	}()
	tap.wait(t)
	begin()
	var ev []sseEvent
	select {
	case ev = <-got:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream did not end at the shutdown")
	}
	if end := last(t, ev); end.name != "error" || end.data["code"] != "UNAVAILABLE" {
		t.Fatalf("end = %s %v", end.name, end.data)
	}
	if strings.Contains(logs.String(), "request failed") {
		t.Fatalf("the shutdown was logged as a failure:\n%s", logs.String())
	}
}

func warningCodes(t *testing.T, ev []sseEvent) map[string]any {
	t.Helper()
	end := last(t, ev)
	if end.name != "result" {
		t.Fatalf("end = %s %v", end.name, end.data)
	}
	c, _ := end.data["content"].(map[string]any)
	ws, _ := c["warnings"].([]any)
	out := map[string]any{}
	for _, w := range ws {
		m := w.(map[string]any)
		p, _ := m["params"].(map[string]any)
		out[m["code"].(string)] = p["value"]
	}
	return out
}

// R12, user request: the two content scenarios produce warnings the UI shows
// live; the content is still saved (warnings are soft).
func TestR12ScenariosWarn(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)

	id := s.withSegment(sampleBrief + " [mock:wrong_discount]")
	_, ev := s.streamContent(id, `"2"`)
	codes := warningCodes(t, ev)
	if codes["PERCENT_NOT_IN_BRIEF"] != "%50" || codes["OFFER_MISSING"] != "%30" {
		t.Fatalf("wrong_discount warnings = %v", codes)
	}

	id = s.withSegment(sampleBrief + " [mock:invented_link]")
	_, ev = s.streamContent(id, `"2"`)
	if codes := warningCodes(t, ev); codes["URL_NOT_IN_BRIEF"] == nil {
		t.Fatalf("invented_link warnings = %v", codes)
	}
	if n := contentVersions(t, d, id); n != 1 {
		t.Fatalf("%d versions; a warning must not block saving", n)
	}
}

// R10e–g, R9e: the preview renders the worst case with the audience's
// longest values, a chosen recipient with fallbacks, and the unsubscribe
// line once at the end.
func TestPreview(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief)
	if r := s.do("GET", "/api/campaigns/"+id+"/preview", "", nil); r.status != 409 || r.code() != "CONTENT_REQUIRED" {
		t.Fatalf("no content: %d %s", r.status, r.raw)
	}
	body, _ := json.Marshal(map[string]string{
		"sms_text": "{{first_name}}, sepetin %30 indirimle seni bekliyor.", "email_subject": "{{first_name}}, %30 indirim",
		"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
	})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	r := s.do("GET", "/api/campaigns/"+id+"/preview", "", nil)
	wc, _ := r.body["worst_case"].(map[string]any)
	if r.status != 200 || !strings.Contains(fmt.Sprint(wc["sms"]), seed.LongFirstName) || wc["sms_length"].(float64) > 160 {
		t.Fatalf("worst case: %d %s", r.status, r.raw)
	}
	if recs, _ := r.body["recipients"].([]any); len(recs) == 0 || len(recs) > 20 {
		t.Fatalf("recipients: %v", r.body["recipients"])
	}
	tricky := scalar(t, d, `SELECT id FROM users WHERE first_name = '{{last_name}}'`)
	p := s.do("GET", fmt.Sprintf("/api/campaigns/%s/preview?user_id=%d", id, tricky), "", nil)
	rec, _ := p.body["recipient"].(map[string]any)
	sms, mail := fmt.Sprint(rec["sms"]), fmt.Sprint(rec["email_body"])
	if p.status != 200 || strings.Contains(sms, "{{") || !strings.Contains(sms, "Değerli Müşterimiz") {
		t.Fatalf("recipient sms: %d %s", p.status, p.raw)
	}
	if strings.Count(mail, "/abonelik-iptal/") != 1 || !strings.Contains(mail[strings.LastIndex(mail, "\n"):], "/abonelik-iptal/") {
		t.Fatalf("unsubscribe line not once and last: %q", mail)
	}
	outside := scalar(t, d, `SELECT min(id) FROM users WHERE city_code <> 'istanbul'`)
	if r := s.do("GET", fmt.Sprintf("/api/campaigns/%s/preview?user_id=%d", id, outside), "", nil); r.status != 404 {
		t.Fatalf("a user outside the audience: %d %s", r.status, r.raw)
	}
}

// R7b, R11c: the sample brief streams in many pieces into a validated,
// warning-free version; an edit makes a new version and the LLM's stays.
func TestGenerateContentForTheSampleBrief(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief)
	r, ev := s.streamContent(id, `"2"`)
	if r.status != 200 || r.header.Get("X-Accel-Buffering") != "no" || ev[0].name != "started" || count(ev, "field_delta") < 5 {
		t.Fatalf("status %d, %d deltas, first %v", r.status, count(ev, "field_delta"), ev)
	}
	end := last(t, ev)
	c, _ := end.data["content"].(map[string]any)
	if end.name != "result" || end.data["version"] != float64(3) || c["source"] != "llm" {
		t.Fatalf("result = %v", end.data)
	}
	if ws, _ := c["warnings"].([]any); len(ws) != 0 {
		t.Fatalf("warnings on the sample brief: %v", ws)
	}
	texts := c["content"].(map[string]any)
	body, _ := json.Marshal(map[string]any{"sms_text": texts["sms_text"], "email_subject": "Yeni konu", "email_body": texts["email_body"]})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"3"`}); r.status != 200 {
		t.Fatalf("edit: %d %s", r.status, r.raw)
	}
	if n := contentVersions(t, d, id); n != 2 {
		t.Fatalf("%d versions; the LLM's first version must stay", n)
	}
}

// fieldCodes are the field error codes of an event's data.
func fieldCodes(data map[string]any) []string {
	var out []string
	errs, _ := data["errors"].([]any)
	for _, e := range errs {
		if m, ok := e.(map[string]any); ok {
			code, _ := m["code"].(string)
			out = append(out, code)
		}
	}
	return out
}

// R8c, R10b, R27c, D21: the limit and variable scenarios of the mock run
// through the real repair loop. A too long SMS once is thrown away and
// written again; an always too long SMS or an unknown variable ends as
// LLM_OUTPUT_INVALID with the field error. Nothing invalid is saved.
func TestContentScenariosForLimitsAndVariables(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)

	id := s.withSegment(sampleBrief + " [mock:sms_too_long_once]")
	_, ev := s.streamContent(id, `"2"`)
	if end := last(t, ev); end.name != "result" {
		t.Fatalf("sms_too_long_once ended with %s %v", end.name, end.data)
	}
	var discarded []string
	for _, e := range ev {
		if e.name == "draft_discarded" {
			discarded = append(discarded, fieldCodes(e.data)...)
		}
	}
	if count(ev, "draft_discarded") != 1 || !slices.Contains(discarded, "SMS_TOO_LONG") {
		t.Fatalf("sms_too_long_once: discarded %d drafts with %v", count(ev, "draft_discarded"), discarded)
	}
	if n := contentVersions(t, d, id); n != 1 {
		t.Fatalf("sms_too_long_once: %d versions", n)
	}

	for _, c := range []struct{ scenario, code string }{{"sms_too_long", "SMS_TOO_LONG"}, {"unknown_variable", "UNKNOWN_VARIABLE"}} {
		id := s.withSegment(sampleBrief + " [mock:" + c.scenario + "]")
		_, ev := s.streamContent(id, `"2"`)
		end := last(t, ev)
		if end.name != "error" || end.data["code"] != "LLM_OUTPUT_INVALID" || !slices.Contains(fieldCodes(end.data), c.code) {
			t.Fatalf("%s ended with %s %v", c.scenario, end.name, end.data)
		}
		if count(ev, "draft_discarded") != 3 {
			t.Fatalf("%s: %d drafts discarded, want the first answer and two repairs", c.scenario, count(ev, "draft_discarded"))
		}
		if n := contentVersions(t, d, id); n != 0 {
			t.Fatalf("%s: %d versions saved", c.scenario, n)
		}
	}
}

// Flow audit, group 3: a shutdown also ends a running audience generation
// (it is not a stream, but it waits on the model for as long): the client
// gets UNAVAILABLE at once, the lease is released, nothing is logged as a
// failure, and the drain does not wait for the model.
func TestShutdownEndsTheAudienceGeneration(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	logs := &lockedBuffer{}
	shutdown, begin := context.WithCancel(context.Background())
	defer begin()
	s := startWith(t, d, testkit.Options{
		OnRequest: tap.onRequest, SlowDelay: 10 * time.Second,
		Log: slog.New(slog.NewTextHandler(logs, nil)), Shutdown: shutdown,
	})
	id, _ := s.create(sampleBrief + " [mock:slow]").body["id"].(string)
	got := make(chan response, 1)
	go func() { got <- s.generate(id, `"1"`) }()
	tap.wait(t)
	begun := time.Now()
	begin()
	var r response
	select {
	case r = <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("the audience generation did not end at the shutdown")
	}
	if r.status != http.StatusServiceUnavailable || r.code() != "UNAVAILABLE" || time.Since(begun) > 3*time.Second {
		t.Fatalf("%d %s after %s", r.status, r.raw, time.Since(begun))
	}
	if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND gen_lease_token IS NOT NULL`, id); n != 0 {
		t.Fatal("the lease was kept")
	}
	if strings.Contains(logs.String(), "request failed") {
		t.Fatalf("the shutdown was logged as a failure:\n%s", logs.String())
	}
}
