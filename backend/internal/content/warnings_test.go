package content_test

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"scc/internal/content"
)

var both = []string{"sms", "email"}

// everywhere puts one phrase into all three texts.
func everywhere(phrase string) content.Content {
	return content.Content{
		SMSText:      "{{first_name}}, sepetin seni bekliyor: " + phrase + " indirim.",
		EmailSubject: "Sepetinde " + phrase + " indirim",
		EmailBody:    "Merhaba {{first_name}},\n\nSepetindeki ürünlerde " + phrase + " indirim seni bekliyor.",
	}
}

func warningsOf(brief string, c content.Content) []content.Warning {
	return content.Warnings(brief, nil, both, c)
}

func find(ws []content.Warning, code string) []content.Warning {
	var out []content.Warning
	for _, w := range ws {
		if w.Code == code {
			out = append(out, w)
		}
	}
	return out
}

func describe(ws []content.Warning) string {
	parts := make([]string, len(ws))
	for i, w := range ws {
		parts[i] = fmt.Sprintf("%s%v", w.Code, w.Params)
	}
	return strings.Join(parts, "; ")
}

// The four spellings of a percentage the user asked for, plus Turkish
// suffixes, case and a space before the sign: all are the same value.
var thirty = []string{"%30", "% 30", "30%", "yüzde 30", "%30'a varan", "yüzde 30'luk", "YÜZDE 30", "30 %", "%30’luk"}

// R12a (user request): a brief with %30, in each of the four spellings, and
// content with 30 in each spelling: no percentage warning and no missing
// offer.
func TestPercentSpellingsAreTheSameValue(t *testing.T) {
	for _, b := range []string{"%30", "% 30", "30%", "yüzde 30"} {
		brief := "Sepette ürün bırakanlara " + b + " indirim hatırlatması gönder."
		for _, c := range thirty {
			t.Run("brief "+b+" / content "+c, func(t *testing.T) {
				ws := warningsOf(brief, everywhere(c))
				if len(find(ws, content.WarnPercent))+len(find(ws, content.WarnOfferMissed)) > 0 {
					t.Fatalf("false alarm: %s", describe(ws))
				}
			})
		}
	}
}

// R12a (user request): 50 in any spelling, against a brief of %30, warns,
// and the brief's offer is then missing in both channels (R12d).
func TestPercentNotInTheBriefWarns(t *testing.T) {
	brief := "Sepette ürün bırakanlara %30 indirim hatırlatması gönder."
	for _, c := range []string{"%50", "% 50", "50%", "yüzde 50", "Yüzde 50'ye varan"} {
		t.Run(c, func(t *testing.T) {
			ws := warningsOf(brief, everywhere(c))
			pct := find(ws, content.WarnPercent)
			if len(pct) == 0 || pct[0].Params["value"] != "%50" {
				t.Fatalf("no PERCENT_NOT_IN_BRIEF %%50: %s", describe(ws))
			}
			if missing := find(ws, content.WarnOfferMissed); len(missing) != 2 {
				t.Fatalf("offer %%30 should be missing in sms and email: %s", describe(ws))
			}
		})
	}
}

func TestPercentDetails(t *testing.T) {
	brief := "Sepette ürün bırakanlara %30 indirim."
	t.Run("a range names a value the brief lacks", func(t *testing.T) {
		if ws := warningsOf(brief, everywhere("%30-50")); len(find(ws, content.WarnPercent)) == 0 {
			t.Fatalf("%%30-50 not flagged: %s", describe(ws))
		}
	})
	t.Run("decimal comma and dot are the same", func(t *testing.T) {
		if ws := warningsOf("Sepete %7,5 indirim.", everywhere("7.5%")); len(ws) > 0 {
			t.Fatalf("false alarm: %s", describe(ws))
		}
	})
	t.Run("3 and 300 are not 30", func(t *testing.T) {
		for _, c := range []string{"%3", "%300"} {
			if ws := warningsOf(brief, everywhere(c)); len(find(ws, content.WarnPercent)) == 0 {
				t.Fatalf("%s not flagged: %s", c, describe(ws))
			}
		}
	})
}

// R12d: the brief's offer has to appear in every enabled channel.
func TestOfferMissingPerChannel(t *testing.T) {
	brief := "Sepette ürün bırakanlara %30 indirim."
	c := content.Content{
		SMSText:      "{{first_name}}, sepetin seni bekliyor!",
		EmailSubject: "Sepetinde %30 indirim",
		EmailBody:    "Merhaba,\n\nSepetinde yüzde 30 indirim var.",
	}
	ws := content.Warnings(brief, nil, both, c)
	missing := find(ws, content.WarnOfferMissed)
	if len(missing) != 1 || missing[0].Params["channel"] != "sms" {
		t.Fatalf("want the offer missing in sms only: %s", describe(ws))
	}
	if ws := content.Warnings(brief, nil, []string{"email"}, c); len(find(ws, content.WarnOfferMissed)) != 0 {
		t.Fatalf("a disabled channel was checked: %s", describe(ws))
	}
}

// R12a, R12b, Y16: amounts, coupons, links, dates and deadlines the brief
// does not give warn; the same fact in the brief does not; the campaign link
// is given by the marketer (D15).
func TestFactsNotInTheBrief(t *testing.T) {
	cta := "https://shop.example.com/sepet"
	for _, c := range []struct {
		name, brief, phrase, code, value string
	}{
		{"amount", "Sepete 100 TL indirim.", "150 TL", content.WarnAmount, "150 TL"},
		{"amount same, other spelling", "Sepete 100 TL indirim.", "₺100", "", ""},
		{"amount in lira", "Sepete 100 TL indirim.", "100 lira", "", ""},
		{"amount with thousands", "Sepete 1000 TL indirim.", "1.000 TL", "", ""},
		{"coupon", "Sepete indirim.", "Kupon: YAZ30", content.WarnCoupon, "YAZ30"},
		{"coupon after kodu", "Sepete indirim.", "kodu INDIRIM", content.WarnCoupon, "INDIRIM"},
		{"coupon given", "Sepete indirim, kupon YAZ30.", "Kupon: YAZ30", "", ""},
		{"model name is no coupon", "Sepete indirim.", "iPhone15", "", ""},
		{"url", "Sepete indirim.", "https://kampanya.example.com/sepet", content.WarnURL, "kampanya.example.com/sepet"},
		{"www", "Sepete indirim.", "www.example.com", content.WarnURL, "example.com"},
		{"bare domain with suffix", "Sepete indirim.", "ornek.com.tr'de", content.WarnURL, "ornek.com.tr"},
		{"campaign link is given", "Sepete indirim.", cta, "", ""},
		{"date with month name", "Sepete indirim.", "31 Aralık'a kadar", content.WarnDate, "31.12"},
		{"dotted date", "Sepete indirim.", "31.12", content.WarnDate, "31.12"},
		{"slashed date with year", "Sepete indirim.", "31/12/2026", content.WarnDate, "31.12"},
		{"date given in another form", "31 Aralık'a kadar sepete indirim.", "31.12", "", ""},
		{"deadline in days", "Sepete indirim.", "son 3 gün", content.WarnDeadline, "son 3 gün"},
		{"deadline in words", "Sepete indirim.", "Son üç gün!", content.WarnDeadline, "son 3 gün"},
		{"end of the week", "Sepete indirim.", "bu hafta sonuna kadar", content.WarnDeadline, "hafta sonuna kadar"},
		{"only today", "Sepete indirim.", "sadece bugün", content.WarnDeadline, "sadece bugün"},
		{"until tomorrow", "Sepete indirim.", "yarına kadar", content.WarnDeadline, "yarına kadar"},
		{"deadline given", "Sepete son 3 gün indirim.", "son 3 gün", "", ""},
		{"percent decimal is no date", "Sepete %12.5 indirim.", "%12.5", "", ""},
		{"price is no date", "Sepete 99.90 TL indirim.", "99.90 TL", "", ""},
		{"24/7 is no date", "Sepete indirim.", "24/7 destek", "", ""},
		{"clock time is no date", "Sepete indirim.", "saat 10.30'da", "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			ws := content.Warnings(c.brief, &cta, both, everywhere(c.phrase))
			if c.code == "" {
				for _, w := range ws {
					if w.Code != content.WarnOfferMissed {
						t.Fatalf("false alarm: %s", describe(ws))
					}
				}
				return
			}
			got := find(ws, c.code)
			if len(got) == 0 || got[0].Params["value"] != c.value {
				t.Fatalf("want %s %q: %s", c.code, c.value, describe(ws))
			}
		})
	}
}

// R9e: an unsubscribe line written by the model warns; the system writes the
// real one.
func TestUnsubscribeTextWarns(t *testing.T) {
	c := everywhere("%30")
	c.EmailBody += "\n\nAboneliğinizi iptal etmek için tıklayın."
	if ws := warningsOf("Sepete %30 indirim.", c); len(find(ws, content.WarnUnsubscribe)) != 1 {
		t.Fatalf("no UNSUBSCRIBE_TEXT: %s", describe(ws))
	}
}

// Golden: the sample brief and a faithful content give no warning at all;
// "Son 30 günde" is the audience window, not a deadline of the content.
func TestSampleBriefHasNoFalseAlarm(t *testing.T) {
	brief := "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
	c := content.Content{
		SMSText:      "{{first_name}}, sepetindeki ürünler seni bekliyor! %30 indirimle alışverişini şimdi tamamla.",
		EmailSubject: "{{first_name}}, sepetinde %30 indirim var",
		EmailBody:    "Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Yüzde 30 indirimle alışverişini tamamlamak için sepetine göz atman yeterli.\n\nKeyifli alışverişler!",
	}
	if ws := warningsOf(brief, c); len(ws) != 0 {
		t.Fatalf("false alarms on the sample brief: %s", describe(ws))
	}
	c.EmailBody += "\n\nSon 30 günde sepetine eklediklerin burada."
	if ws := warningsOf(brief, c); len(ws) != 0 {
		t.Fatalf("the audience window echoed is no deadline: %s", describe(ws))
	}
}

// Warnings carry stable ids (approval acknowledges them by id, R13g) and the
// same fact is reported once per field.
func TestWarningIDsAreStable(t *testing.T) {
	c := everywhere("%50 ve yine %50")
	a := warningsOf("Sepete %30 indirim.", c)
	b := warningsOf("Sepete %30 indirim.", c)
	if describe(a) != describe(b) || len(a) == 0 {
		t.Fatalf("not deterministic: %s / %s", describe(a), describe(b))
	}
	seen := map[string]bool{}
	for _, w := range a {
		if seen[w.ID] || w.ID == "" {
			t.Fatalf("duplicate or empty id %q: %s", w.ID, describe(a))
		}
		seen[w.ID] = true
	}
}

// R13g, D22: a warning's id stays short and stable whatever its value, so a
// long tracking link can be accepted at approval like any other warning;
// two long links still get two ids, and the full link is still shown.
func TestWarningIDsStayShort(t *testing.T) {
	link := "https://kampanya.example.com/sepet?utm_source=email&utm_campaign=" + strings.Repeat("a", 300)
	other := link + "b"
	c := content.Content{
		SMSText:      "{{first_name}}, sepetinde %30 indirim!",
		EmailSubject: "Sepetinde %30 indirim",
		EmailBody:    "Merhaba {{first_name}},\n\nBurada: " + link + "\nYa da burada: " + other,
	}
	brief := "Sepetine ürün ekleyip almayanlara %30 indirim hatırlatması gönder."
	ws := find(warningsOf(brief, c), content.WarnURL)
	if len(ws) != 2 || ws[0].ID == ws[1].ID {
		t.Fatalf("link warnings %s", describe(ws))
	}
	again := find(warningsOf(brief, c), content.WarnURL)
	for i, w := range ws {
		if n := utf8.RuneCountInString(w.ID); n > 120 {
			t.Errorf("id of %d code points: %s", n, w.ID)
		}
		if !strings.HasPrefix(w.ID, content.WarnURL+":email_body:url:kampanya.example.com/sepet") {
			t.Errorf("id %s does not start with what it is about", w.ID)
		}
		if again[i].ID != w.ID {
			t.Errorf("id changed between two readings: %s, %s", w.ID, again[i].ID)
		}
		if v, _ := w.Params["value"].(string); !strings.HasPrefix(v, "kampanya.example.com/sepet") || utf8.RuneCountInString(v) < 300 {
			t.Errorf("the warning shows %q, not the whole link", v)
		}
	}
}
