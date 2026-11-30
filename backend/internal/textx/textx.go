// Package textx holds the text rules every limit and comparison depends on
// (CLAUDE.md invariants, Y4, R8, R31):
//
//   - All input is normalized to NFC once at the boundary.
//   - Length is the number of Unicode code points (runes) of the NFC text;
//     never bytes (Go len) or UTF-16 units (JS .length).
//   - Case folding for matching uses explicit Turkish rules (İ↔i, I↔ı), never
//     the standard library's: strings.ToUpper("i") is "I" instead of "İ", and
//     strings.EqualFold("İ", "i") is false. (JavaScript's "İ".toLowerCase() is
//     "i" plus a combining dot, two code points.)
//
// The web client implements the same rules in web/src/text; both sides are
// tested against web/src/shared/text-vectors.json.
package textx

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// NFC returns s in Unicode normalization form C.
func NFC(s string) string { return norm.NFC.String(s) }

// Len returns the number of code points of s after NFC normalization.
func Len(s string) int { return utf8.RuneCountInString(NFC(s)) }

// Fits reports whether s has at most limit code points after NFC.
func Fits(s string, limit int) bool { return Len(s) <= limit }

// Truncate returns the NFC form of s cut to at most max code points; it never
// splits a code point.
func Truncate(s string, max int) string {
	s = NFC(s)
	if max <= 0 {
		return ""
	}
	n := 0
	for i := range s {
		if n == max {
			return s[:i]
		}
		n++
	}
	return s
}

// TrimSpace removes leading and trailing white space as Go's unicode.IsSpace
// defines it: ASCII spaces, U+0085, U+00A0 and the Unicode White_Space
// characters, but not U+FEFF or U+200B. The web client trims with the same
// set (web/src/text/count.ts, shared vectors), so a brief near a limit gets
// the same verdict on both sides.
func TrimSpace(s string) string { return strings.TrimSpace(s) }

// TruncateBytes cuts s to at most max bytes without splitting a code point;
// it is for storage limits counted in bytes (e.g. an octet_length CHECK).
func TruncateBytes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 0 {
		return ""
	}
	cut := 0
	for i := range s { // i is the start of a code point: a safe cut
		if i > max {
			break
		}
		cut = i
	}
	return s[:cut]
}

// LowerASCII lowercases only the ASCII letters A–Z. It is for ASCII-only
// identifiers (log levels, e-mail addresses built from ASCII, domains).
func LowerASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

// EqualASCIIFold compares two ASCII strings case-insensitively.
func EqualASCIIFold(a, b string) bool { return LowerASCII(a) == LowerASCII(b) }

// turkishPlain maps the Turkish (and circumflexed) lowercase letters to their
// plain Latin base letter, so that "Eskişehir" and "Eskisehir" share a key.
var turkishPlain = strings.NewReplacer(
	"ı", "i", "ş", "s", "ğ", "g", "ü", "u", "ö", "o", "ç", "c",
	"â", "a", "î", "i", "û", "u",
)

// FoldKey returns the matching key of s: NFC, Turkish lowercase (İ→i, I→ı),
// Turkish letters reduced to their base letter, whitespace collapsed and
// trimmed. "ISTANBUL", "İstanbul" and "istanbul" share the key "istanbul";
// "Istanbull" keeps its own key. Keys are for matching only, never for display.
func FoldKey(s string) string {
	lower := strings.ToLowerSpecial(unicode.TurkishCase, NFC(s))
	plain := turkishPlain.Replace(lower)
	return strings.Join(strings.Fields(plain), " ")
}
