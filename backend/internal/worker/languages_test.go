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

// D30, R53: with an A/B test in both languages each recipient gets the set
// of their language and bucket, the same one on both channels; both arms
// get messages, and the live status counts each arm as the database does.
func TestABSplitsEachLanguage(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{})
	base := s.URL
	var c struct {
		ID string `json:"id"`
	}
	if st := testkit.Call(t, base, "POST", "/api/campaigns",
		map[string]any{"brief": testkit.SampleBrief, "channels": []string{"sms", "email"}, "content_languages": []string{"tr", "en"}, "ab_test": true}, 0, &c); st != 201 {
		t.Fatalf("create: %d", st)
	}
	if st := testkit.Call(t, base, "PUT", "/api/campaigns/"+c.ID+"/segment", json.RawMessage(testkit.SampleRule), 1, nil); st != 200 {
		t.Fatalf("segment: %d", st)
	}
	set := func(sms, subject, body string) map[string]string {
		return map[string]string{"sms_text": sms, "email_subject": subject, "email_body": body}
	}
	texts := map[string]any{}
	for k, v := range testkit.SampleContent {
		texts[k] = v
	}
	texts["variants"] = map[string]any{
		"tr_b": set("{{first_name}}, %30 indirim sepetinde: B", "B: sepetinde %30 indirim", "Merhaba {{first_name}},\n\nB metni: %30 indirim."),
		"en":   set("{{first_name}}, 30% off your cart: A", "A: 30% off your cart", "Hi {{first_name}},\n\nA text: 30% off."),
		"en_b": set("{{first_name}}, 30% off your cart: B", "B: 30% off your cart", "Hi {{first_name}},\n\nB text: 30% off."),
	}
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
	// The expected set, computed here independently of the code.
	var wrong, split int
	if err := d.Admin.QueryRow(ctx, `SELECT
		count(*) FILTER (WHERE m.variant <> (CASE WHEN u.language = 'en' THEN 'en' ELSE 'tr' END)
		    || (CASE WHEN get_byte(decode(md5(m.campaign_id::text || ':' || m.user_id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END)),
		(SELECT count(*) FROM (SELECT user_id FROM messages WHERE campaign_id = $1 GROUP BY user_id HAVING count(DISTINCT variant) > 1) x)
		FROM messages m JOIN users u ON u.id = m.user_id WHERE m.campaign_id = $1`, c.ID).Scan(&wrong, &split); err != nil {
		t.Fatal(err)
	}
	if wrong != 0 || split != 0 {
		t.Fatalf("%d messages with the wrong set, %d people with two sets", wrong, split)
	}
	counts := map[string]int{}
	rows, err := d.Admin.Query(ctx, `SELECT variant, count(*) FILTER (WHERE status = 'sent') FROM messages WHERE campaign_id = $1 GROUP BY 1`, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var v string
		var n int
		if err := rows.Scan(&v, &n); err != nil {
			t.Fatal(err)
		}
		counts[v] = n
	}
	rows.Close()
	if counts["tr"] == 0 || counts["tr_b"] == 0 || counts["en"] == 0 || counts["en_b"] == 0 {
		t.Fatalf("arms %v", counts)
	}
	var stats struct {
		Totals struct {
			Total int `json:"total"`
		} `json:"totals"`
		Variants map[string]struct {
			Total int `json:"total"`
			Sent  int `json:"sent"`
		} `json:"variants"`
	}
	if st := testkit.Call(t, base, "GET", "/api/campaigns/"+c.ID+"/stats", nil, 0, &stats); st != 200 {
		t.Fatalf("stats: %d", st)
	}
	sum := 0
	for v, n := range counts {
		if stats.Variants[v].Sent != n {
			t.Fatalf("stats %v, database %v", stats.Variants, counts)
		}
	}
	for _, v := range stats.Variants {
		sum += v.Total
	}
	// R20c: the sets add up to the totals, and there is no other set.
	if len(stats.Variants) != len(counts) || sum != stats.Totals.Total {
		t.Fatalf("variants %v, totals %d", stats.Variants, stats.Totals.Total)
	}
	// The B texts went to the B arm.
	var bad int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms' AND
		((variant IN ('tr_b', 'en_b') AND rendered->>'text' NOT LIKE '%: B%') OR (variant IN ('tr', 'en') AND rendered->>'text' LIKE '%: B%'))`, c.ID).Scan(&bad); err != nil {
		t.Fatal(err)
	}
	if bad != 0 {
		t.Fatalf("%d SMS with the other arm's text", bad)
	}
}
