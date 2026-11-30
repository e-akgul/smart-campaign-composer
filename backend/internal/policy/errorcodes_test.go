package policy_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"scc/internal/apperr"
	"scc/internal/content"
)

// codeRow is a table row of docs/api.md that starts with a code: "| `CODE` |".
var codeRow = regexp.MustCompile("(?m)^\\| `([A-Z0-9_]+)` \\|")

// section is the part of a markdown text under the heading that starts with
// start, up to the next heading of the same or a higher level.
func section(t *testing.T, text, start string) string {
	t.Helper()
	i := strings.Index(text, "\n"+start)
	if i < 0 {
		t.Fatalf("no %q section", start)
	}
	level := len(strings.Fields(start)[0])
	lines := strings.Split(text[i+1:], "\n")
	var b strings.Builder
	for n, line := range lines {
		if n > 0 && strings.HasPrefix(line, "#") && len(line)-len(strings.TrimLeft(line, "#")) <= level {
			break
		}
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return b.String()
}

func matches(re *regexp.Regexp, text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		out[m[1]] = true
	}
	return out
}

// Y24, CLAUDE.md recipe "Yeni API hata kodu": every machine code the API can
// return is documented in docs/api.md and has a Turkish text in
// web/src/i18n/errors.ts; nothing is documented that the code cannot return.
func TestErrorCodesDocumented(t *testing.T) {
	docs := readFile(t, "docs/api.md")
	texts := readFile(t, "web/src/i18n/errors.ts")

	// The two tables under "## Hata kodları"; the content warnings have their
	// own table and test.
	documented := matches(codeRow, section(t, docs, "## Hata kodları"))
	// Keys of errorMessages and fieldMessages: "  CODE: '...'".
	key := regexp.MustCompile(`(?m)^\s+([A-Z0-9_]+): '`)
	translated := map[string]bool{}
	for _, m := range key.FindAllStringSubmatch(texts, -1) {
		translated[m[1]] = true
	}

	codes := append(apperr.Codes(), apperr.FieldCodes...)
	for _, c := range codes {
		if !documented[c] {
			t.Errorf("%s is not in the docs/api.md tables", c)
		}
		if !translated[c] {
			t.Errorf("%s has no Turkish text in web/src/i18n/errors.ts", c)
		}
	}
	for c := range documented {
		if !slices.Contains(codes, c) {
			t.Errorf("docs/api.md documents %s, which the API does not return", c)
		}
	}
	// Front-end-only codes are allowed in errors.ts (e.g. NETWORK).
	if !strings.Contains(texts, "NETWORK:") {
		t.Error("errors.ts lacks the NETWORK text for failed requests")
	}
}

// R12, CLAUDE.md recipe "Yeni doğruluk kontrolü": every content warning code
// is in the warnings table of docs/api.md and has a Turkish text in
// contentWarningText (web/src/i18n/tr.ts); neither lists a code the content
// checks cannot give.
func TestContentWarningsDocumented(t *testing.T) {
	documented := matches(codeRow, section(t, readFile(t, "docs/api.md"), "### İçerik uyarıları"))

	tr := readFile(t, "web/src/i18n/tr.ts")
	start := strings.Index(tr, "export function contentWarningText")
	if start < 0 {
		t.Fatal("web/src/i18n/tr.ts has no contentWarningText")
	}
	body := tr[start:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}
	translated := matches(regexp.MustCompile(`case '([A-Z0-9_]+)':`), body)

	codes := content.WarningCodes()
	for _, c := range codes {
		if !documented[c] {
			t.Errorf("%s is not in the docs/api.md warnings table", c)
		}
		if !translated[c] {
			t.Errorf("%s has no Turkish text in contentWarningText", c)
		}
	}
	for c := range documented {
		if !slices.Contains(codes, c) {
			t.Errorf("docs/api.md documents the warning %s, which the content checks do not give", c)
		}
	}
	for c := range translated {
		if !slices.Contains(codes, c) {
			t.Errorf("contentWarningText translates %s, which the content checks do not give", c)
		}
	}
}
