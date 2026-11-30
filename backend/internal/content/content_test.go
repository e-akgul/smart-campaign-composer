package content_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"scc/internal/content"
	"scc/internal/jsonx"
)

type vectors struct {
	ContentVariables []content.Variable `json:"content_variables"`
	WorstCase        []struct {
		Name     string
		Template string
		Bounds   content.Bounds
		Footer   string
		Length   int
	} `json:"worst_case"`
	FieldLength []struct {
		Name   string
		Field  string
		Text   string
		Bounds content.Bounds
		Footer string
		Length int
	} `json:"field_length"`
}

// loadVectors reads web/src/shared/text-vectors.json, the file the web
// counter is tested against as well (R8b).
func loadVectors(t *testing.T) vectors {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		raw, err := os.ReadFile(filepath.Join(dir, "web/src/shared/text-vectors.json"))
		if err == nil {
			var v vectors
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Fatal(err)
			}
			if len(v.WorstCase) == 0 || len(v.ContentVariables) == 0 || len(v.FieldLength) == 0 {
				t.Fatal("the content vector groups are empty")
			}
			return v
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("text-vectors.json not found")
		}
		dir = parent
	}
}

// Y4, R8b: the worst case is measured the same way here and in the web
// editor; the variable list and fallbacks are the shared ones.
func TestWorstCaseSharedVectors(t *testing.T) {
	v := loadVectors(t)
	if got, _ := json.Marshal(content.Variables); string(got) != mustJSON(v.ContentVariables) {
		t.Fatalf("variables %s differ from the shared vectors %s", got, mustJSON(v.ContentVariables))
	}
	for _, c := range v.WorstCase {
		if got := content.SMSWorstCase(c.Template, c.Bounds, c.Footer); got != c.Length {
			t.Errorf("%s: %d, want %d", c.Name, got, c.Length)
		}
	}
}

// R8b, R9, Y4: a text is measured the way the checks see it (NFC, trimmed,
// the subject on one line, canonical variables), in the worst case, the body
// at least as written; the web editor measures the same (shared vectors).
func TestFieldLengthSharedVectors(t *testing.T) {
	for _, c := range loadVectors(t).FieldLength {
		env := content.Env{Footer: c.Footer, SMS: c.Bounds, Email: c.Bounds}
		if got := content.FieldLength(c.Field, c.Text, env); got != c.Length {
			t.Errorf("%s: %d, want %d", c.Name, got, c.Length)
		}
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

var noBounds = content.Env{SMS: content.Bounds{}, Email: content.Bounds{}}

func texts(sms, subject, body string) content.Content {
	return content.Content{SMSText: sms, EmailSubject: subject, EmailBody: body}
}

func hasIssue(issues []jsonx.Issue, path, code string) bool {
	for _, is := range issues {
		if is.Path == path && is.Code == code {
			return true
		}
	}
	return false
}

// R8a, R9a, R9b, Y4, Y25: the limits apply to the rendered text in the worst
// case: the longest value of every variable and the SMS footer included.
func TestLimitsInTheWorstCase(t *testing.T) {
	ok := "Sepetindeki ürünler seni bekliyor."
	long40 := content.Env{Footer: "", SMS: content.Bounds{"first_name": 40}, Email: content.Bounds{"first_name": 40}}
	for _, c := range []struct {
		name       string
		c          content.Content
		env        content.Env
		path, code string
	}{
		{"160 ş fits", texts(strings.Repeat("ş", 160), ok, ok), noBounds, "", ""},
		{"161 ş", texts(strings.Repeat("ş", 161), ok, ok), noBounds, "/sms_text", content.CodeSMSTooLong},
		{"footer pushes over", texts(strings.Repeat("a", 150), ok, ok), content.Env{Footer: "RET yaz 4609"}, "/sms_text", content.CodeSMSTooLong},
		{"longest name pushes over", texts("{{first_name}}, "+strings.Repeat("a", 125), ok, ok), long40, "/sms_text", content.CodeSMSTooLong},
		{"short names fit", texts("{{first_name}}, "+strings.Repeat("a", 125), ok, ok), content.Env{SMS: content.Bounds{"first_name": 10}}, "", ""},
		{"empty sms", texts(" ", ok, ok), noBounds, "/sms_text", content.CodeSMSEmpty},
		{"empty subject", texts(ok, "", ok), noBounds, "/email_subject", content.CodeSubjectEmpty},
		{"81 subject", texts(ok, strings.Repeat("k", 81), ok), noBounds, "/email_subject", content.CodeSubjectTooLong},
		{"subject with the longest name", texts(ok, "{{first_name}} "+strings.Repeat("k", 50), ok), long40, "/email_subject", content.CodeSubjectTooLong},
		{"empty body", texts(ok, ok, "\n"), noBounds, "/email_body", content.CodeBodyEmpty},
		{"5001 body", texts(ok, ok, strings.Repeat("b", 5001)), noBounds, "/email_body", content.CodeBodyTooLong},
		{"5000 body fits", texts(ok, ok, strings.Repeat("b", 5000)), noBounds, "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, issues := content.Check(c.c, c.env)
			if c.code == "" {
				if len(issues) > 0 {
					t.Fatalf("unexpected issues %+v", issues)
				}
				return
			}
			if !hasIssue(issues, c.path, c.code) {
				t.Fatalf("issues %+v lack %s at %s", issues, c.code, c.path)
			}
		})
	}
}

// R8, R9a, R9b: no text may render empty for any recipient. last_name has
// no fallback, so a text made of last names only is empty for a recipient
// without one.
func TestTextThatMayRenderEmpty(t *testing.T) {
	ok := "Sepetindeki ürünler seni bekliyor."
	for _, c := range []struct {
		name       string
		c          content.Content
		path, code string
	}{
		{"sms of a last name", texts("{{last_name}}", ok, ok), "/sms_text", content.CodeSMSEmpty},
		{"subject of last names", texts(ok, "{{last_name}} {{ last_name }}", ok), "/email_subject", content.CodeSubjectEmpty},
		{"body of a last name", texts(ok, ok, "\n{{last_name}}\n"), "/email_body", content.CodeBodyEmpty},
		{"first name has a fallback", texts("{{first_name}}", ok, ok), "", ""},
		{"text around a last name", texts("{{last_name}} ailesine", ok, ok), "", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, issues := content.Check(c.c, noBounds)
			if c.code == "" {
				if len(issues) > 0 {
					t.Fatalf("unexpected issues %+v", issues)
				}
				return
			}
			if !hasIssue(issues, c.path, c.code) {
				t.Fatalf("issues %+v lack %s at %s", issues, c.code, c.path)
			}
		})
	}
}

// Y4: lengths are measured on the NFC form. A body sent in NFD (ş as s and a
// combining cedilla) is not refused for its NFD length.
func TestValidateMeasuresTheBodyAfterNFC(t *testing.T) {
	body := strings.Repeat("s\u0327", 3000) // 6000 code points in NFD, 3000 in NFC
	raw, _ := json.Marshal(content.Content{SMSText: "Merhaba", EmailSubject: "Konu", EmailBody: body})
	c, issues := content.Validate(raw, noBounds)
	if len(issues) > 0 {
		t.Fatalf("issues %+v", issues)
	}
	if n := utf8.RuneCountInString(c.EmailBody); n != 3000 {
		t.Fatalf("stored body has %d code points, want the NFC 3000", n)
	}
}

// R10b, Y15: only whitelisted variables, written with double braces; spaces
// inside the braces are fine and are stored canonically.
func TestVariables(t *testing.T) {
	for _, c := range []struct{ sms, code string }{
		{"Merhaba {{phone}}", content.CodeUnknownVariable},
		{"Merhaba {{firstname}}", content.CodeUnknownVariable},
		{"Merhaba {{first_name}", content.CodeBrokenVariable},
		{"Merhaba first_name}}", content.CodeBrokenVariable},
	} {
		if _, issues := content.Check(texts(c.sms, "Konu", "Gövde"), noBounds); !hasIssue(issues, "/sms_text", c.code) {
			t.Errorf("%q: issues %+v lack %s", c.sms, issues, c.code)
		}
	}
	got, issues := content.Check(texts("Merhaba {{ first_name }}", "{{city}} için", "Sayın {{last_name}}"), noBounds)
	if len(issues) > 0 || got.SMSText != "Merhaba {{first_name}}" {
		t.Fatalf("canonical form %q, issues %+v", got.SMSText, issues)
	}
}

// R24, R30a: an LLM answer goes through the raw checks and the schema before
// the rules; nothing is guessed.
func TestValidateRejectsBrokenAnswers(t *testing.T) {
	for _, c := range []struct{ raw, code string }{
		{`{"sms_text":"a"`, jsonx.CodeInvalidJSON},
		{"```json\n{}\n```", jsonx.CodeInvalidJSON},
		{`{"sms_text":"a","email_subject":"b","email_body":"c","html":"<b>x</b>"}`, jsonx.CodeUnknownField},
		{`{"sms_text":"a","email_subject":"b"}`, jsonx.CodeMissingField},
		{`{"sms_text":"a\u0000","email_subject":"b","email_body":"c"}`, jsonx.CodeNULCharacter},
	} {
		_, issues := content.Validate([]byte(c.raw), noBounds)
		found := false
		for _, is := range issues {
			found = found || is.Code == c.code
		}
		if !found {
			t.Errorf("%q: issues %+v lack %s", c.raw, issues, c.code)
		}
	}
	if _, issues := content.Validate([]byte(`{"sms_text":"Merhaba {{first_name}}","email_subject":"Konu","email_body":"Gövde"}`), noBounds); len(issues) > 0 {
		t.Fatalf("a valid answer was refused: %+v", issues)
	}
}
