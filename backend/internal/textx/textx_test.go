package textx_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"scc/internal/textx"
)

// vectors mirrors web/src/shared/text-vectors.json; the web tests read the
// same file, so the frontend counter and the backend validator cannot drift
// apart (R8b).
type vectors struct {
	Count []struct {
		Name  string
		Input string
		Runes int
	}
	Limits []struct {
		Name   string
		Repeat string
		Times  int
		Limit  int
		Fits   bool
	}
	Truncate []struct {
		Name   string
		Input  string
		Max    int
		Output string
	}
	SMS []struct {
		Name     string
		Input    string
		Repeat   string
		Times    int
		Encoding string
		Units    int
		Parts    int
	}
	Fold []struct {
		Input string
		Key   string
	}
	Whitespace []struct {
		Name   string
		Input  string
		Output string
	}
}

const vectorsFile = "web/src/shared/text-vectors.json"

// loadVectors finds the shared file by walking up from the package directory;
// it exists both in the repository and in the test image.
func loadVectors(t *testing.T) vectors {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		raw, err := os.ReadFile(filepath.Join(dir, vectorsFile))
		if err == nil {
			var v vectors
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatalf("%s: %v", vectorsFile, err)
			}
			if len(v.Count) == 0 || len(v.Limits) == 0 || len(v.SMS) == 0 || len(v.Fold) == 0 || len(v.Whitespace) == 0 {
				t.Fatalf("%s: a vector group is empty", vectorsFile)
			}
			return v
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("%s not found above the package directory", vectorsFile)
		}
		dir = parent
	}
}

func TestSharedVectors(t *testing.T) {
	v := loadVectors(t)
	for _, c := range v.Count {
		if got := textx.Len(c.Input); got != c.Runes {
			t.Errorf("count %s: Len = %d, want %d", c.Name, got, c.Runes)
		}
	}
	for _, c := range v.Limits {
		s := strings.Repeat(c.Repeat, c.Times)
		if got := textx.Fits(s, c.Limit); got != c.Fits {
			t.Errorf("limit %s: Fits = %v, want %v", c.Name, got, c.Fits)
		}
	}
	for _, c := range v.Truncate {
		if got := textx.Truncate(c.Input, c.Max); got != c.Output {
			t.Errorf("truncate %s: %q, want %q", c.Name, got, c.Output)
		}
	}
	for _, c := range v.SMS {
		in := c.Input
		if c.Repeat != "" {
			in = strings.Repeat(c.Repeat, c.Times)
		}
		got := textx.SMS(in)
		if got.Encoding != c.Encoding || got.Units != c.Units || got.Parts != c.Parts {
			t.Errorf("sms %s: %+v, want %s/%d/%d", c.Name, got, c.Encoding, c.Units, c.Parts)
		}
	}
	for _, c := range v.Fold {
		if got := textx.FoldKey(c.Input); got != c.Key {
			t.Errorf("fold %q: %q, want %q", c.Input, got, c.Key)
		}
	}
	for _, c := range v.Whitespace {
		if got := textx.TrimSpace(c.Input); got != c.Output {
			t.Errorf("trim %s: %q, want %q", c.Name, got, c.Output)
		}
	}
}

// The standard library's case rules are not Turkish: strings.ToUpper("i") is
// "I" (Turkish: "İ"), strings.ToLower("I") is "i" (Turkish: "ı"), and
// strings.EqualFold does not treat "İ" and "i" as equal, so a match on
// "İstanbul" would miss "istanbul". (In JavaScript, "İ".toLowerCase() is even
// two code points.) FoldKey makes these rules explicit.
func TestStdlibCaseRulesAreNotTurkish(t *testing.T) {
	if strings.ToUpper("i") != "I" || strings.ToLower("I") != "i" { //nolint:forbidigo // demonstrates the forbidden calls
		t.Fatal("stdlib casing changed; revisit the premise of textx")
	}
	if strings.EqualFold("İstanbul", "istanbul") { //nolint:forbidigo // demonstrates the forbidden call
		t.Fatal("strings.EqualFold now folds İ; revisit the premise of textx")
	}
	if textx.FoldKey("İstanbul") != textx.FoldKey("istanbul") || textx.FoldKey("ISPARTA") != "isparta" {
		t.Fatal("FoldKey must match Turkish case variants")
	}
}

func TestLowerASCIILeavesNonASCIIAlone(t *testing.T) {
	if got := textx.LowerASCII("INFO İŞ"); got != "info İŞ" {
		t.Fatalf("LowerASCII = %q", got)
	}
	if !textx.EqualASCIIFold("LocalHost", "localhost") || textx.EqualASCIIFold("İ", "i") {
		t.Fatal("EqualASCIIFold must fold ASCII only")
	}
}

func TestNFCIsAppliedBeforeCounting(t *testing.T) {
	nfd := "ş"
	if len([]rune(nfd)) != 2 || textx.Len(nfd) != 1 || textx.NFC(nfd) != "ş" {
		t.Fatalf("NFD ş: runes=%d Len=%d NFC=%q", len([]rune(nfd)), textx.Len(nfd), textx.NFC(nfd))
	}
}

func TestTruncateBytesKeepsCodePoints(t *testing.T) {
	for _, c := range []struct {
		in   string
		max  int
		want string
	}{
		{"abc", 5, "abc"},
		{"abc", 3, "abc"},
		{"abc", 2, "ab"},
		{"şş", 3, "ş"}, // ş is 2 bytes: 3 bytes hold one
		{"şş", 4, "şş"},
		{"🌸a", 3, ""}, // the 4-byte emoji does not fit
		{"a🌸", 4, "a"},
		{"x", 0, ""},
	} {
		got := textx.TruncateBytes(c.in, c.max)
		if got != c.want || len(got) > c.max {
			t.Errorf("TruncateBytes(%q, %d) = %q, want %q", c.in, c.max, got, c.want)
		}
	}
}
