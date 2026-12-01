package testkit

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/campaign"
)

// EveryoneRule selects every seed user (Turkish and English speakers):
// about 7,000 messages over both channels.
const EveryoneRule = `{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}`

// SampleRule is the sample brief's agreed rule (Y2).
const SampleRule = `{"conditions":[{"field":"city","op":"in","values":["istanbul"]},
	{"field":"cart_add_count","op":"gte","value":1,"window_days":30},
	{"field":"purchase_count","op":"eq","value":0,"window_days":30}]}`

// SampleBrief is the case's sample brief.
const SampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

// DemoBrief selects thousands of people (README "Demo"): enough messages for
// the dashboard to show the rate limit at work for about 20 s (D24).
const DemoBrief = "Türkçe konuşan ve son 6 ayda alışveriş yapan kullanıcılara SMS ve e-posta ile %10 indirim duyurusu gönder."

// SampleContent fits the sample audience and repeats the brief's offer: no
// warnings.
var SampleContent = map[string]string{
	"sms_text":      "{{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle tamamla.",
	"email_subject": "{{first_name}}, sepetinde %30 indirim var",
	"email_body":    "Merhaba {{first_name}},\n\nSepetindeki ürünler %30 indirimle seni bekliyor.",
}

// Call sends one API request with a fresh Idempotency-Key and decodes the
// JSON answer into out (when not nil); it returns the status.
func Call(t testing.TB, base, method, path string, body any, ifMatch int, out any) int {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, base+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
		k := make([]byte, 12)
		_, _ = rand.Read(k)
		req.Header.Set("Idempotency-Key", hex.EncodeToString(k))
	}
	if ifMatch > 0 {
		req.Header.Set("If-Match", `"`+strconv.Itoa(ifMatch)+`"`)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	if out != nil {
		if err := json.Unmarshal(raw, out); err != nil {
			t.Fatalf("%s %s: %d %s", method, path, res.StatusCode, raw)
		}
	}
	return res.StatusCode
}

// SendingCampaign takes a campaign through audience, content, approval and
// send by hand (no LLM): the given rule and channels, SampleContent. Every
// warning is accepted. It returns the campaign id once its messages exist.
func SendingCampaign(t testing.TB, s Stack, channels []string, rule string) string {
	t.Helper()
	id := AcceptedSend(t, s, channels, rule)
	Expand(t, s.DB, id)
	return id
}

// AcceptedSend is SendingCampaign up to the 202: the campaign is sending and
// its messages are not created yet (R14a, D24).
func AcceptedSend(t testing.TB, s Stack, channels []string, rule string) string {
	t.Helper()
	id := ApprovedCampaign(t, s, channels, rule)
	if st := Call(t, s.URL, "POST", "/api/campaigns/"+id+"/send", map[string]any{}, 3, nil); st != 202 {
		t.Fatalf("send: %d", st)
	}
	return id
}

// ApprovedCampaign creates a campaign with the rule and the sample content
// and approves it (version 3), without sending it.
func ApprovedCampaign(t testing.TB, s Stack, channels []string, rule string) string {
	t.Helper()
	base := s.URL
	var c struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	if s := Call(t, base, "POST", "/api/campaigns", map[string]any{"brief": SampleBrief, "channels": channels}, 0, &c); s != 201 {
		t.Fatalf("create: %d", s)
	}
	var r json.RawMessage = []byte(rule)
	if s := Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", r, 1, nil); s != 200 {
		t.Fatalf("segment: %d", s)
	}
	var d struct {
		Readiness struct {
			Warnings []struct {
				ID string `json:"id"`
			} `json:"warnings"`
		} `json:"readiness"`
	}
	if s := Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/content", SampleContent, 2, &d); s != 200 {
		t.Fatalf("content: %d", s)
	}
	acks := []string{}
	for _, w := range d.Readiness.Warnings {
		acks = append(acks, w.ID)
	}
	body := map[string]any{"acks": acks}
	if len(acks) > 0 {
		body["note"] = "Test kampanyası."
	}
	if s := Call(t, base, "POST", "/api/campaigns/"+c.ID+"/approve", body, 3, nil); s != 200 {
		t.Fatalf("approve: %d", s)
	}
	return c.ID
}

// Expand creates the messages of a campaign whose send was accepted, as the
// worker does (R14a), and returns once they exist: a running worker may be
// expanding the same campaign at that moment.
func Expand(t testing.TB, pool *pgxpool.Pool, id string) {
	t.Helper()
	ctx := context.Background()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := campaign.Expand(ctx, pool); err != nil {
			t.Fatal(err)
		}
		var done bool
		if err := pool.QueryRow(ctx, `SELECT expanded_at IS NOT NULL FROM campaigns WHERE id = $1`, id).Scan(&done); err != nil {
			t.Fatal(err)
		}
		if done {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("campaign %s not expanded after 10 s", id)
		}
		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
}
