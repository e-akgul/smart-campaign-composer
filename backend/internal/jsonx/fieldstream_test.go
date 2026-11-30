package jsonx_test

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"scc/internal/jsonx"
)

var streamFields = []string{"sms_text", "email_subject", "email_body"}

// A content answer with every escape a model may write: quotes, backslashes,
// \n and \t, \u escapes including a surrogate pair (🌸), raw Turkish letters
// and emoji, and a field the stream does not follow.
const streamDoc = `{"sms_text":"{{first_name}}, \"%30\" indirim\nçok yakın \\ ç 🌸\tson",` +
	`"other":"atla \" \\ A","email_subject":"Konu ü 🌸",` +
	`"email_body":"Satır 1\n\nSatır 2 — ş   😀 x"}`

func feed(fs *jsonx.FieldStream, chunks ...string) map[string]string {
	got := map[string]*strings.Builder{}
	for _, c := range chunks {
		for _, f := range fs.Write(c) {
			if !utf8.ValidString(f.Text) {
				panic("fragment is not valid UTF-8: " + f.Text)
			}
			if got[f.Field] == nil {
				got[f.Field] = &strings.Builder{}
			}
			got[f.Field].WriteString(f.Text)
		}
	}
	out := map[string]string{}
	for k, b := range got {
		out[k] = b.String()
	}
	return out
}

func runeBoundaries(s string) []int {
	var out []int
	for i := range s {
		out = append(out, i)
	}
	return append(out, len(s))
}

// R7c, Y12: at every split into three pieces (a text delta always holds whole
// code points), the fragments add up to exactly what json.Unmarshal decodes.
func TestFieldStreamMatchesUnmarshalAtEverySplit(t *testing.T) {
	var want map[string]string
	if err := json.Unmarshal([]byte(streamDoc), &want); err != nil {
		t.Fatal(err)
	}
	delete(want, "other")
	bounds := runeBoundaries(streamDoc)
	for a, i := range bounds {
		for _, j := range bounds[a:] {
			fs := jsonx.NewFieldStream(streamFields...)
			got := feed(fs, streamDoc[:i], streamDoc[i:j], streamDoc[j:])
			for _, f := range streamFields {
				if got[f] != want[f] {
					t.Fatalf("split %d/%d: %s = %q, want %q", i, j, f, got[f], want[f])
				}
			}
			if _, ok := got["other"]; ok {
				t.Fatal("an unfollowed field leaked")
			}
			if fs.Broken() {
				t.Fatalf("split %d/%d: a valid document was reported broken", i, j)
			}
		}
	}
}

// Text arrives before the document ends: the preview shows it at once (R7b).
func TestFieldStreamReportsTextEarly(t *testing.T) {
	fs := jsonx.NewFieldStream(streamFields...)
	frags := fs.Write(`{"sms_text":"Merhaba, sepet`)
	if len(frags) == 0 || frags[0].Field != "sms_text" || !strings.HasPrefix("Merhaba, sepet", frags[0].Text) || frags[0].Text == "" {
		t.Fatalf("fragments = %+v", frags)
	}
}

// What is not a JSON object stops the preview; the final validation decides.
func TestFieldStreamBrokenInput(t *testing.T) {
	for _, c := range []struct{ name, doc string }{
		{"markdown fence", "```json\n{\"sms_text\":\"a\"}\n```"},
		{"text after the object", `{"sms_text":"a"} Umarım işinize yarar.`},
		{"a followed field is not a string", `{"sms_text":5}`},
		{"bad escape", `{"sms_text":"a\x"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			fs := jsonx.NewFieldStream(streamFields...)
			feed(fs, c.doc)
			if !fs.Broken() {
				t.Fatalf("%q not reported broken", c.doc)
			}
		})
	}
}
