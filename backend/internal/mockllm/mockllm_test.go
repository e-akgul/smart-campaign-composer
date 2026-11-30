package mockllm_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"scc/internal/llm"
	"scc/internal/mockllm"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok",
	}))
	t.Cleanup(srv.Close)
	return srv
}

// validBody is a request the real API accepts: structured output, effort, no
// sampling parameters, the last message from the user.
func validBody() map[string]any {
	return map[string]any{
		"model":      "claude-opus-5-5",
		"max_tokens": 16000,
		"system":     []any{map[string]any{"type": "text", "text": "system"}},
		"messages": []any{map[string]any{"role": "user", "content": []any{
			map[string]any{"type": "text", "text": `{"brief":"İstanbul'daki kullanıcılar"}`},
		}}},
		"output_config": map[string]any{
			"effort": "low",
			"format": map[string]any{"type": "json_schema", "schema": map[string]any{
				"type": "object", "additionalProperties": false, "required": []any{"x"},
				"properties": map[string]any{"x": map[string]any{"type": "string"}},
			}},
		},
	}
}

type reply struct {
	status int
	header http.Header
	body   map[string]any
}

func post(t *testing.T, url string, body map[string]any, headers map[string]string) reply {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, url+"/v1/messages", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+llm.MockAPIKey)
	req.Header.Set("Anthropic-Version", "2023-06-01")
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return reply{status: res.StatusCode, header: res.Header, body: out}
}

func with(change func(m map[string]any)) map[string]any {
	b := validBody()
	change(b)
	return b
}

func schemaWith(prop map[string]any, extra map[string]any) map[string]any {
	s := map[string]any{
		"type": "object", "additionalProperties": false, "required": []any{"x"},
		"properties": map[string]any{"x": prop},
	}
	maps.Copy(s, extra)
	return with(func(m map[string]any) {
		m["output_config"].(map[string]any)["format"].(map[string]any)["schema"] = s
	})
}

// D6: the mock refuses what the real API refuses, in the real error shape, so
// a request our client would get wrong in production fails in the tests too.
func TestRequestChecksMatchTheRealAPI(t *testing.T) {
	srv := newServer(t)
	for _, c := range []struct {
		name    string
		body    map[string]any
		headers map[string]string
		status  int
		errType string
	}{
		{"temperature", with(func(m map[string]any) { m["temperature"] = 0.2 }), nil, 400, "invalid_request_error"},
		{"top_p", with(func(m map[string]any) { m["top_p"] = 0.9 }), nil, 400, "invalid_request_error"},
		{"top_k", with(func(m map[string]any) { m["top_k"] = 5 }), nil, 400, "invalid_request_error"},
		{"prefill", with(func(m map[string]any) {
			m["messages"] = append(m["messages"].([]any), map[string]any{"role": "assistant", "content": "{"})
		}), nil, 400, "invalid_request_error"},
		{"forced tool_choice", with(func(m map[string]any) { m["tool_choice"] = map[string]any{"type": "any"} }), nil, 400, "invalid_request_error"},
		{"thinking disabled", with(func(m map[string]any) { m["thinking"] = map[string]any{"type": "disabled"} }), nil, 400, "invalid_request_error"},
		{"thinking budget", with(func(m map[string]any) {
			m["thinking"] = map[string]any{"type": "enabled", "budget_tokens": 2048}
		}), nil, 400, "invalid_request_error"},
		{"unsupported schema keyword", schemaWith(map[string]any{"type": "string", "minLength": 2}, nil), nil, 400, "invalid_request_error"},
		{"object without additionalProperties false", schemaWith(map[string]any{"type": "string"}, map[string]any{"additionalProperties": true}), nil, 400, "invalid_request_error"},
		{"anyOf next to type", schemaWith(map[string]any{"type": "string", "anyOf": []any{map[string]any{"type": "string"}}}, nil), nil, 400, "invalid_request_error"},
		{"fallbacks without beta", with(func(m map[string]any) { m["fallbacks"] = "default" }), nil, 400, "invalid_request_error"},
		{"unknown effort", with(func(m map[string]any) { m["output_config"].(map[string]any)["effort"] = "extreme" }), nil, 400, "invalid_request_error"},
		{"unknown top-level field", with(func(m map[string]any) { m["prompt"] = "x" }), nil, 400, "invalid_request_error"},
		{"no max_tokens", with(func(m map[string]any) { delete(m, "max_tokens") }), nil, 400, "invalid_request_error"},
		{"no anthropic-version", validBody(), map[string]string{"Anthropic-Version": ""}, 400, "invalid_request_error"},
		{"wrong key", validBody(), map[string]string{"Authorization": "Bearer not-the-mock-key"}, 401, "authentication_error"},
		{"no key", validBody(), map[string]string{"Authorization": ""}, 401, "authentication_error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := post(t, srv.URL, c.body, c.headers)
			e, _ := r.body["error"].(map[string]any)
			if r.status != c.status || r.body["type"] != "error" || e["type"] != c.errType || e["message"] == "" {
				t.Fatalf("status %d body %v, want %d %s", r.status, r.body, c.status, c.errType)
			}
			if r.header.Get("Request-Id") == "" {
				t.Error("no request-id header")
			}
		})
	}

	// The control: the valid request is answered.
	if r := post(t, srv.URL, validBody(), nil); r.status != 200 || r.body["type"] != "message" {
		t.Fatalf("valid request: %d %v", r.status, r.body)
	}
	// With the beta header, fallbacks are accepted.
	b := with(func(m map[string]any) { m["fallbacks"] = "default" })
	if r := post(t, srv.URL, b, map[string]string{"Anthropic-Beta": string(llm.FallbackBeta)}); r.status != 200 {
		t.Fatalf("fallbacks with beta: %d %v", r.status, r.body)
	}
}

// A typo in a [mock:...] directive is an error, not a silent "ok".
func TestUnknownScenarioIsRejected(t *testing.T) {
	srv := newServer(t)
	b := with(func(m map[string]any) {
		m["messages"].([]any)[0].(map[string]any)["content"] = []any{
			map[string]any{"type": "text", "text": `{"brief":"İstanbul'daki kullanıcılar [mock:no_such_scenario]"}`},
		}
	})
	r := post(t, srv.URL, b, nil)
	if e, _ := r.body["error"].(map[string]any); r.status != 400 || !strings.Contains(e["message"].(string), "no_such_scenario") {
		t.Fatalf("unknown scenario: %d %v", r.status, r.body)
	}
}
