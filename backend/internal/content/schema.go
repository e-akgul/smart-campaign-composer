package content

import "scc/internal/jsonx"

// schemaDoc is the full content schema. All three fields are always required,
// whatever the channel set: one schema, one compiled grammar, and a channel
// switched on later needs no new generation (phase 4 plan §6). maxLength only
// stops absurd answers; the limits are checked on the rendered NFC text
// (Check), so even the body's cap is far above its limit: an NFD body is
// longer in code points than the same body in NFC.
func schemaDoc() map[string]any {
	field := func(maxLen int, desc string) map[string]any {
		return map[string]any{"type": "string", "maxLength": maxLen, "description": desc}
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []any{"sms_text", "email_subject", "email_body"},
		"properties": map[string]any{
			"sms_text":      field(1000, "The SMS; it may use {{first_name}}, {{last_name}} and {{city}}."),
			"email_subject": field(500, "The e-mail subject, one line."),
			"email_body":    field(4*BodyLimit, "The e-mail body as plain text paragraphs, without an unsubscribe line or the campaign link."),
		},
	}
}

// APISchema is the schema sent to the model: without the keywords structured
// outputs reject (D14).
func APISchema() map[string]any { return jsonx.StripForAPI(schemaDoc()) }

var compiled = mustCompile()

func mustCompile() *jsonx.Schema {
	s, err := jsonx.Compile(schemaDoc())
	if err != nil {
		panic(err)
	}
	return s
}
