// Package e2e_test holds the end-to-end test of the sample brief (R44). It
// drives the HTTP API the way the SPA does, against a real database and the
// mocks, in process. Phase 4 grows it milestone by milestone: M2 added the
// audience, M3 the content; M4 adds approval, sending and the dashboard.
package e2e_test

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"scc/internal/content"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

const sampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

type client struct {
	t    *testing.T
	base string
}

func (c client) call(method, path, body, ifMatch string, out any) (int, http.Header) {
	c.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
		key := make([]byte, 12)
		_, _ = rand.Read(key)
		req.Header.Set("Idempotency-Key", hex.EncodeToString(key))
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			c.t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
		}
	}
	return res.StatusCode, res.Header
}

type detail struct {
	ID         string `json:"id"`
	Version    int    `json:"version"`
	Status     string `json:"status"`
	Generation struct {
		InProgress bool `json:"in_progress"`
	} `json:"generation"`
	Segment *struct {
		Source string `json:"source"`
		Rule   struct {
			Conditions  json.RawMessage `json:"conditions"`
			Unmapped    []string        `json:"unmapped"`
			ChannelHint string          `json:"channel_hint"`
		} `json:"rule"`
		Counts struct {
			SMS   struct{ Reachable int } `json:"sms"`
			Email struct{ Reachable int } `json:"email"`
		} `json:"counts"`
		Warnings []json.RawMessage `json:"warnings"`
	} `json:"segment"`
}

func TestSampleBriefEndToEnd(t *testing.T) {
	d := testdb.Seeded(t)
	// The mock provider fails now and then, as compose does (R18f).
	stack := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: testkit.DefaultFaults(), FastForward: true})
	c := client{t: t, base: stack.URL}

	// 1. The marketer writes the brief.
	var created detail
	if code, h := c.call("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`"}`, "", &created); code != 201 || h.Get("Location") == "" {
		t.Fatalf("create: %d", code)
	}

	// 2. Claude (here mock-llm) turns it into the audience rule (R2b) and the
	// audience is counted (R4).
	var generated detail
	if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/segment", `{}`, `"1"`, &generated); code != 200 {
		t.Fatalf("generate: %d", code)
	}
	var got detail
	if code, _ := c.call("GET", "/api/campaigns/"+created.ID, "", "", &got); code != 200 || got.Segment == nil {
		t.Fatalf("read back: %d", code)
	}
	want := `[{"field":"city","op":"in","values":["istanbul"]},` +
		`{"field":"cart_add_count","op":"gte","value":1,"window_days":30},` +
		`{"field":"purchase_count","op":"eq","value":0,"window_days":30}]`
	if string(got.Segment.Rule.Conditions) != want || len(got.Segment.Rule.Unmapped) != 0 || got.Segment.Source != "llm" {
		t.Fatalf("rule = %s, unmapped %v, source %s", got.Segment.Rule.Conditions, got.Segment.Rule.Unmapped, got.Segment.Source)
	}
	sms, email := testkit.SampleBriefReach(t, d.App)
	if got.Segment.Counts.SMS.Reachable != sms || got.Segment.Counts.Email.Reachable != email {
		t.Fatalf("reachable sms=%d email=%d, reference sms=%d email=%d",
			got.Segment.Counts.SMS.Reachable, got.Segment.Counts.Email.Reachable, sms, email)
	}
	if len(got.Segment.Warnings) != 0 || got.Version != 2 || got.Status != "draft" || got.Generation.InProgress {
		t.Fatalf("detail after the audience step: %+v", got)
	}

	// 3. The SMS and the e-mail stream in (R7b) and are validated at the end
	// (R7c); the sample brief raises no R12 warning.
	deltas, end := c.streamContent(created.ID, `"2"`)
	if deltas < 5 || end.name != "result" {
		t.Fatalf("content stream: %d deltas, end %s %s", deltas, end.name, end.data)
	}
	var withContent struct {
		Version int `json:"version"`
		Content *struct {
			Source   string            `json:"source"`
			Warnings []json.RawMessage `json:"warnings"`
		} `json:"content"`
	}
	if err := json.Unmarshal([]byte(end.data), &withContent); err != nil || withContent.Content == nil {
		t.Fatalf("result: %v %s", err, end.data)
	}
	if withContent.Version != 3 || withContent.Content.Source != "llm" || len(withContent.Content.Warnings) != 0 {
		t.Fatalf("content after generation: %s", end.data)
	}

	// 4. In the worst case of the audience (its 40-character name, R10e) the
	// SMS fits 160 and the subject 80 (R8, R9, Y4).
	var preview struct {
		WorstCase struct {
			SMSLength  int `json:"sms_length"`
			SubjectLen int `json:"subject_length"`
		} `json:"worst_case"`
	}
	if code, _ := c.call("GET", "/api/campaigns/"+created.ID+"/preview", "", "", &preview); code != 200 {
		t.Fatalf("preview: %d", code)
	}
	if w := preview.WorstCase; w.SMSLength == 0 || w.SMSLength > 160 || w.SubjectLen == 0 || w.SubjectLen > 80 {
		t.Fatalf("worst case: %+v", w)
	}

	// 5. The person approves; there is nothing to accept (R13a, R13e).
	var approved struct {
		Status   string `json:"status"`
		Version  int    `json:"version"`
		Approval *struct {
			ApprovedBy string `json:"approved_by"`
		} `json:"approval"`
	}
	if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/approve", `{}`, `"3"`, &approved); code != 200 ||
		approved.Status != "approved" || approved.Version != 3 || approved.Approval == nil {
		t.Fatalf("approve: %d %+v", code, approved)
	}

	// 6. Send: the reachable audience is queued (R4c, R14a).
	var queued struct {
		Status string         `json:"status"`
		Queued map[string]int `json:"queued"`
	}
	if code, _ := c.call("POST", "/api/campaigns/"+created.ID+"/send", `{}`, `"3"`, &queued); code != 202 ||
		queued.Status != "sending" || queued.Queued["sms"] != sms || queued.Queued["email"] != email {
		t.Fatalf("send: %d %+v", code, queued)
	}

	// 7. The dashboard's numbers add up at every moment (R20c) until the
	// campaign completes (R20e).
	type counters struct {
		Total, Pending, InFlight, Retry, Sent, Failed, Skipped int
	}
	var stats struct {
		Status string   `json:"status"`
		Totals counters `json:"totals"`
	}
	deadline := time.Now().Add(90 * time.Second)
	for {
		var raw struct {
			Status    string          `json:"status"`
			Expanding bool            `json:"expanding"`
			Variants  json.RawMessage `json:"variants"`
			Totals    struct {
				Total    int `json:"total"`
				Pending  int `json:"pending"`
				InFlight int `json:"in_flight"`
				Retry    int `json:"retry"`
				Sent     int `json:"sent"`
				Failed   int `json:"failed"`
				Skipped  int `json:"skipped"`
			} `json:"totals"`
		}
		if code, _ := c.call("GET", "/api/campaigns/"+created.ID+"/stats", "", "", &raw); code != 200 {
			t.Fatalf("stats: %d", code)
		}
		// D30: one text set, no per-set counters.
		if raw.Variants != nil {
			t.Fatalf("a single-set campaign reports variants: %s", raw.Variants)
		}
		tt := raw.Totals
		// The worker creates the messages in one transaction (D24): every
		// snapshot read here shows none of them or all of them.
		want := sms + email
		if raw.Expanding {
			want = 0
		}
		if tt.Pending+tt.InFlight+tt.Retry+tt.Sent+tt.Failed+tt.Skipped != tt.Total || tt.Total != want {
			t.Fatalf("the dashboard does not add up (expanding %v): %+v", raw.Expanding, tt)
		}
		stats.Status, stats.Totals = raw.Status, counters(tt)
		if strings.HasPrefix(raw.Status, "completed") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("still %s: %+v", raw.Status, tt)
		}
		time.Sleep(100 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	if stats.Status != "completed" || stats.Totals.Sent != sms+email {
		t.Fatalf("finished %s with %+v", stats.Status, stats.Totals)
	}

	// 8. The two checks of the send (user request, D24): what the dashboard
	// calls sent is what the provider accepted, no message twice, and the
	// provider never said "too fast" (its injected 429s are counted apart).
	for _, ch := range testkit.SendCheck(t, d.Admin, created.ID) {
		if ch.Sent != ch.Accepted || ch.DuplicateAddresses != 0 || ch.DoubleAccept != 0 || ch.RateLimited != 0 ||
			ch.Peak > 100 || ch.Requests != ch.Attempts {
			t.Errorf("send-check %+v", ch)
		}
	}

	// 9. R44, R6d, R8, R9, R10g, R13d: nobody without consent got a message;
	// every SMS fits 160 and every subject 80 as the provider got them; no
	// template leftovers; each body is the approved version rendered again,
	// byte for byte, and the provider got exactly those bytes.
	ctx := context.Background()
	var n int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
		JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1 AND
		((m.channel = 'sms' AND u.sms_consent IS NOT TRUE) OR (m.channel = 'email' AND u.email_consent IS NOT TRUE))`, created.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d messages reached people without consent (%v)", n, err)
	}
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
		WHERE m.campaign_id = $1 AND (char_length(r.payload->>'text') > 160 OR char_length(r.payload->>'subject') > 80
		  OR r.payload::text LIKE '%{{%' OR r.payload::text LIKE '%<no value>%' OR r.payload::text LIKE '%null%')`, created.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("%d payloads break a limit or leak a template (%v)", n, err)
	}
	rows, err := d.Admin.Query(ctx, `SELECT m.id::text, m.channel, m.vars, m.rendered, r.payload, cv.sms_text, cv.email_subject,
		cv.email_body, c.approved_sms_footer, c.cta_url, m.content_version_id = c.approved_content_version_id
		FROM messages m JOIN campaigns c ON c.id = m.campaign_id JOIN content_versions cv ON cv.id = m.content_version_id
		JOIN mock_provider.reservations r ON r.key = m.id::text WHERE m.campaign_id = $1`, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for rows.Next() {
		var (
			id, channel, footer string
			vars                map[string]string
			rendered, payload   map[string]string
			tpl                 content.Content
			cta                 *string
			approvedVersion     bool
		)
		if err := rows.Scan(&id, &channel, &vars, &rendered, &payload, &tpl.SMSText, &tpl.EmailSubject, &tpl.EmailBody,
			&footer, &cta, &approvedVersion); err != nil {
			t.Fatal(err)
		}
		again, err := content.Message(channel, tpl, vars, footer, cta,
			content.UnsubscribeURL("http://127.0.0.1:8088", testkit.TestUnsubscribeKey, id))
		if err != nil || !approvedVersion {
			t.Fatalf("%s: %v (approved version %v)", id, err, approvedVersion)
		}
		want := map[string]string{"text": again.Text}
		if channel == "email" {
			want = map[string]string{"subject": again.Subject, "body": again.Body}
		}
		for k, v := range want {
			if rendered[k] != v || payload[k] != v {
				t.Fatalf("%s: %s differs:\n rendered %q\n provider %q\n again    %q", id, k, rendered[k], payload[k], v)
			}
		}
		checked++
	}
	if err := rows.Err(); err != nil || checked != sms+email {
		t.Fatalf("checked %d of %d (%v)", checked, sms+email, err)
	}
}

type event struct{ name, data string }

// streamContent reads the content stream: the number of field deltas and the
// last event.
func (c client) streamContent(id, ifMatch string) (int, event) {
	c.t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), "POST", c.base+"/api/campaigns/"+id+"/content", strings.NewReader(`{}`))
	if err != nil {
		c.t.Fatal(err)
	}
	key := make([]byte, 12)
	_, _ = rand.Read(key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", hex.EncodeToString(key))
	req.Header.Set("If-Match", ifMatch)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer res.Body.Close()
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	deltas := 0
	var cur, last event
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			cur.data = strings.TrimPrefix(line, "data: ")
		case line == "" && cur.name != "":
			if cur.name == "field_delta" {
				deltas++
			}
			last, cur = cur, event{}
		}
	}
	return deltas, last
}
