package llm_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"scc/internal/llm"
)

// fakeValue builds a credential-looking value at runtime, so no secret-like
// literal lands in the repository.
func fakeValue(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

type recorded struct {
	path    string
	query   string
	headers http.Header
	body    map[string]any
}

type wire struct {
	mu       sync.Mutex
	requests []recorded
	status   int
	reply    string
}

func (w *wire) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	w.mu.Lock()
	w.requests = append(w.requests, recorded{path: r.URL.Path, query: r.URL.RawQuery, headers: r.Header.Clone(), body: body})
	status, reply := w.status, w.reply
	w.mu.Unlock()
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(status)
	_, _ = io.WriteString(rw, reply)
}

const okMessage = `{"id":"msg_test","type":"message","role":"assistant","model":"claude-opus-5-5",
	"content":[{"type":"text","text":"{\"ok\":true}"}],"stop_reason":"end_turn","stop_sequence":null,
	"usage":{"input_tokens":12,"output_tokens":4}}`

func call(fallback bool) llm.Call {
	return llm.Call{
		Model:     "claude-opus-5-5",
		Effort:    "low",
		MaxTokens: 16000,
		System:    "system prompt",
		User:      `{"brief":"x"}`,
		Schema: map[string]any{
			"type":                 "object",
			"properties":           map[string]any{"ok": map[string]any{"type": "boolean"}},
			"required":             []string{"ok"},
			"additionalProperties": false,
		},
		Fallback: fallback,
	}
}

// E1 (phase 4 plan): the request the SDK puts on the wire is the documented
// shape, ambient ANTHROPIC_* variables change nothing, and SDK retries are
// off.
func TestClientWireContract(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", fakeValue("ambient-key-"))
	t.Setenv("ANTHROPIC_AUTH_TOKEN", fakeValue("ambient-token-"))
	t.Setenv("ANTHROPIC_BASE_URL", "http://127.0.0.1:1")
	t.Setenv("ANTHROPIC_CUSTOM_HEADERS", "X-Ambient: leaked")

	w := &wire{status: http.StatusOK, reply: okMessage}
	srv := httptest.NewServer(w)
	defer srv.Close()
	client := llm.NewClient(llm.ClientConfig{BaseURL: srv.URL, APIKey: llm.MockAPIKey})

	msg, err := client.Beta.Messages.New(context.Background(), call(true).Params())
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	if len(msg.Content) != 1 || msg.Content[0].Text != `{"ok":true}` {
		t.Fatalf("unexpected content: %+v", msg.Content)
	}

	if len(w.requests) != 1 {
		t.Fatalf("requests = %d, want 1", len(w.requests))
	}
	got := w.requests[0]
	if got.path != "/v1/messages" {
		t.Errorf("path = %q", got.path)
	}
	if a := got.headers.Get("Authorization"); a != "Bearer "+llm.MockAPIKey {
		t.Errorf("authorization is not the configured key (an ambient credential won?)")
	}
	if got.headers.Get("X-Api-Key") != "" || got.headers.Get("X-Ambient") != "" {
		t.Errorf("an ambient header leaked into the request")
	}
	if v := got.headers.Get("Anthropic-Version"); v == "" {
		t.Error("anthropic-version header missing")
	}
	if b := got.headers.Get("Anthropic-Beta"); !strings.Contains(b, string(llm.FallbackBeta)) {
		t.Errorf("anthropic-beta = %q, want the fallback beta", b)
	}

	body := got.body
	if body["model"] != "claude-opus-5-5" || body["max_tokens"] != float64(16000) {
		t.Errorf("model/max_tokens: %v %v", body["model"], body["max_tokens"])
	}
	for _, forbidden := range []string{"temperature", "top_p", "top_k", "thinking", "tool_choice"} {
		if _, ok := body[forbidden]; ok {
			t.Errorf("request carries %q, which current models reject", forbidden)
		}
	}
	oc, _ := body["output_config"].(map[string]any)
	format, _ := oc["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil || oc["effort"] != "low" {
		t.Errorf("output_config = %v", oc)
	}
	if body["fallbacks"] != "default" {
		t.Errorf("fallbacks = %v, want \"default\"", body["fallbacks"])
	}
	msgs, _ := body["messages"].([]any)
	if len(msgs) != 1 || msgs[0].(map[string]any)["role"] != "user" {
		t.Errorf("messages = %v; the last message must be the user's (no prefill)", msgs)
	}
}

func TestFallbackCanBeTurnedOff(t *testing.T) {
	w := &wire{status: http.StatusOK, reply: okMessage}
	srv := httptest.NewServer(w)
	defer srv.Close()
	client := llm.NewClient(llm.ClientConfig{BaseURL: srv.URL, APIKey: llm.MockAPIKey})
	if _, err := client.Beta.Messages.New(context.Background(), call(false).Params()); err != nil {
		t.Fatal(err)
	}
	got := w.requests[0]
	if _, ok := got.body["fallbacks"]; ok {
		t.Error("fallbacks sent although disabled")
	}
	if b := got.headers.Get("Anthropic-Beta"); strings.Contains(b, string(llm.FallbackBeta)) {
		t.Errorf("fallback beta sent although disabled: %q", b)
	}
}

// D6: the SDK must not retry on its own; our loop owns retries and records
// each attempt.
func TestSDKRetriesAreOff(t *testing.T) {
	w := &wire{status: 529, reply: `{"type":"error","error":{"type":"overloaded_error","message":"overloaded"}}`}
	srv := httptest.NewServer(w)
	defer srv.Close()
	client := llm.NewClient(llm.ClientConfig{BaseURL: srv.URL, APIKey: llm.MockAPIKey})
	if _, err := client.Beta.Messages.New(context.Background(), call(true).Params()); err == nil {
		t.Fatal("expected an error for 529")
	}
	if len(w.requests) != 1 {
		t.Fatalf("requests = %d, want exactly 1 (SDK retries must be off)", len(w.requests))
	}
}
