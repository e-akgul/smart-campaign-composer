package mockllm

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"scc/internal/textx"
)

// The demo brain (R29b): a few Turkish patterns on the folded brief
// (textx.FoldKey: Turkish lowercase, ş→s, ı→i, …). It does not imitate a
// model's judgement; it recognises what the sample brief and the README's
// examples need and says "uninterpretable" for everything else (R29e).

// condition and rule mirror segment.v1 with the schema's field order:
// required properties are emitted in schema order, as structured outputs do.
type condition struct {
	Field      string   `json:"field"`
	Op         string   `json:"op"`
	Values     []string `json:"values,omitempty"`
	Value      *int     `json:"value,omitempty"`
	WindowDays *int     `json:"window_days,omitempty"`
}

type rule struct {
	Status      string      `json:"status"`
	Reason      string      `json:"reason"`
	Conditions  []condition `json:"conditions"`
	Unmapped    []string    `json:"unmapped"`
	ChannelHint string      `json:"channel_hint"`
}

const uninterpretableReason = "Mock bu brief'i yorumlayamadı: şehir, dil, sepete ekleme ya da satın alma ölçütü bulunamadı."

var (
	directive = regexp.MustCompile(`\[mock:([a-z0-9_]+)\]`)
	window    = regexp.MustCompile(`\bson (\d{1,3}|bir|iki|uc|dort|bes|alti|yedi|sekiz|dokuz|on|yirmi|otuz|altmis|doksan)? ?(gun|hafta|ay)`)
	noBuy     = regexp.MustCompile(`alisveris yapma(yan|mis|di)|satin alma(yan|mis|di)|siparis verme(yen|mis|di)`)
	buy       = regexp.MustCompile(`alisveris yap(an|mis|ti)|satin al(an|mis|di)|siparis ver(en|mis|di)`)
	language  = regexp.MustCompile(`\b(ingilizce|turkce) (konusan|kullanan|tercih)|\bdili (ingilizce|turkce)`)
	number    = regexp.MustCompile(`^\d{1,3}(-\d{1,3})?$`)
)

var numberWords = map[string]int{
	"bir": 1, "iki": 2, "uc": 3, "dort": 4, "bes": 5, "alti": 6, "yedi": 7, "sekiz": 8, "dokuz": 9,
	"on": 10, "yirmi": 20, "otuz": 30, "altmis": 60, "doksan": 90,
}

// stripDirective removes [mock:...] from a brief.
func stripDirective(brief string) string {
	return strings.TrimSpace(directive.ReplaceAllString(brief, " "))
}

// cityCodes reads the city enum from a segment.v1 schema.
func cityCodes(schema map[string]any) []string {
	conds, _ := prop(schema, "conditions")["items"].(map[string]any)
	branches, _ := conds["anyOf"].([]any)
	for _, b := range branches {
		bm, _ := b.(map[string]any)
		props, _ := bm["properties"].(map[string]any)
		field, _ := props["field"].(map[string]any)
		if field["const"] != "city" {
			continue
		}
		values, _ := props["values"].(map[string]any)
		items, _ := values["items"].(map[string]any)
		enum, _ := items["enum"].([]any)
		out := make([]string, 0, len(enum))
		for _, e := range enum {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func prop(schema map[string]any, name string) map[string]any {
	props, _ := schema["properties"].(map[string]any)
	p, _ := props[name].(map[string]any)
	return p
}

func intp(n int) *int { return &n }

func trimWord(w string) string { return strings.Trim(w, ".,;:!?()\"“”") }

// segmentRule turns a brief into a segment.v1 answer.
func segmentRule(brief string, cities []string) rule {
	brief = stripDirective(brief)
	words := strings.Fields(brief)
	folded := make([]string, len(words))
	for i, w := range words {
		folded[i] = trimWord(textx.FoldKey(w))
	}
	text := strings.Join(folded, " ")
	r := rule{Status: "ok", Conditions: []condition{}, Unmapped: []string{}, ChannelHint: "none"}

	// City: a word that starts with a city code ("istanbul'daki"); a
	// following "dışında" means not_in.
	var in, notIn []string
	for i, w := range folded {
		for _, code := range cities {
			if !strings.HasPrefix(w, code) {
				continue
			}
			negated := i+1 < len(folded) && (strings.HasPrefix(folded[i+1], "disinda") || strings.HasPrefix(folded[i+1], "haric"))
			if negated && !slices.Contains(notIn, code) {
				notIn = append(notIn, code)
			} else if !negated && !slices.Contains(in, code) {
				in = append(in, code)
			}
		}
	}
	switch {
	case len(in) > 0:
		r.Conditions = append(r.Conditions, condition{Field: "city", Op: "in", Values: in})
	case len(notIn) > 0:
		r.Conditions = append(r.Conditions, condition{Field: "city", Op: "not_in", Values: notIn})
	}

	if m := language.FindStringSubmatch(text); m != nil {
		code := "tr"
		if m[1] == "ingilizce" || m[3] == "ingilizce" {
			code = "en"
		}
		r.Conditions = append(r.Conditions, condition{Field: "language", Op: "in", Values: []string{code}})
	}

	days := 30
	if m := window.FindStringSubmatch(text); m != nil {
		n := 1
		if m[1] != "" {
			if v, err := strconv.Atoi(m[1]); err == nil {
				n = v
			} else {
				n = numberWords[m[1]]
			}
		}
		switch m[2] {
		case "hafta":
			n *= 7
		case "ay":
			n *= 30
		}
		if n >= 1 && n <= 365 {
			days = n
		}
	}
	if strings.Contains(text, "sepet") {
		r.Conditions = append(r.Conditions, condition{Field: "cart_add_count", Op: "gte", Value: intp(1), WindowDays: intp(days)})
	}
	switch {
	case noBuy.MatchString(text):
		r.Conditions = append(r.Conditions, condition{Field: "purchase_count", Op: "eq", Value: intp(0), WindowDays: intp(days)})
	case buy.MatchString(text):
		r.Conditions = append(r.Conditions, condition{Field: "purchase_count", Op: "gte", Value: intp(1), WindowDays: intp(days)})
	}

	sms, email := false, false
	for _, w := range folded {
		switch {
		case w == "sms" || strings.HasPrefix(w, "sms'"):
			sms = true
		case strings.HasPrefix(w, "e-posta") || strings.HasPrefix(w, "eposta") || strings.HasPrefix(w, "e-mail") ||
			strings.HasPrefix(w, "email") || strings.HasPrefix(w, "mail"):
			email = true
		}
	}
	switch {
	case sms && email:
		r.ChannelHint = "both"
	case sms:
		r.ChannelHint = "sms"
	case email:
		r.ChannelHint = "email"
	}

	r.Unmapped = unmapped(words, folded)
	if len(r.Conditions) == 0 {
		return rule{Status: "uninterpretable", Reason: uninterpretableReason, Conditions: []condition{}, Unmapped: r.Unmapped, ChannelHint: r.ChannelHint}
	}
	return r
}

// unmapped quotes audience criteria the fields cannot express (R2c): age,
// gender, loyalty tiers, birthdays. Quotes come from the original words.
func unmapped(words, folded []string) []string {
	var out []string
	add := func(from, to int) {
		q := trimWord(strings.Join(words[from:to], " "))
		if q != "" && !slices.Contains(out, q) && len(out) < 10 {
			out = append(out, q)
		}
	}
	for i, w := range folded {
		switch {
		case number.MatchString(w) && i+1 < len(folded) && strings.HasPrefix(folded[i+1], "yas"):
			end := i + 2
			if end < len(folded) && (strings.HasPrefix(folded[end], "ust") || strings.HasPrefix(folded[end], "alt") || strings.HasPrefix(folded[end], "aras")) {
				end++
			}
			add(i, end)
		case strings.HasPrefix(w, "kadin") || strings.HasPrefix(w, "erkek"):
			add(i, i+1)
		case strings.HasPrefix(w, "vip") || strings.HasPrefix(w, "premium") || strings.HasPrefix(w, "sadik"):
			add(i, i+1)
		case strings.HasPrefix(w, "dogum") && i+1 < len(folded):
			add(i, i+2)
		}
	}
	if out == nil {
		out = []string{}
	}
	return out
}
