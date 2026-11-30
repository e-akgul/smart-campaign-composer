package api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// readySMS fits the sample audience and repeats the brief's offer: no
// warnings.
const readySMS = "{{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle tamamla."

func (s server) approve(id, ifMatch, body string) response {
	s.t.Helper()
	return s.do("POST", "/api/campaigns/"+id+"/approve", body, map[string]string{"If-Match": ifMatch})
}

func (s server) send(id, ifMatch string) response {
	s.t.Helper()
	return s.do("POST", "/api/campaigns/"+id+"/send", `{}`, map[string]string{"If-Match": ifMatch})
}

// ready gives a new campaign the sample audience and a hand-written content:
// version 3.
func (s server) ready(brief, sms string) string {
	s.t.Helper()
	id := s.withSegment(brief)
	body, _ := json.Marshal(map[string]string{
		"sms_text": sms, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
		"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
	})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
		s.t.Fatalf("content: %d %s", r.status, r.raw)
	}
	return id
}

func expectCode(t *testing.T, r response, status int, code string) {
	t.Helper()
	if r.status != status || r.code() != code {
		t.Fatalf("got %d %s, want %d %s: %s", r.status, r.code(), status, code, r.raw)
	}
}

// revokeAll takes back every consent of the sample audience's city.
func revokeAll(t *testing.T, d *testdb.DB) {
	t.Helper()
	if _, err := d.Admin.Exec(context.Background(),
		`UPDATE users SET sms_consent = false, email_consent = false WHERE city_code = 'istanbul'`); err != nil {
		t.Fatal(err)
	}
}

func warningIDs(t *testing.T, s server, id string) []string {
	t.Helper()
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	r, _ := g.body["readiness"].(map[string]any)
	ws, _ := r["warnings"].([]any)
	out := []string{}
	for _, w := range ws {
		out = append(out, w.(map[string]any)["id"].(string))
	}
	return out
}

// S6, R13a, R13e, D19: only a campaign with an audience and a content is
// approved, at the version the person saw. The record names who approved it
// and when; approval does not change the version (architecture §4).
func TestApproveChecksTheCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	bare := s.create(sampleBrief).body["id"].(string)
	expectCode(t, s.approve(bare, `"1"`, `{}`), 409, "SEGMENT_REQUIRED")
	seg := s.withSegment(sampleBrief)
	expectCode(t, s.approve(seg, `"2"`, `{}`), 409, "CONTENT_REQUIRED")
	id := s.ready(sampleBrief, readySMS)
	expectCode(t, s.approve(id, `"2"`, `{}`), 409, "VERSION_CONFLICT")
	r := s.approve(id, `"3"`, `{}`)
	if r.status != 200 || r.body["status"] != "approved" || r.body["version"] != float64(3) {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	a, _ := r.body["approval"].(map[string]any)
	if a["approved_by"] != "demo-operator" || a["approved_at"] == nil || fmt.Sprint(a["channels"]) != "[sms email]" {
		t.Fatalf("approval record: %v", a)
	}
	expectCode(t, s.approve(id, `"3"`, `{}`), 409, "INVALID_TRANSITION")
}

// R12c, R13g: every warning is accepted one by one and with a reason; the
// acceptance is part of the approval record.
func TestApproveNeedsTheWarningsAccepted(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, "{{first_name}}, sepetindeki ürünler %50 indirimle seni bekliyor!")
	ids := warningIDs(t, s, id)
	if len(ids) < 2 {
		t.Fatalf("warnings %v, want the %%50 and the missing %%30", ids)
	}
	r := s.approve(id, `"3"`, `{"acks":[]}`)
	expectCode(t, r, 422, "WARNINGS_NOT_ACCEPTED")
	e, _ := r.body["error"].(map[string]any)
	p, _ := e["params"].(map[string]any)
	if fmt.Sprint(p["missing"]) != fmt.Sprint(ids) {
		t.Fatalf("missing %v, want %v", p["missing"], ids)
	}
	acks, _ := json.Marshal(ids)
	expectCode(t, s.approve(id, `"3"`, `{"acks":`+string(acks)+`}`), 422, "APPROVAL_NOTE_REQUIRED")
	r = s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"Oran bilerek değişti."}`)
	if r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	a, _ := r.body["approval"].(map[string]any)
	var accepted []string
	for _, w := range a["accepted_warnings"].([]any) {
		accepted = append(accepted, w.(map[string]any)["id"].(string))
	}
	if !slices.Equal(accepted, ids) || a["note"] != "Oran bilerek değişti." {
		t.Fatalf("approval record: %v", a)
	}
}

// R4e: an audience nobody can be reached in blocks approval.
func TestApproveRefusesAnEmptyAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	revokeAll(t, d)
	expectCode(t, s.approve(id, `"3"`, `{}`), 409, "AUDIENCE_EMPTY")
}

// Y4, D22: approval measures the content in the audience of now. A longer
// name that joined the audience after the content was written pushes the
// SMS over 160.
func TestApproveMeasuresTheCurrentAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, "{{first_name}} "+strings.Repeat("a", 119)) // 40 + 1 + 119 = 160
	phone := fmt.Sprintf("+90555%07d", 900001)
	if _, err := d.Admin.Exec(context.Background(), `INSERT INTO users
		(id, first_name, last_name, phone_raw, phone_e164, city_code, language, sms_consent, email_consent, created_at)
		VALUES (900001, $1, 'Uzun', $2, $2, 'istanbul', 'tr', true, false, clock.app_now())`,
		strings.Repeat("Ş", 45), phone); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(context.Background(), `INSERT INTO user_events (id, user_id, type, occurred_at)
		SELECT max(id) + 1, 900001, 'cart_add', clock.app_now() - interval '3 days' FROM user_events`); err != nil {
		t.Fatal(err)
	}
	r := s.approve(id, `"3"`, `{}`)
	expectCode(t, r, 422, "CONTENT_INVALID")
	if !strings.Contains(r.raw, "SMS_TOO_LONG") {
		t.Fatalf("errors: %s", r.raw)
	}
}

// D8, D20: a running generation would change what is approved; approval
// waits for it.
func TestApproveWhileGeneratingIsRefused(t *testing.T) {
	d := testdb.Seeded(t)
	tap := newTap(false)
	s := startWith(t, d, testkit.Options{OnRequest: tap.onRequest, SlowDelay: 10 * time.Second})
	id := s.ready(sampleBrief+" [mock:slow_thinking]", readySMS)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		req, _ := http.NewRequestWithContext(ctx, "POST", s.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", newKey())
		req.Header.Set("If-Match", `"3"`)
		if res, err := http.DefaultClient.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, res.Body)
			_ = res.Body.Close()
		}
	}()
	t.Cleanup(func() { cancel(); <-done })
	tap.wait(t)
	expectCode(t, s.approve(id, `"3"`, `{}`), 409, "GENERATION_IN_PROGRESS")
}

// R13b: an edit after approval drops it; the campaign is a draft again.
func TestEditAfterApprovalDropsIt(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	r := s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com/sepet"}`, map[string]string{"If-Match": `"3"`})
	if r.status != 200 || r.body["status"] != "draft" || r.body["version"] != float64(4) || r.body["approval"] != nil {
		t.Fatalf("edit: %d %s", r.status, r.raw)
	}
}

// R33a, D13: the same key and body get the same answer and one approval;
// the same key with another body is refused.
func TestApproveReplaysTheSameRequest(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	h := map[string]string{"If-Match": `"3"`, "Idempotency-Key": newKey()}
	a := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, h)
	b := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, h)
	if a.status != 200 || b.status != 200 || a.raw != b.raw {
		t.Fatalf("replay: %d %d\n%s\n%s", a.status, b.status, a.raw, b.raw)
	}
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/approve", `{"note":"başka"}`, h), 422, "IDEMPOTENCY_KEY_REUSED")
}

// R33a, D13: a stored answer belongs to the version it was given at: the
// same key and body with another If-Match is refused, not replayed.
func TestApproveReplayNeedsTheSameVersion(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	key := newKey()
	if r := s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, map[string]string{"If-Match": `"3"`, "Idempotency-Key": key}); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/approve", `{}`, map[string]string{"If-Match": `"4"`, "Idempotency-Key": key}),
		422, "IDEMPOTENCY_KEY_REUSED")
}

// R13g, D22: a long tracking link in the content gives a warning that can be
// accepted like any other: its id stays short.
func TestApproveAcceptsALongLinkWarning(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.withSegment(sampleBrief)
	link := "https://kampanya.example.com/sepet?utm_source=sms&utm_campaign=" + strings.Repeat("x", 250)
	body, _ := json.Marshal(map[string]string{
		"sms_text": readySMS, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
		"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor: " + link,
	})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	ids := warningIDs(t, s, id)
	if len(ids) != 1 || !strings.HasPrefix(ids[0], "URL_NOT_IN_BRIEF:") {
		t.Fatalf("warnings %v, want the link", ids)
	}
	acks, _ := json.Marshal(ids)
	if r := s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"İzleme bağlantısı bilerek eklendi."}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
}

// Y4, R36b: the reason is measured in code points after NFC, where some
// characters grow: too long is a 422 on the field, never a database error.
func TestApproveMeasuresTheNoteAfterNFC(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	// 300 code points in the request; U+0958 is two after NFC.
	grows, _ := json.Marshal(map[string]string{"note": strings.Repeat("\u0958", 300)})
	r := s.approve(id, `"3"`, string(grows))
	expectCode(t, r, 422, "VALIDATION_FAILED")
	e, _ := r.body["error"].(map[string]any)
	fields, _ := e["errors"].([]any)
	if len(fields) != 1 || fields[0].(map[string]any)["path"] != "/note" || fields[0].(map[string]any)["code"] != "OUT_OF_RANGE" {
		t.Fatalf("field errors %v", e["errors"])
	}
	fits, _ := json.Marshal(map[string]string{"note": strings.Repeat("🌸", 500)})
	if r := s.approve(id, `"3"`, string(fits)); r.status != 200 {
		t.Fatalf("500 code points: %d %s", r.status, r.raw)
	}
}

// R13c, D19: only an approved campaign is sent, at its version.
func TestSendNeedsAnApprovedCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	expectCode(t, s.send(id, `"3"`), 409, "INVALID_TRANSITION")
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	expectCode(t, s.send(id, `"2"`), 409, "VERSION_CONFLICT")
}

func messages(t *testing.T, d *testdb.DB, id, channel string) int {
	return scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = $2`, id, channel)
}

// S8, S11, R4c, Y8, D3: sending queues one message per reachable person, address and
// channel, with the values of the moment; the campaign can no longer be
// edited (S8).
func TestSendQueuesTheReachableAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	r := s.send(id, `"3"`)
	if r.status != 202 || r.body["status"] != "sending" || r.body["send_started_at"] == nil {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	sms, email := testkit.SampleBriefReach(t, d.App)
	q, _ := r.body["queued"].(map[string]any)
	if q["sms"] != float64(sms) || q["email"] != float64(email) {
		t.Fatalf("queued %v, want %d %d", q, sms, email)
	}
	testkit.Expand(t, d.App, id)
	if messages(t, d, id, "sms") != sms || messages(t, d, id, "email") != email {
		t.Fatal("messages differ from the reachable audience")
	}
	if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
		AND (status <> 'pending' OR vars->>'first_name' IS NULL OR id <> message_id(campaign_id, channel, user_id))`, id); n != 0 {
		t.Fatalf("%d messages are not fresh, snapshotted and keyed by message_id()", n)
	}
	// Users 17 and 18 share a phone number: one SMS (Y8).
	if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms' AND user_id IN (17, 18)`, id); n != 1 {
		t.Fatalf("%d SMS for one shared number", n)
	}
	expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com"}`, map[string]string{"If-Match": `"3"`}), 409, "INVALID_TRANSITION")
}

// R14a, D24: the send answers as soon as the campaign is sending, with the
// audience it will queue; the worker creates the messages afterwards. Until
// then the live status says so.
func TestSendAnswersBeforeTheMessagesExist(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	r := s.send(id, `"3"`)
	if r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	sms, email := testkit.SampleBriefReach(t, d.App)
	q, _ := r.body["queued"].(map[string]any)
	if q["sms"] != float64(sms) || q["email"] != float64(email) {
		t.Fatalf("queued %v, want %d %d", q, sms, email)
	}
	if n := messages(t, d, id, "sms") + messages(t, d, id, "email"); n != 0 {
		t.Fatalf("%d messages before the expansion", n)
	}
	if st := s.do("GET", "/api/campaigns/"+id+"/stats", "", nil); st.body["expanding"] != true || st.body["status"] != "sending" {
		t.Fatalf("stats before the expansion: %s", st.raw)
	}
	testkit.Expand(t, d.App, id)
	if messages(t, d, id, "sms") != sms || messages(t, d, id, "email") != email {
		t.Fatal("the expansion did not queue the reachable audience")
	}
	if st := s.do("GET", "/api/campaigns/"+id+"/stats", "", nil); st.body["expanding"] != false {
		t.Fatalf("stats after the expansion: %s", st.raw)
	}
}

// R4f, Y6: a closed channel creates no messages.
func TestSendSkipsAClosedChannel(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	c := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","channels":["sms"]}`, nil)
	id := c.body["id"].(string)
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	body, _ := json.Marshal(map[string]string{"sms_text": readySMS, "email_subject": "Konu", "email_body": "Gövde"})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	if r := s.send(id, `"3"`); r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	testkit.Expand(t, d.App, id)
	sms, _ := testkit.SampleBriefReach(t, d.App)
	if messages(t, d, id, "email") != 0 || messages(t, d, id, "sms") != sms {
		t.Fatal("a closed channel got messages")
	}
}

// R4e: when nobody is reachable at send time nothing is queued and the
// campaign stays approved.
func TestSendRollsBackAnEmptyAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	revokeAll(t, d)
	expectCode(t, s.send(id, `"3"`), 409, "AUDIENCE_EMPTY")
	if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status = 'approved' AND send_started_at IS NULL`, id); n != 1 {
		t.Fatal("the campaign left approved")
	}
	if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != 0 {
		t.Fatalf("%d messages kept", n)
	}
}

// S2, R33b, R16d: twenty parallel sends make one run; a repeated request with
// the same key gets the same 202.
func TestParallelSendsMakeOneRun(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	key := newKey()
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		status []int
		bodies []string
	)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := newKey()
			if i < 2 {
				k = key // two of them are the same request
			}
			req, _ := http.NewRequestWithContext(context.Background(), "POST", s.base+"/api/campaigns/"+id+"/send", strings.NewReader(`{}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", k)
			req.Header.Set("If-Match", `"3"`)
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				return
			}
			raw, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			mu.Lock()
			defer mu.Unlock()
			status = append(status, res.StatusCode)
			if res.StatusCode == 202 {
				bodies = append(bodies, string(raw))
			}
		}(i)
	}
	wg.Wait()
	runs := map[string]bool{}
	for _, b := range bodies {
		runs[b] = true
	}
	if len(status) != 20 || len(runs) != 1 || slices.ContainsFunc(status, func(c int) bool { return c != 202 && c != 409 }) {
		t.Fatalf("statuses %v, %d distinct 202 bodies", status, len(runs))
	}
	testkit.Expand(t, d.App, id)
	sms, email := testkit.SampleBriefReach(t, d.App)
	if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != sms+email {
		t.Fatalf("%d messages, want %d", n, sms+email)
	}
}

// R14a: the send to the whole seed (5,000 people, about 7,000 messages)
// answers within 500 ms, here under the race detector too: it counts the
// audience and leaves the messages to the worker (D24).
func TestSendOfTheWholeSeedIsQuick(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	everyone := `{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}`
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", everyone, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	body, _ := json.Marshal(map[string]string{"sms_text": readySMS, "email_subject": "Konu %30", "email_body": "Gövde"})
	if r := s.do("PUT", "/api/campaigns/"+id+"/content", string(body), map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	acks, _ := json.Marshal(warningIDs(t, s, id))
	if r := s.approve(id, `"3"`, `{"acks":`+string(acks)+`,"note":"Herkese duyuru."}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	began := time.Now()
	r := s.send(id, `"3"`)
	took := time.Since(began)
	if r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	q, _ := r.body["queued"].(map[string]any)
	sms, _ := q["sms"].(float64)
	email, _ := q["email"].(float64)
	t.Logf("send took %v for %v messages", took, sms+email)
	if sms+email < 5000 || took > 500*time.Millisecond {
		t.Fatalf("send took %v for %v messages", took, sms+email)
	}
	testkit.Expand(t, d.App, id)
	if n := scalar(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != int(sms+email) {
		t.Fatalf("%d messages, %v queued", n, sms+email)
	}
}

// User request, D24: the demo brief selects thousands of people without the
// broad-audience warning, and its content raises no accuracy warning, so the
// demo goes straight to approval.
func TestDemoBriefAudience(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(testkit.DemoBrief).body["id"].(string)
	r := s.generate(id, `"1"`)
	if r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	seg, _ := r.body["segment"].(map[string]any)
	rule, _ := seg["rule"].(map[string]any)
	got, _ := json.Marshal(rule["conditions"])
	want := `[{"field":"language","op":"in","values":["tr"]},{"field":"purchase_count","op":"gte","value":1,"window_days":180}]`
	if string(got) != want {
		t.Fatalf("rule %s, want %s", got, want)
	}
	counts, _ := seg["counts"].(map[string]any)
	reach := func(ch string) float64 { return counts[ch].(map[string]any)["reachable"].(float64) }
	if ws, _ := seg["warnings"].([]any); len(ws) != 0 || counts["matched"] != float64(2405) || reach("sms") != 1607 || reach("email") != 1788 {
		t.Fatalf("warnings %v, reachable sms %v email %v", seg["warnings"], reach("sms"), reach("email"))
	}
	resp, ev := s.streamContent(id, `"2"`)
	end := last(t, ev)
	c, _ := end.data["content"].(map[string]any)
	if resp.status != 200 || end.name != "result" || len(c["warnings"].([]any)) != 0 {
		t.Fatalf("content: %d %s %v", resp.status, end.name, end.data)
	}
}
