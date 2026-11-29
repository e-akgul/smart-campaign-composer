package policy_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"scc/internal/apperr"
)

// Y24, CLAUDE.md recipe "Yeni API hata kodu": every machine code the API can
// return is documented in docs/api.md and has a Turkish text in
// web/src/i18n/errors.ts; nothing is documented that the code cannot return.
func TestErrorCodesDocumented(t *testing.T) {
	docs := readFile(t, "docs/api.md")
	texts := readFile(t, "web/src/i18n/errors.ts")

	// The two tables of docs/api.md: "| `CODE` |" rows.
	row := regexp.MustCompile("(?m)^\\| `([A-Z0-9_]+)` \\|")
	documented := map[string]bool{}
	for _, m := range row.FindAllStringSubmatch(docs, -1) {
		documented[m[1]] = true
	}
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
