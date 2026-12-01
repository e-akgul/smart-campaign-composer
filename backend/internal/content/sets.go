package content

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"scc/internal/jsonx"
)

// Text sets (D30): a campaign may have one text set per language and, with
// an A/B test, a second one per language. "tr" is the primary set (the one
// every campaign has, stored in the version's own columns); "tr_b", "en"
// and "en_b" are the others. A recipient gets the set of their language and
// bucket (dispatch.Enqueue).
const (
	SetTR  = "tr"
	SetTRB = "tr_b"
	SetEN  = "en"
	SetENB = "en_b"
)

// SetOrder is every set key in display and digest order.
var SetOrder = []string{SetTR, SetTRB, SetEN, SetENB}

// Languages a campaign can write for: Turkish always, English on request.
var Languages = []string{"tr", "en"}

// Set is the texts of a content version, by set key.
type Set map[string]Content

// LangOf is the language of a set key.
func LangOf(key string) string { return strings.TrimSuffix(key, "_b") }

// SetKeys are the sets a campaign needs: one per language, two with an A/B
// test, in SetOrder. Turkish is always among them.
func SetKeys(languages []string, ab bool) []string {
	var keys []string
	for _, key := range SetOrder {
		lang := LangOf(key)
		if lang != SetTR && !slices.Contains(languages, lang) {
			continue
		}
		if strings.HasSuffix(key, "_b") && !ab {
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

// Keys are the set's keys in SetOrder.
func (s Set) Keys() []string {
	var keys []string
	for _, k := range SetOrder {
		if _, ok := s[k]; ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// FieldName is the flat answer field of a set's text: the Turkish set keeps
// the bare names, the others are prefixed ("en__sms_text"), so the stream
// follows every field at the top level (D23).
func FieldName(key, field string) string {
	if key == SetTR {
		return field
	}
	return key + "__" + field
}

// IssuePath is where an issue of a set's text points: "/sms_text" for the
// Turkish set, "/en/sms_text" for the others.
func IssuePath(key, field string) string {
	if key == SetTR {
		return "/" + field
	}
	return "/" + key + "/" + field
}

var textFields = []string{FieldSMS, FieldSubject, FieldBody}

// SetSchema is the answer schema for the sets asked: every text of every
// set, flat and required (D30).
func SetSchema(keys []string) map[string]any {
	base := schemaDoc()["properties"].(map[string]any)
	props := map[string]any{}
	required := []any{}
	for _, key := range keys {
		for _, f := range textFields {
			name := FieldName(key, f)
			prop := map[string]any{}
			for k, v := range base[f].(map[string]any) {
				prop[k] = v
			}
			if key != SetTR {
				prop["description"] = setDescription(key) + " " + prop["description"].(string)
			}
			props[name] = prop
			required = append(required, name)
		}
	}
	return map[string]any{"type": "object", "additionalProperties": false, "required": required, "properties": props}
}

func setDescription(key string) string {
	switch key {
	case SetTRB:
		return "Variant B in Turkish:"
	case SetEN:
		return "In English:"
	case SetENB:
		return "Variant B in English:"
	}
	return ""
}

// SetAPISchema is SetSchema without the keywords structured outputs reject.
func SetAPISchema(keys []string) map[string]any { return jsonx.StripForAPI(SetSchema(keys)) }

// ValidateSet checks an answer with the sets asked: raw bytes, the schema
// (a missing or an extra set is an issue), then each set on its own with
// the fallbacks of its language. A single "tr" set is Validate.
func ValidateSet(raw []byte, keys []string, env Env) (Set, []jsonx.Issue) {
	if is := jsonx.CheckRaw(raw, MaxDocBytes*len(keys)); is != nil {
		return nil, []jsonx.Issue{*is}
	}
	schema, err := jsonx.Compile(SetSchema(keys))
	if err != nil {
		return nil, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
	}
	if issues := schema.Validate(raw); len(issues) > 0 {
		return nil, issues
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var flat map[string]string
	if err := dec.Decode(&flat); err != nil {
		return nil, []jsonx.Issue{{Code: jsonx.CodeSchemaViolation, Params: map[string]any{"detail": err.Error()}}}
	}
	set := Set{}
	for _, key := range keys {
		set[key] = Content{
			SMSText:      flat[FieldName(key, FieldSMS)],
			EmailSubject: flat[FieldName(key, FieldSubject)],
			EmailBody:    flat[FieldName(key, FieldBody)],
		}
	}
	return CheckSet(set, env)
}

// CheckSet runs Check on every set with the fallbacks of its language; the
// issues name their set (IssuePath).
func CheckSet(set Set, env Env) (Set, []jsonx.Issue) {
	out := Set{}
	var issues []jsonx.Issue
	for _, key := range set.Keys() {
		e := env
		e.Lang = LangOf(key)
		c, is := Check(set[key], e)
		out[key] = c
		for _, i := range is {
			i.Path = IssuePath(key, strings.TrimPrefix(i.Path, "/"))
			issues = append(issues, i)
		}
	}
	return out, issues
}

// DigestSet is the digest approval locks (R13b): a single set digests as
// Digest did, so approvals made before sets keep their digest; more sets
// digest their texts in SetOrder.
func DigestSet(s Set) string {
	keys := s.Keys()
	if len(keys) == 1 && keys[0] == SetTR {
		return Digest(s[SetTR])
	}
	var b bytes.Buffer
	for _, k := range keys {
		b.WriteString(k + "=" + Digest(s[k]) + "\n")
	}
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:])
}

// WarningsSet runs Warnings on every set (R12, D30): each set is compared
// with the brief on its own. The Turkish set's warnings keep their ids; the
// others carry their set in the id and in the field or channel param
// ("en/sms_text", "en/sms"), so each is accepted on its own.
func WarningsSet(brief string, cta *string, channels []string, s Set) []Warning {
	out := []Warning{}
	for _, key := range s.Keys() {
		for _, w := range Warnings(brief, cta, channels, s[key]) {
			if key != SetTR {
				w = prefixWarning(key, w)
			}
			out = append(out, w)
		}
	}
	return out
}

func prefixWarning(key string, w Warning) Warning {
	params := map[string]any{}
	for k, v := range w.Params {
		params[k] = v
	}
	for _, p := range []string{"field", "channel"} {
		if v, ok := params[p].(string); ok {
			params[p] = key + "/" + v
		}
	}
	parts := strings.SplitN(w.ID, ":", 3)
	if len(parts) == 3 {
		parts[1] = key + "/" + parts[1]
	}
	w.ID = strings.Join(parts, ":")
	w.Params = params
	return w
}

// SortedKeys returns the keys of any map of sets in SetOrder (helper for
// callers holding the extra sets alone).
func SortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return slices.Index(SetOrder, keys[i]) < slices.Index(SetOrder, keys[j]) })
	return keys
}
