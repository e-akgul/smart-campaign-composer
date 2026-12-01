package content_test

import (
	"strings"
	"testing"

	"scc/internal/content"
)

// D30, R54: text sets per language (and, later, per A/B variant).

var trSet = content.Content{SMSText: "{{first_name}}, sepetinde %30 indirim var!", EmailSubject: "Sepetinde %30 indirim", EmailBody: "Merhaba {{first_name}},\n\nSepetin seni bekliyor."}
var enSet = content.Content{SMSText: "{{first_name}}, 30% off your cart!", EmailSubject: "30% off your cart", EmailBody: "Hi {{first_name}},\n\nYour cart is waiting."}

// The language of a set key: the part before "_b".
func TestSetKeys(t *testing.T) {
	for key, lang := range map[string]string{"tr": "tr", "tr_b": "tr", "en": "en", "en_b": "en"} {
		if got := content.LangOf(key); got != lang {
			t.Errorf("LangOf(%q) = %q, want %q", key, got, lang)
		}
	}
	if got := content.SetKeys([]string{"tr", "en"}, false); strings.Join(got, ",") != "tr,en" {
		t.Errorf("keys %v", got)
	}
	if got := content.SetKeys([]string{"en", "tr"}, true); strings.Join(got, ",") != "tr,tr_b,en,en_b" {
		t.Errorf("keys %v", got)
	}
}

// R54, R10d: an English recipient without a first name gets the English
// fallback, and the worst case measures it.
func TestEnglishFallbacks(t *testing.T) {
	if got := content.RenderLang("Hi {{first_name}}!", map[string]string{}, "en"); got != "Hi Valued customer!" {
		t.Fatalf("render %q", got)
	}
	if got := content.RenderLang("Merhaba {{first_name}}!", map[string]string{}, "tr"); got != "Merhaba Değerli Müşterimiz!" {
		t.Fatalf("render %q", got)
	}
	// "Valued customer" is 15 code points, "Değerli Müşterimiz" 18.
	if n := content.WorstCaseLang("{{first_name}}", content.Bounds{"first_name": 3}, "en"); n != 15 {
		t.Fatalf("worst case %d", n)
	}
}

// R54, R9e: the system lines of an English e-mail are English.
func TestEnglishSystemLines(t *testing.T) {
	cta := "https://example.com/kampanya"
	r, err := content.MessageLang("email", enSet, map[string]string{"first_name": "Ada"}, "", &cta, "https://u.example/abonelik-iptal/x", "en")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.Body, "Campaign page: "+cta) || !strings.Contains(r.Body, "unsubscribe") || strings.Contains(r.Body, "aboneliğinizden") {
		t.Fatalf("body %q", r.Body)
	}
	r, _ = content.Message("email", trSet, map[string]string{"first_name": "Ada"}, "", &cta, "https://u.example/x")
	if !strings.Contains(r.Body, "Kampanya sayfası: ") {
		t.Fatalf("Turkish body %q", r.Body)
	}
}

// R30, D30: each set of an answer is checked on its own; an issue names its
// set; a missing or extra set is refused.
func TestValidateSet(t *testing.T) {
	env := content.Env{SMS: content.Bounds{"first_name": 10}, Email: content.Bounds{"first_name": 10}}
	raw := `{"sms_text":"Merhaba {{first_name}}","email_subject":"Konu","email_body":"Gövde",` +
		`"en__sms_text":"Hi {{first_name}}","en__email_subject":"Subject","en__email_body":"` + strings.Repeat("x", 5001) + `"}`
	set, issues := content.ValidateSet([]byte(raw), []string{"tr", "en"}, env)
	if len(issues) != 1 || issues[0].Path != "/en/email_body" || issues[0].Code != content.CodeBodyTooLong {
		t.Fatalf("issues %+v", issues)
	}
	if set["en"].SMSText != "Hi {{first_name}}" || set["tr"].EmailSubject != "Konu" {
		t.Fatalf("set %+v", set)
	}
	// The Turkish set keeps its bare paths (the editor and the old answers).
	_, issues = content.ValidateSet([]byte(`{"sms_text":"","email_subject":"Konu","email_body":"Gövde","en__sms_text":"Hi","en__email_subject":"S","en__email_body":"B"}`), []string{"tr", "en"}, env)
	if len(issues) != 1 || issues[0].Path != "/sms_text" {
		t.Fatalf("issues %+v", issues)
	}
	// A set the campaign did not ask for, or one missing, is a schema error.
	if _, issues := content.ValidateSet([]byte(`{"sms_text":"a","email_subject":"b","email_body":"c"}`), []string{"tr", "en"}, env); len(issues) == 0 {
		t.Fatal("a missing set passed")
	}
	if _, issues := content.ValidateSet([]byte(raw), []string{"tr"}, env); len(issues) == 0 {
		t.Fatal("an extra set passed")
	}
}

// D30, R13b: one set digests as before, so approvals made before sets keep
// their digest; a second set changes it.
func TestDigestSet(t *testing.T) {
	if content.DigestSet(content.Set{"tr": trSet}) != content.Digest(trSet) {
		t.Fatal("a single set digests differently")
	}
	a := content.DigestSet(content.Set{"tr": trSet, "en": enSet})
	if a == content.Digest(trSet) || a != content.DigestSet(content.Set{"en": enSet, "tr": trSet}) {
		t.Fatal("the digest of two sets is not stable or not distinct")
	}
}

// R12, D30: the English set is compared with the brief too: "30%" is the
// brief's %30; an invented 50% is flagged with the set in its id.
func TestWarningsPerSet(t *testing.T) {
	brief := "Sepetinde ürün bırakanlara %30 indirim hatırlatması gönder."
	ok := content.WarningsSet(brief, nil, []string{"sms", "email"}, content.Set{"tr": trSet, "en": enSet})
	if len(ok) != 0 {
		t.Fatalf("false alarm: %+v", ok)
	}
	bad := enSet
	bad.SMSText = "{{first_name}}, 50% off your cart!"
	ws := content.WarningsSet(brief, nil, []string{"sms", "email"}, content.Set{"tr": trSet, "en": bad})
	var ids []string
	for _, w := range ws {
		ids = append(ids, w.ID)
	}
	joined := strings.Join(ids, " ")
	if !strings.Contains(joined, "PERCENT_NOT_IN_BRIEF:en/sms_text:") || !strings.Contains(joined, "OFFER_MISSING:en/sms:") {
		t.Fatalf("warnings %v", ids)
	}
	// The Turkish ids stay as they were.
	for _, w := range ws {
		if strings.Contains(w.ID, ":sms_text:") {
			t.Fatalf("Turkish set warned: %v", ids)
		}
	}
}

// Review V1 #4: an unsubscribe line the model writes into the English body
// is caught like a Turkish one (the system adds its own).
func TestEnglishUnsubscribeTextIsFlagged(t *testing.T) {
	bad := enSet
	bad.EmailBody = "Hi {{first_name}},\n\nYour cart is waiting. You can unsubscribe from these e-mails at any time."
	ws := content.WarningsSet("Sepet hatırlatması gönder.", nil, []string{"email"}, content.Set{"tr": trSet, "en": bad})
	for _, w := range ws {
		if w.Code == content.WarnUnsubscribe && strings.Contains(w.ID, ":en/email_body:") {
			return
		}
	}
	t.Fatalf("no English unsubscribe warning: %+v", ws)
}
