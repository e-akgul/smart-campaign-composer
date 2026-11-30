package content

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"scc/internal/textx"
)

// Variable is one whitelisted personalization variable (Y15).
type Variable struct {
	Name string `json:"name"`
	// Fallback replaces an empty value, and a value that itself looks like a
	// template, so no sent message carries "{{" (R10d, R10g).
	Fallback string `json:"fallback"`
}

// Variables is the whitelist, in display order.
var Variables = []Variable{
	{Name: "first_name", Fallback: "Değerli Müşterimiz"},
	{Name: "last_name", Fallback: ""},
	{Name: "city", Fallback: "şehriniz"},
}

// placeholder matches {{name}} with optional spaces inside the braces.
var placeholder = regexp.MustCompile(`\{\{\s*([^{}]*?)\s*\}\}`)

func variable(name string) (Variable, bool) {
	for _, v := range Variables {
		if v.Name == name {
			return v, true
		}
	}
	return Variable{}, false
}

// bound is what one occurrence of a variable can take at most: the
// audience's longest value or the fallback, whichever is longer.
func bound(v Variable, b Bounds) int {
	return max(b[v.Name], utf8.RuneCountInString(v.Fallback))
}

// WorstCase is the length of a template when every variable takes its
// longest value: the literal code points plus, per occurrence, the larger of
// the bound and the fallback (Y4). An unknown variable counts as written.
func WorstCase(tpl string, b Bounds) int {
	tpl = textx.NFC(tpl)
	n, last := 0, 0
	for _, m := range placeholder.FindAllStringSubmatchIndex(tpl, -1) {
		n += utf8.RuneCountInString(tpl[last:m[0]])
		if v, ok := variable(tpl[m[2]:m[3]]); ok {
			n += bound(v, b)
		} else {
			n += utf8.RuneCountInString(tpl[m[0]:m[1]])
		}
		last = m[1]
	}
	return n + utf8.RuneCountInString(tpl[last:])
}

// SMSWorstCase is WorstCase plus the footer on its own line (Y25).
func SMSWorstCase(tpl string, b Bounds, footer string) int {
	n := WorstCase(tpl, b)
	if footer = textx.NFC(footer); footer != "" {
		n += 1 + utf8.RuneCountInString(footer)
	}
	return n
}

// Render replaces the variables in one pass: a value is never read as a
// template again (R10c). An empty value gets the variable's fallback (R10d),
// and so does one with a brace: it may look like a template, or join a brace
// next to the variable into "{{" (R10g).
func Render(tpl string, values map[string]string) string {
	return placeholder.ReplaceAllStringFunc(textx.NFC(tpl), func(m string) string {
		name := strings.TrimSpace(m[2 : len(m)-2])
		v, ok := variable(name)
		if !ok {
			return m // Check refuses unknown variables before anything renders
		}
		value := textx.TrimSpace(textx.NFC(values[name]))
		if value == "" || strings.ContainsAny(value, "{}") {
			return v.Fallback
		}
		return value
	})
}

// mayRenderEmpty reports whether a template can render to white space only:
// its literal text is blank and every variable in it can be empty (last_name,
// whose fallback is empty).
func mayRenderEmpty(tpl string) bool {
	rest := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		if v, ok := variable(strings.TrimSpace(m[2 : len(m)-2])); ok && v.Fallback == "" {
			return ""
		}
		return "x"
	})
	return textx.TrimSpace(rest) == ""
}

// canonical rewrites {{ name }} to {{name}} and reports unknown and broken
// variables.
func canonical(tpl string) (string, []problem) {
	var problems []problem
	out := placeholder.ReplaceAllStringFunc(tpl, func(m string) string {
		name := strings.TrimSpace(m[2 : len(m)-2])
		if _, ok := variable(name); !ok {
			problems = append(problems, problem{code: CodeUnknownVariable, params: map[string]any{"name": textx.Truncate(name, 40)}})
			return m
		}
		return "{{" + name + "}}"
	})
	rest := placeholder.ReplaceAllString(out, "")
	if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
		problems = append(problems, problem{code: CodeBrokenVariable})
	}
	return out, problems
}

type problem struct {
	code   string
	params map[string]any
}
