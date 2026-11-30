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
	stack := testkit.StartStack(t, d.App, testkit.Options{})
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
	// M4: approval, sending, dashboard, completed.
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
