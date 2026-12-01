// Package content is the campaign text: the SMS, the e-mail subject and the
// e-mail body (R7–R12, D22). It parses and checks templates, renders them in a
// single pass, measures them in the worst case of the audience (Y4) and finds
// the facts that need a human look (R12). It is pure: callers bring the brief,
// the audience bounds and the recipient values.
package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"scc/internal/jsonx"
	"scc/internal/textx"
)

// Content is one version of the three texts. The texts are templates: they
// may hold {{first_name}}, {{last_name}} and {{city}}.
type Content struct {
	SMSText      string `json:"sms_text"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
}

// Limits in code points of the rendered text (R8, R9, Y4).
const (
	SMSLimit     = 160
	SubjectLimit = 80
	BodyLimit    = 5000
)

// Field codes of the hard rules.
const (
	CodeSMSEmpty        = "SMS_EMPTY"
	CodeSMSTooLong      = "SMS_TOO_LONG"
	CodeSubjectEmpty    = "SUBJECT_EMPTY"
	CodeSubjectTooLong  = "SUBJECT_TOO_LONG"
	CodeBodyEmpty       = "BODY_EMPTY"
	CodeBodyTooLong     = "BODY_TOO_LONG"
	CodeUnknownVariable = "UNKNOWN_VARIABLE"
	CodeBrokenVariable  = "BROKEN_VARIABLE"
)

// MaxDocBytes bounds a content document (LLM output or request body).
const MaxDocBytes = 32 << 10

// Bounds is, per variable, the longest value it can take for the audience of
// a channel, in code points (Y4).
type Bounds map[string]int

// Env is what the checks need beyond the texts: the SMS footer and the
// bounds over the SMS and the e-mail audience.
type Env struct {
	Footer string
	SMS    Bounds
	Email  Bounds
	// Lang picks the fallbacks the worst case measures (R54); empty is
	// Turkish.
	Lang string
}

func (e Env) lang() string {
	if e.Lang == "" {
		return "tr"
	}
	return e.Lang
}

// Validate checks an LLM answer: raw bytes, the schema, then Check. Nothing
// is guessed: an answer with any issue is not used (R24, R30a).
func Validate(raw []byte, env Env) (Content, []jsonx.Issue) {
	if is := jsonx.CheckRaw(raw, MaxDocBytes); is != nil {
		return Content{}, []jsonx.Issue{*is}
	}
	if issues := compiled.Validate(raw); len(issues) > 0 {
		return Content{}, issues
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var c Content
	if err := dec.Decode(&c); err != nil {
		return Content{}, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
	}
	return Check(c, env)
}

// Field names of the three texts: their JSON names and error paths.
const (
	FieldSMS     = "sms_text"
	FieldSubject = "email_subject"
	FieldBody    = "email_body"
)

// rules are the hard rules of each text, in the order of the issues.
var rules = []struct {
	field               string
	emptyCode, longCode string
	limit               int
}{
	{FieldSMS, CodeSMSEmpty, CodeSMSTooLong, SMSLimit},
	{FieldSubject, CodeSubjectEmpty, CodeSubjectTooLong, SubjectLimit},
	{FieldBody, CodeBodyEmpty, CodeBodyTooLong, BodyLimit},
}

// Check normalizes the texts (NFC, trimmed, canonical variables; the subject
// on one line) and applies the hard rules in the worst case. A person's edit
// goes through it too (R11b).
func Check(c Content, env Env) (Content, []jsonx.Issue) {
	var issues []jsonx.Issue
	add := func(field, code string, params map[string]any) {
		issues = append(issues, jsonx.Issue{Path: "/" + field, Code: code, Params: params})
	}
	texts := []*string{&c.SMSText, &c.EmailSubject, &c.EmailBody}
	empty := make([]bool, len(rules))
	for i, r := range rules {
		text := normalize(r.field, *texts[i])
		if text != "" {
			var problems []problem
			text, problems = canonical(text)
			for _, p := range problems {
				add(r.field, p.code, p.params)
			}
		}
		*texts[i] = text
		// A text of last names only renders empty for a recipient without
		// one: last_name has no fallback (R9a, R9b).
		if empty[i] = text == "" || mayRenderEmpty(text); empty[i] {
			add(r.field, r.emptyCode, nil)
		}
	}
	for i, r := range rules {
		if empty[i] {
			continue
		}
		if n := FieldLength(r.field, *texts[i], env); n > r.limit {
			add(r.field, r.longCode, map[string]any{"length": n, "limit": r.limit})
		}
	}
	return c, issues
}

// normalize is a text as it is stored: NFC, trimmed, the subject on one line
// (runs of white space as one space). canonical rewrites the variables.
func normalize(field, text string) string {
	text = textx.NFC(text)
	if field == FieldSubject {
		text = strings.Join(strings.Fields(text), " ")
	}
	return textx.TrimSpace(text)
}

// FieldLength is the worst-case length of one text as the checks measure
// it: normalized, variables canonical, each at the larger of the audience's
// longest value and its fallback (Y4); the SMS with its footer (Y25); the
// body at least as written, so a short bound under many placeholders cannot
// pass a body the table would not take. The web editor measures the same
// (fieldLength, shared vectors).
func FieldLength(field, text string, env Env) int {
	t, _ := canonical(normalize(field, text))
	switch field {
	case FieldSMS:
		return SMSWorstCaseLang(t, env.SMS, env.Footer, env.lang())
	case FieldSubject:
		return WorstCaseLang(t, env.Email, env.lang())
	}
	return max(WorstCaseLang(t, env.Email, env.lang()), textx.Len(t))
}

// Lengths are the worst-case lengths of the three texts (FieldLength).
func Lengths(c Content, env Env) (sms, subject, body int) {
	return FieldLength(FieldSMS, c.SMSText, env), FieldLength(FieldSubject, c.EmailSubject, env), FieldLength(FieldBody, c.EmailBody, env)
}

// Digest is the SHA-256 of the three texts; approval locks it (R13b).
func Digest(c Content) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(c)
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:])
}
