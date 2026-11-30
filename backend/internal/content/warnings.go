package content

import (
	"crypto/sha256"
	"encoding/hex"
	"unicode/utf8"

	"scc/internal/textx"
)

// Warning is a soft finding about the content (R12, R9e): it never blocks
// saving, and approval needs it acknowledged (R13g).
type Warning struct {
	ID     string         `json:"id"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Warning codes.
const (
	WarnPercent     = "PERCENT_NOT_IN_BRIEF"
	WarnAmount      = "AMOUNT_NOT_IN_BRIEF"
	WarnURL         = "URL_NOT_IN_BRIEF"
	WarnCoupon      = "COUPON_NOT_IN_BRIEF"
	WarnDate        = "DATE_NOT_IN_BRIEF"
	WarnDeadline    = "DEADLINE_NOT_IN_BRIEF"
	WarnOfferMissed = "OFFER_MISSING"
	WarnUnsubscribe = "UNSUBSCRIBE_TEXT"
)

// WarningCodes lists every warning code (docs/api.md and the Turkish texts
// must cover them all).
func WarningCodes() []string {
	return []string{WarnPercent, WarnAmount, WarnURL, WarnCoupon, WarnDate, WarnDeadline, WarnOfferMissed, WarnUnsubscribe}
}

var codeOf = map[string]string{
	kindPercent: WarnPercent, kindAmount: WarnAmount, kindURL: WarnURL,
	kindCoupon: WarnCoupon, kindDate: WarnDate, kindDeadline: WarnDeadline,
}

// channelFields are the texts each channel sends.
var channelFields = []struct {
	channel string
	fields  []string
}{
	{"sms", []string{"sms_text"}},
	{"email", []string{"email_subject", "email_body"}},
}

// Warnings compares the facts of the content with the brief: a percentage,
// amount, coupon, link, date or deadline the brief does not give; the brief's
// offer missing from a channel; an unsubscribe line written by the model. The
// campaign link (cta) counts as given (D15). channels are the enabled ones;
// the texts of a disabled channel are not checked.
func Warnings(brief string, cta *string, channels []string, c Content) []Warning {
	given := map[string]map[string]bool{}
	var offers []fact
	for _, f := range extract(brief) {
		if given[f.kind] == nil {
			given[f.kind] = map[string]bool{}
		}
		if !given[f.kind][f.key] && (f.kind == kindPercent || f.kind == kindAmount) {
			offers = append(offers, f)
		}
		given[f.kind][f.key] = true
	}
	if cta != nil && *cta != "" {
		for _, f := range extract(*cta) {
			if f.kind == kindURL {
				if given[kindURL] == nil {
					given[kindURL] = map[string]bool{}
				}
				given[kindURL][f.key] = true
			}
		}
	}

	text := map[string]string{"sms_text": c.SMSText, "email_subject": c.EmailSubject, "email_body": c.EmailBody}
	out := []Warning{}
	seen := map[string]bool{}
	warn := func(code, where, key string, params map[string]any) {
		id := code + ":" + where + ":" + idValue(key)
		if !seen[id] {
			seen[id] = true
			out = append(out, Warning{ID: id, Code: code, Params: params})
		}
	}
	for _, cf := range channelFields {
		if !contains(channels, cf.channel) {
			continue
		}
		present := map[string]bool{}
		for _, field := range cf.fields {
			for _, f := range extract(text[field]) {
				switch f.kind {
				case kindUnsubscribe:
					if field == "email_body" {
						warn(WarnUnsubscribe, field, f.key, map[string]any{"field": field, "value": f.value})
					}
					continue
				case kindPercent, kindAmount:
					present[f.kind+":"+f.key] = true
				}
				if !given[f.kind][f.key] {
					warn(codeOf[f.kind], field, f.kind+":"+f.key, map[string]any{"field": field, "value": f.value})
				}
			}
		}
		for _, o := range offers {
			if !present[o.kind+":"+o.key] {
				warn(WarnOfferMissed, cf.channel, o.kind+":"+o.key, map[string]any{"channel": cf.channel, "value": o.value})
			}
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// maxIDValue bounds the value part of a warning id (D22): approval accepts
// warnings by id, and a long tracking link must not make one too long.
const maxIDValue = 64

// idValue is key itself when short; a longer one keeps its first code points
// and gets a digest of the whole, so the id stays stable and distinct.
func idValue(key string) string {
	if utf8.RuneCountInString(key) <= maxIDValue {
		return key
	}
	sum := sha256.Sum256([]byte(key))
	return textx.Truncate(key, maxIDValue-17) + "~" + hex.EncodeToString(sum[:8])
}
