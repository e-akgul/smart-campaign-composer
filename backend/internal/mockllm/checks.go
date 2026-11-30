package mockllm

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// apiError is an error the real Messages API would return.
type apiError struct {
	status  int
	errType string
	message string
}

func badRequest(format string, args ...any) *apiError {
	return &apiError{status: 400, errType: "invalid_request_error", message: fmt.Sprintf(format, args...)}
}

// topLevel are the request fields the mock knows; anything else is refused
// as the real API refuses extra inputs.
var topLevel = []string{
	"model", "max_tokens", "messages", "system", "output_config", "fallbacks", "metadata",
	"stop_sequences", "stream", "thinking", "temperature", "top_p", "top_k", "tools", "tool_choice",
	"service_tier", "container", "context_management", "mcp_servers",
}

// unsupportedSchemaKeywords are rejected by structured outputs (D14); the
// backend strips them before sending (jsonx.StripForAPI).
var unsupportedSchemaKeywords = []string{
	"minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum", "multipleOf",
	"minLength", "maxLength", "maxItems", "uniqueItems", "minProperties", "maxProperties",
}

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

// Structured-output limits of the real API.
const (
	maxOptionalParams = 24
	maxUnionParams    = 16
)

// request is the decoded body.
type request struct {
	raw          map[string]any
	model        string
	schema       map[string]any
	fallbacks    bool
	userText     string
	messageCount int
}

// check applies the real API's request rules for the models this project
// uses (claude-opus-5-5): no sampling parameters, no prefill, no forced tool
// choice, adaptive thinking only, a supported output schema.
func check(body map[string]any, betas string) (*request, *apiError) {
	for k := range body {
		if !slices.Contains(topLevel, k) {
			return nil, badRequest("%s: Extra inputs are not permitted", k)
		}
	}
	for _, k := range []string{"temperature", "top_p", "top_k"} {
		if _, ok := body[k]; ok {
			return nil, badRequest("%s: sampling parameters are not supported for this model", k)
		}
	}
	req := &request{raw: body}
	model, _ := body["model"].(string)
	if model == "" {
		return nil, badRequest("model: Field required")
	}
	req.model = model
	if n, ok := asNumber(body["max_tokens"]); !ok || n < 1 {
		return nil, badRequest("max_tokens: Field required")
	}
	if th, ok := body["thinking"].(map[string]any); ok {
		switch th["type"] {
		case "adaptive":
		case "disabled":
			return nil, badRequest("thinking.type: disabled is not supported for this model; thinking is always adaptive")
		default:
			return nil, badRequest("thinking.type: %v is not supported for this model; use adaptive", th["type"])
		}
	}
	if tc, ok := body["tool_choice"].(map[string]any); ok && (tc["type"] == "any" || tc["type"] == "tool") {
		return nil, badRequest("tool_choice: forcing tool use is not supported when thinking is enabled")
	}
	msgs, _ := body["messages"].([]any)
	if len(msgs) == 0 {
		return nil, badRequest("messages: at least one message is required")
	}
	req.messageCount = len(msgs)
	last, _ := msgs[len(msgs)-1].(map[string]any)
	if last["role"] != "user" {
		return nil, badRequest("messages: this model does not support assistant message prefill; the conversation must end with a user message")
	}
	req.userText = text(last["content"])
	if fb, ok := body["fallbacks"]; ok {
		if !strings.Contains(betas, "server-side-fallback-2026-07-01") {
			return nil, badRequest("fallbacks: requires the anthropic-beta header server-side-fallback-2026-07-01")
		}
		if fb != "default" {
			return nil, badRequest("fallbacks: must be \"default\"")
		}
		req.fallbacks = true
	}
	if oc, ok := body["output_config"].(map[string]any); ok {
		if e, ok := oc["effort"]; ok {
			s, _ := e.(string)
			if !slices.Contains(efforts, s) {
				return nil, badRequest("output_config.effort: must be one of %s", strings.Join(efforts, ", "))
			}
		}
		if f, ok := oc["format"].(map[string]any); ok {
			if f["type"] != "json_schema" {
				return nil, badRequest("output_config.format.type: must be json_schema")
			}
			schema, _ := f["schema"].(map[string]any)
			if schema == nil {
				return nil, badRequest("output_config.format.schema: Field required")
			}
			var optional, unions int
			if err := checkSchema(schema, "schema", &optional, &unions); err != nil {
				return nil, err
			}
			if optional > maxOptionalParams {
				return nil, badRequest("output_config.format.schema: more than %d optional parameters", maxOptionalParams)
			}
			if unions > maxUnionParams {
				return nil, badRequest("output_config.format.schema: more than %d parameters with union types", maxUnionParams)
			}
			req.schema = schema
		}
	}
	return req, nil
}

// checkSchema walks a JSON Schema the way structured outputs validate it.
func checkSchema(node map[string]any, path string, optional, unions *int) *apiError {
	for _, k := range unsupportedSchemaKeywords {
		if _, ok := node[k]; ok {
			return badRequest("output_config.format.%s: keyword %q is not supported", path, k)
		}
	}
	if n, ok := asNumber(node["minItems"]); ok && n > 1 {
		return badRequest("output_config.format.%s: minItems above 1 is not supported", path)
	}
	if _, ok := node["anyOf"]; ok {
		if _, t := node["type"]; t {
			return badRequest("output_config.format.%s: anyOf cannot be combined with type", path)
		}
		if _, p := node["properties"]; p {
			return badRequest("output_config.format.%s: anyOf cannot be combined with properties", path)
		}
		*unions++
	}
	if types, ok := node["type"].([]any); ok && len(types) > 1 {
		*unions++
	}
	props, hasProps := node["properties"].(map[string]any)
	if node["type"] == "object" || hasProps {
		if node["additionalProperties"] != false {
			return badRequest("output_config.format.%s: objects must set additionalProperties to false", path)
		}
		required := map[string]bool{}
		if list, ok := node["required"].([]any); ok {
			for _, r := range list {
				if s, ok := r.(string); ok {
					required[s] = true
				}
			}
		}
		for name, p := range props {
			if !required[name] {
				*optional++
			}
			if pm, ok := p.(map[string]any); ok {
				if err := checkSchema(pm, path+".properties."+name, optional, unions); err != nil {
					return err
				}
			}
		}
	}
	if items, ok := node["items"].(map[string]any); ok {
		if err := checkSchema(items, path+".items", optional, unions); err != nil {
			return err
		}
	}
	if branches, ok := node["anyOf"].([]any); ok {
		for i, b := range branches {
			if bm, ok := b.(map[string]any); ok {
				if err := checkSchema(bm, fmt.Sprintf("%s.anyOf[%d]", path, i), optional, unions); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// text returns the text of a message content (a string or text blocks).
func text(content any) string {
	switch c := content.(type) {
	case string:
		return c
	case []any:
		var b strings.Builder
		for _, block := range c {
			if m, ok := block.(map[string]any); ok && m["type"] == "text" {
				s, _ := m["text"].(string)
				b.WriteString(s)
			}
		}
		return b.String()
	}
	return ""
}

func asNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}
