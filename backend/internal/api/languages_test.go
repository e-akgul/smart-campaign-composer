package api_test

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"scc/internal/testdb"
)

// D30, R54: content per user language.

const enSMS = "{{first_name}}, 30% off the items in your cart!"

func trTexts() map[string]any {
	return map[string]any{
		"sms_text": readySMS, "email_subject": "{{first_name}}, sepetinde %30 indirim var",
		"email_body": "Merhaba {{first_name}},\n\nSepetin seni bekliyor.",
	}
}

func enTexts(body string) map[string]any {
	return map[string]any{"sms_text": enSMS, "email_subject": "{{first_name}}, 30% off your cart", "email_body": body}
}

// english gives a new campaign the English language and the sample audience
// by hand: version 3.
func (s server) english() string {
	s.t.Helper()
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["tr","en"]}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		s.t.Fatalf("languages: %d %s", r.status, r.raw)
	}
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"2"`}); r.status != 200 {
		s.t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	return id
}

func (s server) putContent(id, ifMatch string, body map[string]any) response {
	s.t.Helper()
	raw, _ := json.Marshal(body)
	return s.do("PUT", "/api/campaigns/"+id+"/content", string(raw), map[string]string{"If-Match": ifMatch})
}

// The option is a list of languages; Turkish is always in it, an unknown
// language is refused.
func TestContentLanguagesOption(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	id := s.create(sampleBrief).body["id"].(string)
	r := s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["en"]}`, map[string]string{"If-Match": `"1"`})
	if r.status != 200 || !strings.Contains(r.raw, `"content_languages":["tr","en"]`) {
		t.Fatalf("patch: %d %s", r.status, r.raw)
	}
	expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["tr","de"]}`, map[string]string{"If-Match": `"2"`}), 422, "VALIDATION_FAILED")
	// A new campaign can ask for it at once.
	c := s.do("POST", "/api/campaigns", `{"brief":"`+sampleBrief+`","channels":["sms"],"content_languages":["tr","en"]}`, nil)
	if c.status != 201 || !strings.Contains(c.raw, `"content_languages":["tr","en"]`) {
		t.Fatalf("create: %d %s", c.status, c.raw)
	}
}

// The English set is checked like the Turkish one, an issue names it, and
// approval waits for it.
func TestTheEnglishSetIsCheckedAndRequired(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	id := s.english()
	if r := s.putContent(id, `"3"`, trTexts()); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	if !strings.Contains(g.raw, `"code":"CONTENT_SETS_INCOMPLETE"`) || !strings.Contains(g.raw, `"missing":["en"]`) {
		t.Fatalf("readiness: %s", g.raw)
	}
	bad := trTexts()
	bad["variants"] = map[string]any{"en": enTexts(strings.Repeat("x", 5001))}
	r := s.putContent(id, `"4"`, bad)
	expectCode(t, r, 422, "CONTENT_INVALID")
	if !strings.Contains(r.raw, `"path":"/en/email_body"`) {
		t.Fatalf("path: %s", r.raw)
	}
	good := trTexts()
	good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
	r = s.putContent(id, `"4"`, good)
	if r.status != 200 || strings.Contains(r.raw, "CONTENT_SETS_INCOMPLETE") || !strings.Contains(r.raw, `"en":{"sms_text":"{{first_name}}, 30% off`) {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	if r := s.approve(id, `"5"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	// A set the campaign does not use is refused.
	other := s.ready(sampleBrief, readySMS)
	only := trTexts()
	only["variants"] = map[string]any{"en": enTexts("Hi")}
	expectCode(t, s.putContent(other, `"3"`, only), 422, "VALIDATION_FAILED")
}

// R10f, R54: the preview of an English recipient is the English set with
// the English fallbacks and system lines.
func TestPreviewInTheRecipientsLanguage(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.english()
	good := trTexts()
	good["variants"] = map[string]any{"en": enTexts("Hi {{first_name}},\n\nYour cart is waiting.")}
	if r := s.putContent(id, `"3"`, good); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	var user int64
	if err := d.Admin.QueryRow(context.Background(), `SELECT u.id FROM users u WHERE u.language = 'en' AND u.city_code = 'istanbul'
		AND u.email_consent AND u.email IS NOT NULL
		AND EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'cart_add' AND e.occurred_at >= clock.app_now() - interval '30 days')
		AND NOT EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at >= clock.app_now() - interval '30 days')
		ORDER BY u.id LIMIT 1`).Scan(&user); err != nil {
		t.Fatal(err)
	}
	// Review V1 #8: the worst case of the English set too.
	wc := s.do("GET", "/api/campaigns/"+id+"/preview", "", nil)
	cases, _ := wc.body["worst_cases"].(map[string]any)
	en, _ := cases["en"].(map[string]any)
	if en == nil || en["variant"] != "en" || !strings.Contains(en["email_body"].(string), "unsubscribe") {
		t.Fatalf("worst cases: %s", wc.raw)
	}
	p := s.do("GET", "/api/campaigns/"+id+"/preview?user_id="+strconv.FormatInt(user, 10), "", nil)
	rec, _ := p.body["recipient"].(map[string]any)
	if p.status != 200 || rec == nil || rec["variant"] != "en" ||
		!strings.Contains(rec["email_body"].(string), "unsubscribe") || !strings.Contains(rec["email_subject"].(string), "30% off") {
		t.Fatalf("preview: %d %s", p.status, p.raw)
	}
}

// R7, R54: the model writes every set the campaign asks for, and the stream
// carries each set's fields.
func TestGenerateWritesTheEnglishSet(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	id := s.english()
	r, events := s.streamContent(id, `"3"`)
	if r.status != 200 {
		t.Fatalf("stream: %d %s", r.status, r.raw)
	}
	sawEN := false
	var result map[string]any
	for _, e := range events {
		if e.name == "field_delta" && e.data["field"] == "en__sms_text" {
			sawEN = true
		}
		if e.name == "result" {
			result = e.data
		}
	}
	if !sawEN {
		t.Fatal("no English field streamed")
	}
	cv := result["content"].(map[string]any)
	en := cv["variants"].(map[string]any)["en"].(map[string]any)
	sms := en["sms_text"].(string)
	if !strings.Contains(sms, "{{first_name}}") || strings.Contains(sms, "indirim") {
		t.Fatalf("English SMS %q", sms)
	}
}

// Review V1 #7, #13: the database takes only the canonical language lists
// and only complete text sets.
func TestTheDatabaseRefusesBadLanguagesAndSets(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.english()
	ctx := context.Background()
	for _, langs := range []string{"{en,tr}", "{tr,tr}", "{en}"} {
		if _, err := d.Admin.Exec(ctx, `UPDATE campaigns SET content_languages = $2::text[] WHERE id = $1`, id, langs); err == nil {
			t.Errorf("languages %s accepted", langs)
		}
	}
	if _, err := d.Admin.Exec(ctx, `INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, warnings, digest, variants)
		VALUES (gen_random_uuid(), $1, 99, 'a', 'b', 'c', 'human', '[]', repeat('0', 64), '{"en":{"sms_text":"x"}}')`, id); err == nil {
		t.Error("an incomplete set was accepted")
	}
}

// D30, R53: an A/B test asks for a second set per language; approval waits
// for it, the model writes it, and it differs from the first.
func TestABTestOption(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	id := s.create(sampleBrief).body["id"].(string)
	r := s.do("PATCH", "/api/campaigns/"+id, `{"ab_test":true}`, map[string]string{"If-Match": `"1"`})
	if r.status != 200 || r.body["ab_test"] != true {
		t.Fatalf("patch: %d %s", r.status, r.raw)
	}
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	if r := s.putContent(id, `"3"`, trTexts()); r.status != 200 || !strings.Contains(r.raw, `"missing":["tr_b"]`) {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	resp, events := s.streamContent(id, `"4"`)
	if resp.status != 200 {
		t.Fatalf("stream: %d %s", resp.status, resp.raw)
	}
	var result map[string]any
	sawB := false
	for _, e := range events {
		if e.name == "field_delta" && e.data["field"] == "tr_b__sms_text" {
			sawB = true
		}
		if e.name == "result" {
			result = e.data
		}
	}
	cv := result["content"].(map[string]any)
	b := cv["variants"].(map[string]any)["tr_b"].(map[string]any)
	a := cv["content"].(map[string]any)
	if !sawB || b["sms_text"] == a["sms_text"] || !strings.Contains(b["sms_text"].(string), "%30") {
		t.Fatalf("B %v, A %v", b, a)
	}
}

// Review V2 #2: the preview tells the arm the send gives: for recipients of
// an A/B campaign, the preview's set equals the set computed in SQL as the
// expansion computes it.
func TestPreviewTellsTheABArm(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.create(sampleBrief).body["id"].(string)
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"content_languages":["tr","en"],"ab_test":true}`, map[string]string{"If-Match": `"1"`}); r.status != 200 {
		t.Fatalf("patch: %d %s", r.status, r.raw)
	}
	if r := s.do("PUT", "/api/campaigns/"+id+"/segment", sampleRule, map[string]string{"If-Match": `"2"`}); r.status != 200 {
		t.Fatalf("segment: %d %s", r.status, r.raw)
	}
	body := trTexts()
	body["variants"] = map[string]any{"tr_b": trTexts(), "en": enTexts("Hi {{first_name}},"), "en_b": enTexts("Hello {{first_name}},")}
	if r := s.putContent(id, `"3"`, body); r.status != 200 {
		t.Fatalf("content: %d %s", r.status, r.raw)
	}
	rows, err := d.Admin.Query(context.Background(), `SELECT u.id,
		(CASE WHEN u.language = 'en' THEN 'en' ELSE 'tr' END)
		|| (CASE WHEN get_byte(decode(md5($1::uuid::text || ':' || u.id::text), 'hex'), 0) % 2 = 1 THEN '_b' ELSE '' END)
		FROM users u WHERE u.city_code = 'istanbul' AND u.email_consent AND u.email IS NOT NULL
		AND EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'cart_add' AND e.occurred_at >= clock.app_now() - interval '30 days')
		AND NOT EXISTS (SELECT 1 FROM user_events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.occurred_at >= clock.app_now() - interval '30 days')
		ORDER BY row_number() OVER (PARTITION BY u.language ORDER BY u.id), u.language LIMIT 16`, id)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int64]string{}
	for rows.Next() {
		var uid int64
		var v string
		if err := rows.Scan(&uid, &v); err != nil {
			t.Fatal(err)
		}
		want[uid] = v
	}
	rows.Close()
	arms := map[string]bool{}
	for uid, v := range want {
		p := s.do("GET", "/api/campaigns/"+id+"/preview?user_id="+strconv.FormatInt(uid, 10), "", nil)
		rec, _ := p.body["recipient"].(map[string]any)
		if rec == nil || rec["variant"] != v {
			t.Fatalf("user %d: preview %v, SQL %s", uid, rec, v)
		}
		arms[v] = true
	}
	if len(arms) < 3 {
		t.Fatalf("the sample covers only %v", arms)
	}
}

// Review V2 #7: turning the A/B test on is an edit (approval drops); a B set
// the campaign does not use is refused.
func TestABTestIsAnEdit(t *testing.T) {
	s := start(t, testdb.Seeded(t))
	id := s.approved()
	r := s.do("PATCH", "/api/campaigns/"+id, `{"ab_test":true}`, map[string]string{"If-Match": `"3"`})
	if r.status != 200 || r.body["status"] != "draft" || r.body["approval"] != nil {
		t.Fatalf("patch: %d %s", r.status, r.raw)
	}
	other := s.ready(sampleBrief, readySMS)
	b := trTexts()
	b["variants"] = map[string]any{"tr_b": trTexts()}
	expectCode(t, s.putContent(other, `"3"`, b), 422, "VALIDATION_FAILED")
}
