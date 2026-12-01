package segment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"scc/internal/jsonx"
	"scc/internal/textx"
)

// MaxDocBytes bounds a segment document (LLM output or request body).
const MaxDocBytes = 32 << 10

// Semantic issue codes (besides the jsonx schema codes).
const (
	CodeEmpty          = "SEGMENT_EMPTY"
	CodeDuplicateField = "DUPLICATE_CONDITION"
	CodeAlwaysTrue     = "CONDITION_ALWAYS_TRUE"
	CodeConflict       = "CONDITIONS_NOT_ALLOWED"
	CodeReasonMissing  = "REASON_MISSING"
	CodeUnknownCity    = "UNKNOWN_CITY"
)

// Validator turns untrusted segment JSON into a Rule. LLM output and human
// edits go through the same steps (CLAUDE.md invariants, R5c, R11b):
//  1. raw bytes: size, UTF-8, one value, no duplicate keys;
//  2. canonicalization of enum-like strings (ASCII case, Turkish case folding
//     of city names to their code, NFC);
//  3. the full JSON Schema (types, enums, ranges, no unknown fields);
//  4. a typed decode;
//  5. semantic rules of the field registry.
type Validator struct {
	schema *jsonx.Schema
	codes  []string
	byKey  map[string]string
}

// NewValidator builds a validator for the given canonical cities.
func NewValidator(cities []City) (*Validator, error) {
	v := &Validator{byKey: map[string]string{}}
	for _, c := range cities {
		v.codes = append(v.codes, c.Code)
		for _, name := range append([]string{c.Code, c.Display}, c.Aliases...) {
			v.byKey[textx.FoldKey(name)] = c.Code
		}
	}
	s, err := jsonx.Compile(schemaDoc(v.codes))
	if err != nil {
		return nil, fmt.Errorf("segment schema: %w", err)
	}
	v.schema = s
	return v, nil
}

// CityCodes returns the canonical city codes in registry order.
func (v *Validator) CityCodes() []string { return slices.Clone(v.codes) }

// Parse validates a segment.v1 document. A rule with issues is never used.
func (v *Validator) Parse(raw []byte) (Rule, []jsonx.Issue) {
	if is := jsonx.CheckRaw(raw, MaxDocBytes); is != nil {
		return Rule{}, []jsonx.Issue{*is}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return Rule{}, []jsonx.Issue{{Code: jsonx.CodeInvalidJSON, Params: map[string]any{"detail": err.Error()}}}
	}
	// R3c: list lengths are checked as sent, before canonicalize folds
	// duplicates; a list longer than its field allows is a violation.
	if issues := longLists(doc); len(issues) > 0 {
		return Rule{}, issues
	}
	v.canonicalize(doc)
	if issues := v.unknownCities(doc); len(issues) > 0 {
		return Rule{}, issues
	}
	if issues := v.schema.ValidateValue(doc); len(issues) > 0 {
		return Rule{}, issues
	}

	clean, err := json.Marshal(doc)
	if err != nil {
		return Rule{}, []jsonx.Issue{{Code: jsonx.CodeInvalidJSON}}
	}
	td := json.NewDecoder(bytes.NewReader(clean))
	td.DisallowUnknownFields()
	var r Rule
	if err := td.Decode(&r); err != nil {
		return Rule{}, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
	}
	r.SchemaVersion = SchemaVersion
	if issues := semantic(&r); len(issues) > 0 {
		return Rule{}, issues
	}
	return r, nil
}

// longLists reports value lists longer than their field allows, as the model
// or the person sent them: a language list has one place per language, any
// other list MaxValues (the schema's maxItems). The report is capped like the
// schema's: it goes into the error body, the call record and the repair
// prompt.
func longLists(doc any) []jsonx.Issue {
	m, _ := doc.(map[string]any)
	conds, _ := m["conditions"].([]any)
	var issues []jsonx.Issue
	for i, c := range conds {
		cm, _ := c.(map[string]any)
		values, ok := cm["values"].([]any)
		if !ok {
			continue
		}
		limit := MaxValues
		if f, _ := cm["field"].(string); textx.LowerASCII(strings.TrimSpace(f)) == "language" {
			limit = len(Languages)
		}
		if len(values) <= limit {
			continue
		}
		issues = append(issues, jsonx.Issue{
			Path: "/conditions/" + strconv.Itoa(i) + "/values", Code: jsonx.CodeOutOfRange,
			Params: map[string]any{"max": limit, "length": len(values)},
		})
		if len(issues) == jsonx.MaxIssues {
			break
		}
	}
	return issues
}

// canonicalize rewrites, in place, the strings whose spelling the model (or a
// person) may vary without changing the meaning. Unknown values are left
// untouched so the schema reports them.
func (v *Validator) canonicalize(doc any) {
	m, ok := doc.(map[string]any)
	if !ok {
		return
	}
	for _, k := range []string{"status", "channel_hint"} {
		if s, ok := m[k].(string); ok {
			m[k] = textx.LowerASCII(strings.TrimSpace(s))
		}
	}
	if s, ok := m["reason"].(string); ok {
		m["reason"] = strings.TrimSpace(textx.NFC(s))
	}
	if list, ok := m["unmapped"].([]any); ok {
		out := make([]any, 0, len(list))
		for _, it := range list {
			if s, ok := it.(string); ok {
				if s = strings.TrimSpace(textx.NFC(s)); s != "" {
					out = append(out, s)
				}
				continue
			}
			out = append(out, it)
		}
		m["unmapped"] = out
	}
	conds, _ := m["conditions"].([]any)
	for _, c := range conds {
		cm, ok := c.(map[string]any)
		if !ok {
			continue
		}
		for _, k := range []string{"field", "op"} {
			if s, ok := cm[k].(string); ok {
				cm[k] = textx.LowerASCII(strings.TrimSpace(s))
			}
		}
		values, ok := cm["values"].([]any)
		if !ok {
			continue
		}
		seen := map[string]bool{}
		out := make([]any, 0, len(values))
		for _, val := range values {
			s, ok := val.(string)
			if !ok {
				out = append(out, val)
				continue
			}
			switch cm["field"] {
			case "city":
				if code, ok := v.byKey[textx.FoldKey(s)]; ok {
					s = code
				}
			case "language":
				s = textx.LowerASCII(strings.TrimSpace(s))
			}
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
		cm["values"] = out
	}
}

// unknownCities reports city values that matched no canonical city after
// canonicalization ("Istanbull"), with their exact path (R31); the report is
// capped like the schema's.
func (v *Validator) unknownCities(doc any) []jsonx.Issue {
	m, _ := doc.(map[string]any)
	conds, _ := m["conditions"].([]any)
	var issues []jsonx.Issue
	for i, c := range conds {
		cm, _ := c.(map[string]any)
		if cm["field"] != "city" {
			continue
		}
		values, _ := cm["values"].([]any)
		for j, val := range values {
			s, ok := val.(string)
			if ok && !slices.Contains(v.codes, s) {
				issues = append(issues, jsonx.Issue{
					Path:   "/conditions/" + strconv.Itoa(i) + "/values/" + strconv.Itoa(j),
					Code:   CodeUnknownCity,
					Params: map[string]any{"value": textx.Truncate(s, 60)},
				})
				if len(issues) == jsonx.MaxIssues {
					return issues
				}
			}
		}
	}
	return issues
}

func semantic(r *Rule) []jsonx.Issue {
	var issues []jsonx.Issue
	switch r.Status {
	case StatusUninterpretable:
		if len(r.Conditions) > 0 {
			issues = append(issues, jsonx.Issue{Path: "/conditions", Code: CodeConflict})
		}
		if r.Reason == "" {
			issues = append(issues, jsonx.Issue{Path: "/reason", Code: CodeReasonMissing})
		}
		return issues
	case StatusOK:
		r.Reason = ""
		if len(r.Conditions) == 0 {
			// An empty rule would reach everyone (R3d).
			return []jsonx.Issue{{Path: "/conditions", Code: CodeEmpty}}
		}
	}
	seen := map[string]bool{}
	for i, c := range r.Conditions {
		path := "/conditions/" + strconv.Itoa(i)
		if seen[c.Field] {
			issues = append(issues, jsonx.Issue{Path: path + "/field", Code: CodeDuplicateField, Params: map[string]any{"field": c.Field}})
		}
		seen[c.Field] = true
		if f, _ := fieldByName(c.Field); f.Kind == KindCount && c.Op == OpGTE && c.Value != nil && *c.Value == 0 {
			issues = append(issues, jsonx.Issue{Path: path + "/value", Code: CodeAlwaysTrue})
		}
	}
	return issues
}
