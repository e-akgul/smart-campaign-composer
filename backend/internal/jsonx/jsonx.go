// Package jsonx holds the checks every untrusted JSON document passes before
// Go decodes it (D14): request bodies and LLM output alike.
//
// Go's decoder fills missing fields with zero values, ignores unknown keys and
// keeps the last of duplicate keys, so the raw bytes are checked first, then
// the document is validated against a JSON Schema, and only then decoded
// into a typed struct.
package jsonx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

// Issue is one problem with a document: a JSON pointer to the offending value
// ("" for the whole document), a stable machine code and parameters.
type Issue struct {
	Path   string         `json:"path"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Issue codes.
const (
	CodeTooLarge        = "TOO_LARGE"
	CodeInvalidUTF8     = "INVALID_UTF8"
	CodeInvalidJSON     = "INVALID_JSON"
	CodeDuplicateKey    = "DUPLICATE_KEY"
	CodeTooDeep         = "TOO_DEEP"
	CodeMissingField    = "MISSING_FIELD"
	CodeUnknownField    = "UNKNOWN_FIELD"
	CodeWrongType       = "WRONG_TYPE"
	CodeNotAllowed      = "NOT_ALLOWED"
	CodeOutOfRange      = "OUT_OF_RANGE"
	CodeNoMatchingShape = "NO_MATCHING_SHAPE"
	CodeSchemaViolation = "SCHEMA_VIOLATION"
	// CodeNULCharacter: a string carries U+0000, which Postgres text and
	// jsonb cannot store; it is refused at the boundary instead of failing
	// later as an internal error.
	CodeNULCharacter = "NUL_CHARACTER"
)

const maxDepth = 32

// CheckRaw rejects documents that are too large, not UTF-8, not exactly one
// JSON value, nested too deeply, carrying a duplicate object key or a U+0000
// character in a key or string.
func CheckRaw(raw []byte, maxBytes int) *Issue {
	if len(raw) > maxBytes {
		return &Issue{Code: CodeTooLarge, Params: map[string]any{"max_bytes": maxBytes}}
	}
	if !utf8.Valid(raw) {
		return &Issue{Code: CodeInvalidUTF8}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if is := walk(dec, "", 0); is != nil {
		return is
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return &Issue{Code: CodeInvalidJSON, Params: map[string]any{"detail": "trailing data after the JSON value"}}
	}
	return nil
}

func walk(dec *json.Decoder, path string, depth int) *Issue {
	if depth > maxDepth {
		return &Issue{Path: path, Code: CodeTooDeep, Params: map[string]any{"max_depth": maxDepth}}
	}
	tok, err := dec.Token()
	if err != nil {
		return invalid(path, err)
	}
	if str, ok := tok.(string); ok && strings.IndexByte(str, 0) >= 0 {
		return &Issue{Path: path, Code: CodeNULCharacter}
	}
	delim, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := map[string]bool{}
		for dec.More() {
			kt, err := dec.Token()
			if err != nil {
				return invalid(path, err)
			}
			key, _ := kt.(string)
			if strings.IndexByte(key, 0) >= 0 {
				// Reported at the object: the key itself cannot be a path.
				return &Issue{Path: path, Code: CodeNULCharacter}
			}
			child := path + "/" + Escape(key)
			if seen[key] {
				return &Issue{Path: child, Code: CodeDuplicateKey}
			}
			seen[key] = true
			if is := walk(dec, child, depth+1); is != nil {
				return is
			}
		}
	case '[':
		for i := 0; dec.More(); i++ {
			if is := walk(dec, path+"/"+strconv.Itoa(i), depth+1); is != nil {
				return is
			}
		}
	}
	if _, err := dec.Token(); err != nil { // the closing delimiter
		return invalid(path, err)
	}
	return nil
}

func invalid(path string, err error) *Issue {
	return &Issue{Path: path, Code: CodeInvalidJSON, Params: map[string]any{"detail": err.Error()}}
}

// Escape escapes one JSON pointer token (RFC 6901).
func Escape(token string) string {
	return strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1")
}

// Schema is a compiled JSON Schema (draft 2020-12).
type Schema struct {
	s *jsonschema.Schema
}

// Compile compiles a schema document given as Go values.
func Compile(doc map[string]any) (*Schema, error) {
	raw, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft2020)
	const loc = "mem:///schema.json"
	if err := c.AddResource(loc, v); err != nil {
		return nil, err
	}
	s, err := c.Compile(loc)
	if err != nil {
		return nil, err
	}
	return &Schema{s: s}, nil
}

// Validate validates raw JSON bytes against the schema.
func (s *Schema) Validate(raw []byte) []Issue {
	v, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return []Issue{*invalid("", err)}
	}
	return s.ValidateValue(v)
}

// ValidateValue validates an already decoded document (values from
// jsonschema.UnmarshalJSON or json.Decoder with UseNumber).
func (s *Schema) ValidateValue(v any) []Issue {
	err := s.s.Validate(v)
	if err == nil {
		return nil
	}
	var ve *jsonschema.ValidationError
	if !errors.As(err, &ve) {
		return []Issue{{Code: CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
	}
	var out []Issue
	collect(ve, &out)
	return dedupe(out)
}

var printer = message.NewPrinter(language.English)

// MaxIssues caps a validation report: the UI, the error body and the repair
// prompt get the first problems, never an unbounded list.
const MaxIssues = 20

// collect turns the error tree into issues. An anyOf/oneOf failure becomes one
// NO_MATCHING_SHAPE issue at the value that matched no branch (with the first
// branch errors as detail); listing every branch's errors as separate issues
// would mislead both the UI and the repair prompt.
func collect(ve *jsonschema.ValidationError, out *[]Issue) {
	if len(*out) >= MaxIssues {
		return
	}
	keyword := lastKeyword(ve)
	if keyword == "anyOf" || keyword == "oneOf" {
		var details []string
		leaves(ve, &details)
		*out = append(*out, Issue{
			Path:   pointer(ve.InstanceLocation),
			Code:   CodeNoMatchingShape,
			Params: map[string]any{"keyword": keyword, "detail": strings.Join(details, "; ")},
		})
		return
	}
	if len(ve.Causes) > 0 {
		for _, c := range ve.Causes {
			collect(c, out)
		}
		return
	}
	*out = append(*out, Issue{
		Path:   pointer(ve.InstanceLocation),
		Code:   codeFor(keyword),
		Params: map[string]any{"keyword": keyword, "detail": ve.ErrorKind.LocalizedString(printer)},
	})
}

func lastKeyword(ve *jsonschema.ValidationError) string {
	if kp := ve.ErrorKind.KeywordPath(); len(kp) > 0 {
		return kp[len(kp)-1]
	}
	return ""
}

func pointer(location []string) string {
	path := ""
	for _, tok := range location {
		path += "/" + Escape(tok)
	}
	return path
}

func leaves(ve *jsonschema.ValidationError, out *[]string) {
	if len(*out) >= 3 {
		return
	}
	if len(ve.Causes) == 0 {
		*out = append(*out, pointer(ve.InstanceLocation)+": "+ve.ErrorKind.LocalizedString(printer))
		return
	}
	for _, c := range ve.Causes {
		leaves(c, out)
	}
}

func codeFor(keyword string) string {
	switch keyword {
	case "required":
		return CodeMissingField
	case "additionalProperties", "unevaluatedProperties":
		return CodeUnknownField
	case "type":
		return CodeWrongType
	case "enum", "const":
		return CodeNotAllowed
	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum",
		"minLength", "maxLength", "minItems", "maxItems":
		return CodeOutOfRange
	case "anyOf", "oneOf":
		return CodeNoMatchingShape
	default:
		return CodeSchemaViolation
	}
}

func dedupe(in []Issue) []Issue {
	seen := map[string]bool{}
	out := in[:0]
	for _, is := range in {
		k := is.Path + "\x00" + is.Code
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, is)
	}
	return out
}

// unsupportedForAPI are the JSON Schema keywords Claude's structured outputs
// reject with a 400. The backend keeps them in the full schema and enforces
// them itself; the copy sent to the model drops them (D14).
var unsupportedForAPI = []string{
	"$schema", "$id", "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf",
	"minLength", "maxLength", "maxItems", "uniqueItems", "minProperties", "maxProperties",
}

// StripForAPI returns a deep copy of a schema without the keywords that
// structured outputs do not support. minItems is kept only when it is 0 or 1.
func StripForAPI(doc map[string]any) map[string]any {
	out, _ := strip(doc).(map[string]any)
	return out
}

func strip(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if slices.Contains(unsupportedForAPI, k) {
				continue
			}
			if k == "minItems" {
				if n, ok := asInt(val); ok && n > 1 {
					continue
				}
			}
			out[k] = strip(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = strip(val)
		}
		return out
	default:
		return v
	}
}

func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil
	default:
		return 0, false
	}
}
