package mockllm

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"scc/internal/textx"
)

// The content brain (R29b): Turkish templates picked by the brief's tone
// ("samimi" → sen, "resmi" or nothing → siz), its cart wording and its
// discount, fitted to the SMS budget of the request's envelope. It states no
// fact the brief does not give, so the sample brief raises no R12 warning; it
// writes the discount as "%30" in the SMS and as "yüzde 30" in the body, the
// equivalence the warning check has to know.

// contentText mirrors content.Content with the schema's field order.
type contentText struct {
	SMSText      string `json:"sms_text"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

// InventedLink is the made-up link of the invented_link scenario (RFC 2606
// domain).
const InventedLink = "https://kampanya.example.com/sepet"

var discountRe = regexp.MustCompile(`%\s?(\d+)|(\d+)\s?%|\byuzde\s?(\d+)`)

func discountOf(folded string) string {
	m := discountRe.FindStringSubmatch(folded)
	if m == nil {
		return ""
	}
	for _, g := range m[1:] {
		if g != "" {
			return g
		}
	}
	return ""
}

type variant struct{ sms, subject, body []string }

// templates by tone and wording; "{D}" is the discount. Each list holds the
// SMS and subject variants from the richest to the shortest.
var (
	informalCart = variant{
		sms: []string{
			"{{first_name}}, sepetindeki ürünler seni bekliyor! %{D} indirimle alışverişini şimdi tamamla.",
			"Sepetindeki ürünler seni bekliyor! %{D} indirimle alışverişini şimdi tamamla.",
			"Sepetin seni bekliyor: %{D} indirim.",
		},
		subject: []string{"{{first_name}}, sepetinde %{D} indirim var", "Sepetinde %{D} indirim var"},
		body:    []string{"Merhaba {{first_name}},\n\nSepetine eklediğin ürünler hâlâ seni bekliyor. Yüzde {D} indirimle alışverişini tamamlamak için sepetine göz atman yeterli.\n\nKeyifli alışverişler!"},
	}
	informalPlain = variant{
		sms:     []string{"{{first_name}}, sana özel %{D} indirim seni bekliyor!", "Sana özel %{D} indirim seni bekliyor!"},
		subject: []string{"{{first_name}}, sana özel %{D} indirim", "Sana özel %{D} indirim"},
		body:    []string{"Merhaba {{first_name}},\n\nSana özel yüzde {D} indirim seni bekliyor. Alışverişinde bu fırsattan yararlanabilirsin.\n\nKeyifli alışverişler!"},
	}
	formalCart = variant{
		sms: []string{
			"{{first_name}}, sepetinizdeki ürünler sizi bekliyor. %{D} indirimle alışverişinizi tamamlayabilirsiniz.",
			"Sepetinizdeki ürünler sizi bekliyor. %{D} indirimle alışverişinizi tamamlayabilirsiniz.",
			"Sepetiniz sizi bekliyor: %{D} indirim.",
		},
		subject: []string{"{{first_name}}, sepetinizde %{D} indirim var", "Sepetinizde %{D} indirim var"},
		body:    []string{"Sayın {{first_name}} {{last_name}},\n\nSepetinize eklediğiniz ürünler sizi bekliyor. Yüzde {D} indirimle alışverişinizi tamamlamak için sepetinizi ziyaret etmeniz yeterlidir.\n\nSaygılarımızla"},
	}
	formalPlain = variant{
		sms:     []string{"{{first_name}}, size özel %{D} indirim sizi bekliyor.", "Size özel %{D} indirim sizi bekliyor."},
		subject: []string{"{{first_name}}, size özel %{D} indirim", "Size özel %{D} indirim"},
		body:    []string{"Sayın {{first_name}} {{last_name}},\n\nSize özel yüzde {D} indirim sizi bekliyor. Bu fırsattan alışverişinizde yararlanabilirsiniz.\n\nSaygılarımızla"},
	}
)

// noDiscount rewrites a template for a brief without a discount.
var noDiscount = strings.NewReplacer(
	" %{D} indirimle alışverişini şimdi tamamla.", " Alışverişini şimdi tamamla.",
	" %{D} indirimle alışverişinizi tamamlayabilirsiniz.", " Alışverişinizi tamamlayabilirsiniz.",
	": %{D} indirim.", ".",
	" %{D} indirim var", " seni bekliyor",
	"sana özel %{D} indirim seni bekliyor", "sana özel fırsatlar seni bekliyor",
	"Sana özel %{D} indirim seni bekliyor", "Sana özel fırsatlar seni bekliyor",
	"size özel %{D} indirim sizi bekliyor", "size özel fırsatlar sizi bekliyor",
	"Size özel %{D} indirim sizi bekliyor", "Size özel fırsatlar sizi bekliyor",
	"sana özel %{D} indirim", "sana özel fırsatlar",
	"Sana özel %{D} indirim", "Sana özel fırsatlar",
	"size özel %{D} indirim", "size özel fırsatlar",
	"Size özel %{D} indirim", "Size özel fırsatlar",
	" Yüzde {D} indirimle alışverişini", " Alışverişini",
	" Yüzde {D} indirimle alışverişinizi", " Alışverişinizi",
	"yüzde {D} indirim", "fırsatlar",
)

const firstNameFallback = 18 // runes of "Değerli Müşterimiz"

// worst is a template's length when {{first_name}} and {{last_name}} take
// their longest values.
func worst(tpl string, bounds map[string]int) int {
	n := utf8.RuneCountInString(tpl)
	for _, v := range []struct {
		name     string
		fallback int
	}{{"first_name", firstNameFallback}, {"last_name", 0}, {"city", 8}} {
		ph := "{{" + v.name + "}}"
		c := strings.Count(tpl, ph)
		n += c * (max(bounds[v.name], v.fallback) - utf8.RuneCountInString(ph))
	}
	return n
}

func pick(options []string, fill func(string) string, bounds map[string]int, limit int) string {
	for _, o := range options {
		if s := fill(o); worst(s, bounds) <= limit {
			return s
		}
	}
	return fill(options[len(options)-1])
}

func contentAnswer(env envelope, scenario string) contentText {
	folded := textx.FoldKey(stripDirective(env.Brief))
	d := discountOf(folded)
	if scenario == "wrong_discount" {
		d = "50"
	}
	formal := strings.Contains(folded, "resmi") || !strings.Contains(folded, "samimi")
	cart := strings.Contains(folded, "sepet")
	v := informalPlain
	switch {
	case formal && cart:
		v = formalCart
	case formal:
		v = formalPlain
	case cart:
		v = informalCart
	}
	fill := func(s string) string {
		if d == "" {
			s = noDiscount.Replace(s)
		}
		return strings.ReplaceAll(s, "{D}", d)
	}
	bounds := map[string]int{}
	for _, b := range env.Variables {
		bounds[b.Name] = b.MaxLength
	}
	smsLimit := 160
	if f := env.SMSFooter; f != "" {
		smsLimit -= 1 + utf8.RuneCountInString(f)
	}
	out := contentText{
		SMSText:      pick(v.sms, fill, bounds, smsLimit),
		EmailSubject: pick(v.subject, fill, bounds, 80),
		EmailBody:    fill(v.body[0]),
	}
	switch scenario {
	case "invented_link":
		out.EmailBody += "\n\nDetaylar için: " + InventedLink
	case "sms_too_long":
		out.SMSText = strings.TrimSpace(strings.Repeat("Sepetindeki ürünler seni bekliyor! ", 5))
	case "unknown_variable":
		out.SMSText = "Merhaba {{phone}}, sepetin seni bekliyor!"
	}
	return out
}
