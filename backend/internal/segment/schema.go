package segment

import "scc/internal/jsonx"

// City is one canonical city (the cities table).
type City struct {
	Code    string   `json:"code"`
	Display string   `json:"display"`
	Aliases []string `json:"-"`
}

func strs(v []string) []any {
	out := make([]any, len(v))
	for i, s := range v {
		out[i] = s
	}
	return out
}

// schemaDoc is the full segment.v1 output schema. Every property is required:
// structured outputs then emit fields in schema order and no optional or
// union-typed parameter limit is touched. Enum values are lowercase
// snake_case (structured outputs do not guarantee enum casing). The reason
// asks for one short sentence, never for reasoning: asking a model for its
// reasoning in an output field can trigger a reasoning_extraction refusal.
func schemaDoc(cityCodes []string) map[string]any {
	ops := func(f string) []any {
		field, _ := fieldByName(f)
		return strs(field.Ops)
	}
	city := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"field", "op", "values"},
		"properties": map[string]any{
			"field": map[string]any{"type": "string", "const": "city"},
			"op":    map[string]any{"type": "string", "enum": ops("city")},
			"values": map[string]any{
				"type": "array", "minItems": 1, "maxItems": MaxValues,
				"items": map[string]any{"type": "string", "enum": strs(cityCodes)},
			},
		},
	}
	lang := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"field", "op", "values"},
		"properties": map[string]any{
			"field": map[string]any{"type": "string", "const": "language"},
			"op":    map[string]any{"type": "string", "enum": ops("language")},
			"values": map[string]any{
				"type": "array", "minItems": 1, "maxItems": len(Languages),
				"items": map[string]any{"type": "string", "enum": strs(Languages)},
			},
		},
	}
	count := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"field", "op", "value", "window_days"},
		"properties": map[string]any{
			"field": map[string]any{"type": "string", "enum": countFieldNames(),
				"description": "Number of cart_add or purchase events of the user."},
			"op":          map[string]any{"type": "string", "enum": strs([]string{OpGTE, OpLTE, OpEQ})},
			"value":       map[string]any{"type": "integer", "minimum": 0, "maximum": MaxCount},
			"window_days": map[string]any{"type": "integer", "minimum": MinWindowDays, "maximum": MaxWindowDays, "description": "Look-back window in days, relative to now."},
		},
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"status", "reason", "conditions", "unmapped", "channel_hint"},
		"properties": map[string]any{
			"status": map[string]any{"type": "string", "enum": []any{StatusOK, StatusUninterpretable},
				"description": "uninterpretable when the brief cannot be expressed with these fields at all."},
			"reason": map[string]any{"type": "string", "maxLength": MaxReasonLen,
				"description": "One short sentence for the marketer when status is uninterpretable; empty otherwise."},
			"conditions": map[string]any{
				"type": "array", "maxItems": MaxConditions,
				"description": "All conditions must hold (AND).",
				"items":       map[string]any{"anyOf": []any{city, lang, count}},
			},
			"unmapped": map[string]any{
				"type": "array", "maxItems": MaxUnmapped,
				"description": "Short quotes of brief criteria these fields cannot express.",
				"items":       map[string]any{"type": "string", "maxLength": MaxUnmappedLen},
			},
			"channel_hint": map[string]any{"type": "string", "enum": []any{HintSMS, HintEmail, HintBoth, HintNone},
				"description": "The channel the brief asks for, or none."},
		},
	}
}

// APISchema is the schema sent to the model: the full schema without the
// keywords structured outputs reject (D14).
func APISchema(cityCodes []string) map[string]any {
	return jsonx.StripForAPI(schemaDoc(cityCodes))
}
