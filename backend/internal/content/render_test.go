package content_test

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"scc/internal/content"
)

// R10c, R10d, R10g: one pass; an empty value gets its fallback; a value that
// looks like a template is not read again and never reaches a message as
// "{{": it gets the fallback too.
func TestRenderIsSinglePass(t *testing.T) {
	tpl := "Merhaba {{first_name}} {{last_name}}, {{city}}"
	for _, c := range []struct {
		name   string
		values map[string]string
		want   string
	}{
		{"plain", map[string]string{"first_name": "Ayşe", "last_name": "Demir", "city": "İzmir"}, "Merhaba Ayşe Demir, İzmir"},
		{"empty first name", map[string]string{"first_name": "", "last_name": "Yılmaz", "city": "İstanbul"}, "Merhaba Değerli Müşterimiz Yılmaz, İstanbul"},
		{"missing value", map[string]string{"last_name": "Kaya"}, "Merhaba Değerli Müşterimiz Kaya, şehriniz"},
		{"value looks like a template", map[string]string{"first_name": "{{last_name}}", "last_name": "Şablon", "city": "Bursa"}, "Merhaba Değerli Müşterimiz Şablon, Bursa"},
		{"markup stays text", map[string]string{"first_name": "<img src=x onerror=alert(1)>", "last_name": "Test", "city": "Bursa"}, "Merhaba <img src=x onerror=alert(1)> Test, Bursa"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := content.Render(tpl, c.values)
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
			for _, bad := range []string{"{{", "}}", "<no value>", "null"} {
				if strings.Contains(got, bad) {
					t.Fatalf("%q contains %q", got, bad)
				}
			}
		})
	}
}

// Y25: the footer goes on its own line and counts toward 160.
func TestSMSFooter(t *testing.T) {
	if got := content.SMS("Kampanya", "RET yaz 4609"); got != "Kampanya\nRET yaz 4609" {
		t.Fatalf("got %q", got)
	}
	if got := content.SMS("Kampanya", ""); got != "Kampanya" {
		t.Fatalf("got %q", got)
	}
}

// R9e, D15: the system writes the unsubscribe line, exactly once and last;
// the campaign link comes before it; neither counts toward the body limit.
func TestEmailBodySuffix(t *testing.T) {
	url := "http://127.0.0.1:8088/abonelik-iptal/abc"
	cta := "https://shop.example.com/sepet"
	body := content.EmailBody("Merhaba,\n\nSepetin seni bekliyor.", &cta, url)
	line := content.UnsubscribeLine(url)
	if !strings.HasSuffix(body, line) || strings.Count(body, url) != 1 || strings.Count(body, line) != 1 {
		t.Fatalf("unsubscribe line not once and last:\n%s", body)
	}
	if i, j := strings.Index(body, cta), strings.Index(body, line); i < 0 || i > j {
		t.Fatalf("campaign link missing or after the unsubscribe line:\n%s", body)
	}
	if strings.Contains(content.EmailBody("Merhaba", nil, url), "https://shop") {
		t.Fatal("a campaign link appeared without one")
	}
	full := strings.Repeat("b", content.BodyLimit)
	if _, issues := content.Check(texts("SMS", "Konu", full), noBounds); len(issues) > 0 {
		t.Fatalf("the system lines were counted: %+v", issues)
	}
}

// R10g: a value never joins a brace next to it into "{{" or "}}": a value
// with a brace gets the fallback, like one that looks like a template.
func TestRenderKeepsBracesApart(t *testing.T) {
	for _, c := range []struct {
		name, tpl string
		values    map[string]string
		want      string
	}{
		{"brace before the variable", "{{{first_name}}", map[string]string{"first_name": "{Ali"}, "{Değerli Müşterimiz"},
		{"brace after the variable", "{{first_name}}}", map[string]string{"first_name": "Ali}"}, "Değerli Müşterimiz}"},
		{"two values meet", "{{first_name}}{{city}}", map[string]string{"first_name": "a{", "city": "{b"}, "Değerli Müşterimizşehriniz"},
		{"a plain value stays", "{{{first_name}}}", map[string]string{"first_name": "Ali"}, "{Ali}"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, issues := content.Check(texts(c.tpl, "Konu", "Gövde"), noBounds); len(issues) > 0 {
				t.Fatalf("the template is refused: %+v", issues)
			}
			got := content.Render(c.tpl, c.values)
			if got != c.want || strings.Contains(got, "{{") || strings.Contains(got, "}}") {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func randomKey(t *testing.T) string {
	t.Helper()
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// D15, D3: the unsubscribe link of a message is the HMAC-SHA256 of its id
// under the key, base64url without padding. A re-created message gets the
// same bytes; another message or another key gets another token; a trailing
// slash in the base URL does not double.
func TestUnsubscribeURL(t *testing.T) {
	key, other := randomKey(t), randomKey(t)
	id, id2 := "0b6f8a0e-2c55-5f3c-9d3e-6a1f5b8c4d21", "6c1e2f43-8a90-5b7d-a1c2-3d4e5f607182"
	base := "http://127.0.0.1:8088"
	got := content.UnsubscribeURL(base, key, id)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(id))
	if want := base + "/abonelik-iptal/" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if again := content.UnsubscribeURL(base+"/", key, id); again != got {
		t.Fatalf("not the same bytes again: %q", again)
	}
	if content.UnsubscribeURL(base, other, id) == got || content.UnsubscribeURL(base, key, id2) == got {
		t.Fatal("the token does not depend on the key and the message")
	}
}
