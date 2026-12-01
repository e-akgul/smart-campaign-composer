package content

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"strings"

	"scc/internal/textx"
)

// SMS is the text that goes out: the rendered template and, when set, the
// footer on its own line (Y25).
func SMS(rendered, footer string) string {
	if footer = textx.NFC(footer); footer == "" {
		return rendered
	}
	return rendered + "\n" + footer
}

// CTALine is the system line with the campaign link (D15).
func CTALine(url string) string { return CTALineLang(url, "tr") }

// UnsubscribeLine is the fixed Turkish line that ends every e-mail (R9e).
func UnsubscribeLine(url string) string { return UnsubscribeLineLang(url, "tr") }

// CTALineLang and UnsubscribeLineLang are the system lines in the
// recipient's language (R54, D30); the link is the same.
func CTALineLang(url, lang string) string {
	if lang == "en" {
		return "Campaign page: " + url
	}
	return "Kampanya sayfası: " + url
}

func UnsubscribeLineLang(url, lang string) string {
	if lang == "en" {
		return "If you no longer want these e-mails, you can unsubscribe: " + url
	}
	return "Bu e-postaları almak istemiyorsanız aboneliğinizden çıkabilirsiniz: " + url
}

// EmailBody is the body that goes out: the rendered template, the campaign
// link when there is one (D15) and, last, the unsubscribe line (R9e). The two
// system lines do not count toward the body limit.
func EmailBody(rendered string, cta *string, unsubscribeURL string) string {
	return EmailBodyLang(rendered, cta, unsubscribeURL, "tr")
}

// EmailBodyLang is EmailBody with the system lines in a language.
func EmailBodyLang(rendered string, cta *string, unsubscribeURL, lang string) string {
	var b strings.Builder
	b.WriteString(rendered)
	if cta != nil && *cta != "" {
		b.WriteString("\n\n" + CTALineLang(*cta, lang))
	}
	b.WriteString("\n\n" + UnsubscribeLineLang(unsubscribeURL, lang))
	return b.String()
}

// UnsubscribeURL is the per-message link of D15: the token is the HMAC of the
// message id, so a re-created message gets the same bytes (D3).
func UnsubscribeURL(baseURL, key, messageID string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(messageID))
	return strings.TrimRight(baseURL, "/") + "/abonelik-iptal/" + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
