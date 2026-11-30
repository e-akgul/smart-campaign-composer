package jsonx_test

import (
	"strings"
	"testing"

	"scc/internal/jsonx"
)

func TestCheckRaw(t *testing.T) {
	for _, c := range []struct {
		name, doc, code, path string
	}{
		{"valid", `{"a":1,"b":[1,{"c":2}]}`, "", ""},
		// Go's decoder would silently keep the second value.
		{"duplicate key", `{"a":1,"a":2}`, jsonx.CodeDuplicateKey, "/a"},
		{"nested duplicate", `{"x":[{"k":1,"k":1}]}`, jsonx.CodeDuplicateKey, "/x/0/k"},
		{"trailing data", `{"a":1} {"b":2}`, jsonx.CodeInvalidJSON, ""},
		{"broken", `{"a":`, jsonx.CodeInvalidJSON, "/a"},
		{"not utf8", "{\"a\":\"\xff\"}", jsonx.CodeInvalidUTF8, ""},
		{"too deep", strings.Repeat("[", 40) + strings.Repeat("]", 40), jsonx.CodeTooDeep, ""},
		{"escaped pointer", `{"a/b":1,"a/b":2}`, jsonx.CodeDuplicateKey, "/a~1b"},
		// Postgres text and jsonb cannot hold U+0000 (an internal error later).
		{"nul in a string", `{"a":["ok","x\u0000y"]}`, jsonx.CodeNULCharacter, "/a/1"},
		{"nul in a key", `{"o":{"k\u0000":1}}`, jsonx.CodeNULCharacter, "/o"},
		{"raw nul byte", "{\"a\":\"x\x00\"}", jsonx.CodeInvalidJSON, "/a"},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := jsonx.CheckRaw([]byte(c.doc), 1024)
			if c.code == "" {
				if is != nil {
					t.Fatalf("unexpected issue %+v", is)
				}
				return
			}
			if is == nil || is.Code != c.code || (c.path != "" && !strings.HasPrefix(is.Path, c.path)) {
				t.Fatalf("got %+v, want %s at %s", is, c.code, c.path)
			}
		})
	}
	if is := jsonx.CheckRaw([]byte(`"`+strings.Repeat("x", 2000)+`"`), 100); is == nil || is.Code != jsonx.CodeTooLarge {
		t.Fatalf("size limit: %+v", is)
	}
}

func schema(t *testing.T) *jsonx.Schema {
	t.Helper()
	s, err := jsonx.Compile(map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"name", "n"},
		"properties": map[string]any{
			"name": map[string]any{"type": "string", "maxLength": 3},
			"n":    map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSchemaIssuesCarryPathsAndCodes(t *testing.T) {
	s := schema(t)
	if is := s.Validate([]byte(`{"name":"ab","n":3}`)); len(is) != 0 {
		t.Fatalf("valid document: %+v", is)
	}
	want := map[string]string{
		`{"name":"ab"}`:                  jsonx.CodeMissingField,
		`{"name":"ab","n":3,"x":1}`:      jsonx.CodeUnknownField,
		`{"name":"ab","n":"3"}`:          jsonx.CodeWrongType,
		`{"name":"ab","n":9}`:            jsonx.CodeOutOfRange,
		`{"name":"şğüö","n":1}`:          jsonx.CodeOutOfRange,
		`{"name":"ab","n":2.5}`:          jsonx.CodeWrongType,
		`{"name":"abc","n":1,"name2":0}`: jsonx.CodeUnknownField,
	}
	for doc, code := range want {
		is := s.Validate([]byte(doc))
		found := false
		for _, i := range is {
			if i.Code == code {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: issues %+v, want %s", doc, is, code)
		}
	}
	// maxLength counts code points: three Turkish letters fit.
	if is := s.Validate([]byte(`{"name":"şğü","n":1}`)); len(is) != 0 {
		t.Errorf("three code points rejected: %+v", is)
	}
}

func TestStripForAPIRemovesUnsupportedKeywords(t *testing.T) {
	full := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"list": map[string]any{"type": "array", "minItems": 1, "maxItems": 20,
				"items": map[string]any{"type": "string", "maxLength": 200, "enum": []any{"a"}}},
			"n":    map[string]any{"type": "integer", "minimum": 1, "maximum": 365},
			"many": map[string]any{"type": "array", "minItems": 2},
		},
	}
	api := jsonx.StripForAPI(full)
	text := render(api)
	for _, gone := range []string{"$schema", "maxItems", "maxLength", "minimum", "maximum", `"minItems":2`} {
		if strings.Contains(text, gone) {
			t.Errorf("API schema still contains %s: %s", gone, text)
		}
	}
	for _, kept := range []string{`"minItems":1`, `"enum"`, `"type":"integer"`} {
		if !strings.Contains(text, kept) {
			t.Errorf("API schema lost %s: %s", kept, text)
		}
	}
	if !strings.Contains(render(full), "maxItems") {
		t.Error("StripForAPI must not modify its input")
	}
}
