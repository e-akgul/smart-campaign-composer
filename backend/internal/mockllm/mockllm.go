// Package mockllm imitates the Anthropic Messages API on the wire (D6, D21):
// the request checks of the real API, its response and error shapes, and a
// small Turkish "brain" that turns a brief into a segment rule. Scenarios
// make it fail in each documented way; a brief picks one with a
// [mock:<name>] directive, MOCK_LLM_SCENARIO sets the default.
package mockllm

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"scc/internal/httpx"
	"scc/internal/llm"
)

// FallbackModel is the model the mock names when it imitates the server-side
// refusal fallback.
const FallbackModel = "claude-mock-fallback"

// InjectedCity is the city value of the sql_injection scenarios.
const InjectedCity = "İstanbul'; DROP TABLE users;--"

// Scenarios are the selectable behaviours. A "_once" scenario breaks the first
// call of every generation; its repair or retry succeeds, so the demo shows
// the recovery each time the same brief is generated again.
var Scenarios = []string{
	"ok",
	"invalid_json", "invalid_json_once",
	"markdown_fence", "extra_text", "empty", "schema_violation", "empty_rule",
	"sql_injection", "sql_injection_once",
	"max_tokens", "refusal", "fallback",
	"rate_limited", "rate_limited_once", "rate_limited_long", "overloaded", "server_error", "flaky",
	"slow", "uninterpretable",
}

// Deps are the mock LLM's dependencies.
type Deps struct {
	Log *slog.Logger
	// Scenario is the default scenario (MOCK_LLM_SCENARIO).
	Scenario string
	// SlowDelay is how long the slow scenario holds a request; zero means
	// two minutes.
	SlowDelay time.Duration
	// OnRequest, when set, receives the body of every authenticated
	// /v1/messages request before it is answered (tests: golden request,
	// R30d).
	OnRequest func(body []byte)
}

// maxBody bounds a request body.
const maxBody = 1 << 20

// maxSeen bounds the request memory of the "_once" scenarios.
const maxSeen = 10000

type mock struct {
	d    Deps
	mu   sync.Mutex
	seen map[[32]byte]int
}

// NewHandler returns the mock LLM's HTTP handler.
func NewHandler(d Deps) http.Handler {
	if d.Scenario == "" {
		d.Scenario = "ok"
	}
	if d.Log == nil {
		d.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if d.SlowDelay == 0 {
		d.SlowDelay = 2 * time.Minute
	}
	m := &mock{d: d, seen: map[[32]byte]int{}}
	mux := http.NewServeMux()
	live := httpx.Liveness("mock-llm")
	mux.HandleFunc("GET /healthz", live)
	mux.HandleFunc("GET /readyz", live)
	mux.HandleFunc("POST /v1/messages", m.messages)
	return mux
}

// sighting counts how often this exact body arrived (1 for the first time).
func (m *mock) sighting(body []byte) int {
	key := sha256.Sum256(body)
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.seen) >= maxSeen {
		clear(m.seen)
	}
	m.seen[key]++
	return m.seen[key]
}

func requestID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "req_mock_" + hex.EncodeToString(b)
}

func writeError(w http.ResponseWriter, e *apiError) {
	httpx.WriteJSON(w, e.status, map[string]any{
		"type":       "error",
		"error":      map[string]any{"type": e.errType, "message": e.message},
		"request_id": w.Header().Get("Request-Id"),
	})
}

// authorized accepts only the fixed mock key, as a Bearer token or x-api-key.
func authorized(r *http.Request) bool {
	if k := r.Header.Get("X-Api-Key"); k != "" {
		return k == llm.MockAPIKey
	}
	return r.Header.Get("Authorization") == "Bearer "+llm.MockAPIKey
}

func (m *mock) messages(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Request-Id", requestID())
	if !authorized(r) {
		writeError(w, &apiError{status: 401, errType: "authentication_error", message: "invalid x-api-key"})
		return
	}
	if r.Header.Get("Anthropic-Version") == "" {
		writeError(w, badRequest("anthropic-version: header is required"))
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if err != nil {
		writeError(w, &apiError{status: 413, errType: "request_too_large", message: "request body too large"})
		return
	}
	if m.d.OnRequest != nil {
		m.d.OnRequest(body)
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var doc map[string]any
	if err := dec.Decode(&doc); err != nil {
		writeError(w, badRequest("the request body is not valid JSON"))
		return
	}
	req, apiErr := check(doc, r.Header.Get("Anthropic-Beta"))
	if apiErr != nil {
		writeError(w, apiErr)
		return
	}

	// The user message is the JSON envelope the backend sends; a plain
	// text message is treated as the brief.
	var env struct {
		Brief  string          `json:"brief"`
		Repair json.RawMessage `json:"repair"`
	}
	if json.Unmarshal([]byte(req.userText), &env) != nil {
		env.Brief = req.userText
	}
	scenario := m.d.Scenario
	if mm := directive.FindStringSubmatch(env.Brief); mm != nil {
		scenario = mm[1]
	}
	if !slices.Contains(Scenarios, scenario) {
		writeError(w, badRequest("mock-llm: unknown scenario %q; known: %s", scenario, strings.Join(Scenarios, ", ")))
		return
	}
	repair := len(env.Repair) > 0 && string(env.Repair) != "null"
	n := m.sighting(body)
	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair)
	m.answer(r.Context(), w, req, scenario, env.Brief, n, repair)
}

// answer plays a scenario. A repair carries its own marker, so the repair
// scenarios break every call that is not a repair. A retry repeats the same
// body, so rate_limited_once breaks every odd sighting of a body: the first
// call of each generation, not its retry.
func (m *mock) answer(ctx context.Context, w http.ResponseWriter, req *request, scenario, brief string, n int, repair bool) {
	firstCall := n%2 == 1 && !repair
	good := func() string { return m.output(req, brief, false) }
	switch scenario {
	case "invalid_json":
		m.text(w, req, `{"status": "ok", "conditions": [`, "end_turn")
	case "invalid_json_once":
		if !repair {
			m.text(w, req, `{"status": "ok", "conditions": [`, "end_turn")
			return
		}
		m.text(w, req, good(), "end_turn")
	case "markdown_fence":
		m.text(w, req, "```json\n"+good()+"\n```", "end_turn")
	case "extra_text":
		m.text(w, req, good()+"\nUmarım işinize yarar.", "end_turn")
	case "empty":
		m.reply(w, req, req.model, []any{}, "end_turn", nil)
	case "schema_violation":
		out := strings.TrimSuffix(good(), "}") + `,"sql":"SELECT * FROM users"}`
		m.text(w, req, out, "end_turn")
	case "empty_rule":
		m.text(w, req, `{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`, "end_turn")
	case "sql_injection":
		m.text(w, req, m.output(req, brief, true), "end_turn")
	case "sql_injection_once":
		m.text(w, req, m.output(req, brief, !repair), "end_turn")
	case "max_tokens":
		// A complete-looking answer, but cut: it must still not be used.
		m.text(w, req, good(), "max_tokens")
	case "refusal":
		m.refuse(w, req)
	case "fallback":
		if !req.fallbacks {
			m.refuse(w, req)
			return
		}
		m.reply(w, req, FallbackModel, []any{
			fallbackBlock(req.model),
			map[string]any{"type": "text", "text": good()},
		}, "end_turn", nil)
	case "rate_limited":
		m.fail(w, 429, "rate_limit_error", "rate limited (mock)")
	case "rate_limited_once":
		if firstCall {
			m.fail(w, 429, "rate_limit_error", "rate limited (mock)")
			return
		}
		m.text(w, req, good(), "end_turn")
	case "rate_limited_long":
		// A wait longer than any step, as an HTTP date: the step must end
		// instead of retrying early (D20).
		w.Header().Set("Retry-After", time.Now().Add(2*time.Minute).UTC().Format(http.TimeFormat))
		writeError(w, &apiError{status: 429, errType: "rate_limit_error", message: "rate limited for two minutes (mock)"})
	case "overloaded":
		m.fail(w, 529, "overloaded_error", "overloaded (mock)")
	case "server_error":
		m.fail(w, 500, "api_error", "internal server error (mock)")
	case "flaky":
		// Odd sightings overload, even ones answer broken JSON: retries and
		// repairs alternate until the call budget ends (D6).
		if n%2 == 1 {
			m.fail(w, 529, "overloaded_error", "overloaded (mock)")
			return
		}
		m.text(w, req, `{"status": "ok", "conditions": [`, "end_turn")
	case "slow":
		t := time.NewTimer(m.d.SlowDelay)
		defer t.Stop()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		m.text(w, req, good(), "end_turn")
	case "uninterpretable":
		r := rule{Status: "uninterpretable", Reason: uninterpretableReason, Conditions: []condition{}, Unmapped: []string{}, ChannelHint: "none"}
		b, _ := json.Marshal(r)
		m.text(w, req, string(b), "end_turn")
	default: // ok
		m.text(w, req, good(), "end_turn")
	}
}

// output is the brain's answer for the request's task; inject replaces the
// first city value with SQL (or adds a city condition carrying it).
func (m *mock) output(req *request, brief string, inject bool) string {
	if req.schema == nil || prop(req.schema, "conditions") == nil {
		return "{}"
	}
	r := segmentRule(brief, cityCodes(req.schema))
	if inject {
		r.Status, r.Reason = "ok", ""
		if len(r.Conditions) > 0 && r.Conditions[0].Field == "city" {
			r.Conditions[0].Values = []string{InjectedCity}
		} else {
			r.Conditions = append([]condition{{Field: "city", Op: "in", Values: []string{InjectedCity}}}, r.Conditions...)
		}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(r)
	return strings.TrimSpace(b.String())
}

func (m *mock) text(w http.ResponseWriter, req *request, text, stop string) {
	m.reply(w, req, req.model, []any{map[string]any{"type": "text", "text": text}}, stop, nil)
}

func (m *mock) refuse(w http.ResponseWriter, req *request) {
	content, model := []any{}, req.model
	if req.fallbacks {
		// The fallback model declined too.
		content, model = []any{fallbackBlock(req.model)}, FallbackModel
	}
	m.reply(w, req, model, content, "refusal", map[string]any{
		"type": "refusal", "category": "general_harms", "explanation": "The request was declined (mock).",
	})
}

func fallbackBlock(from string) map[string]any {
	return map[string]any{
		"type":    "fallback",
		"from":    map[string]any{"model": from},
		"to":      map[string]any{"model": FallbackModel},
		"trigger": map[string]any{"type": "refusal", "category": "general_harms"},
	}
}

func (m *mock) fail(w http.ResponseWriter, status int, errType, message string) {
	if status == 429 {
		w.Header().Set("Retry-After", "1")
	}
	writeError(w, &apiError{status: status, errType: errType, message: message})
}

// reply writes a Messages API response. An empty thinking block comes first,
// as on claude-opus-5-5, whose thinking is adaptive and not displayed.
func (m *mock) reply(w http.ResponseWriter, req *request, model string, content []any, stop string, details map[string]any) {
	blocks := append([]any{map[string]any{"type": "thinking", "thinking": "", "signature": "bW9jay1zaWduYXR1cmU="}}, content...)
	out := 0
	for _, c := range content {
		if cm, ok := c.(map[string]any); ok {
			if s, ok := cm["text"].(string); ok {
				out += len(s)/4 + 1
			}
		}
	}
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	var stopDetails any
	if details != nil {
		stopDetails = details
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id":            "msg_mock_" + hex.EncodeToString(id),
		"type":          "message",
		"role":          "assistant",
		"model":         model,
		"content":       blocks,
		"stop_reason":   stop,
		"stop_sequence": nil,
		"stop_details":  stopDetails,
		"usage":         map[string]any{"input_tokens": len(req.userText)/4 + 1, "output_tokens": out},
	})
}
