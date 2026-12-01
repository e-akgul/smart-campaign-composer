package worker_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// D30, R54: an English-speaking recipient gets the English set, everyone
// else the Turkish one; the choice is recorded on the message and the
// rendered text, system lines included, is in that language.
func TestEnglishRecipientsGetTheEnglishSet(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{})
	base := s.URL
	var c struct {
		ID string `json:"id"`
	}
	if st := testkit.Call(t, base, "POST", "/api/campaigns",
		map[string]any{"brief": testkit.SampleBrief, "channels": []string{"sms", "email"}, "content_languages": []string{"tr", "en"}}, 0, &c); st != 201 {
		t.Fatalf("create: %d", st)
	}
	if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", json.RawMessage(testkit.SampleRule), 1, nil); st != 200 {
		t.Fatalf("segment: %d", st)
	}
	texts := map[string]any{}
	for k, v := range testkit.SampleContent {
		texts[k] = v
	}
	texts["variants"] = map[string]any{"en": map[string]string{
		"sms_text":      "{{first_name}}, 30% off the items in your cart!",
		"email_subject": "{{first_name}}, 30% off your cart",
		"email_body":    "Hi {{first_name}},\n\nYour cart is waiting for you.",
	}}
	if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/content", texts, 2, nil); st != 200 {
		t.Fatalf("content: %d", st)
	}
	if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/approve", map[string]any{}, 3, nil); st != 200 {
		t.Fatalf("approve: %d", st)
	}
	if st := testkit.Call(t, base, "POST", "/api/campaigns/"+c.ID+"/send", map[string]any{}, 3, nil); st != 202 {
		t.Fatalf("send: %d", st)
	}
	if st := waitDone(t, d, c.ID, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	ctx := context.Background()
	var mismatched, english, englishBodies int
	if err := d.Admin.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE m.variant <> CASE WHEN u.language = 'en' THEN 'en' ELSE 'tr' END),
		count(*) FILTER (WHERE m.variant = 'en'),
		count(*) FILTER (WHERE m.variant = 'en' AND m.channel = 'email' AND m.rendered->>'body' LIKE '%unsubscribe%' AND m.rendered->>'body' NOT LIKE '%aboneliğinizden%')
		FROM messages m JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1`, c.ID).Scan(&mismatched, &english, &englishBodies); err != nil {
		t.Fatal(err)
	}
	if mismatched != 0 || english == 0 || englishBodies == 0 {
		t.Fatalf("mismatched %d, english %d, english e-mails %d", mismatched, english, englishBodies)
	}
	// Review V1 #3: the English messages carry the English texts, not only
	// the English system lines.
	var badEN int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM messages m WHERE m.campaign_id = $1 AND m.variant = 'en' AND NOT (
		(m.channel = 'sms' AND m.rendered->>'text' LIKE '%30% off the items in your cart!%')
		OR (m.channel = 'email' AND m.rendered->>'subject' LIKE '%30% off your cart%' AND m.rendered->>'body' LIKE 'Hi %Your cart is waiting for you.%'))`,
		c.ID).Scan(&badEN); err != nil {
		t.Fatal(err)
	}
	if badEN != 0 {
		t.Fatalf("%d English messages without the English text", badEN)
	}
	var turkishSMS string
	if err := d.Admin.QueryRow(ctx, `SELECT m.rendered->>'text' FROM messages m WHERE m.campaign_id = $1 AND m.channel = 'sms' AND m.variant = 'tr' LIMIT 1`, c.ID).Scan(&turkishSMS); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(turkishSMS, "%30") {
		t.Fatalf("Turkish SMS %q", turkishSMS)
	}
	for _, cc := range check(t, d, c.ID) {
		if cc.Sent != cc.Total || cc.Total == 0 {
			t.Fatalf("send-check %+v", cc)
		}
	}
}
