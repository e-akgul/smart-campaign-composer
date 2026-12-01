// Package mockllm imitates the Anthropic Messages API on the wire (D6, D21):
// the request checks of the real API, its response, stream and error shapes,
// and small Turkish "brains" that turn a brief into a segment rule and into
// campaign texts. Scenarios make it fail in each documented way; a brief
// picks one with a [mock:<name>] directive, MOCK_LLM_SCENARIO sets the
// default.
package mockllm

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	mrand "math/rand/v2"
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
	// Final answers the API gives without a retry (R26d): 400, 402, 403, 404.
	"bad_request", "billing", "forbidden", "model_not_found",
	"slow", "uninterpretable",
	// Content (R12, R8c, R10b) and streams (R7d, R26a).
	"wrong_discount", "invented_link", "sms_too_long", "sms_too_long_once", "unknown_variable",
	"stream_error", "stream_error_once", "cut", "slow_stream", "slow_thinking", "stall", "ping_gap",
}

// Deps are the mock LLM's dependencies.
type Deps struct {
	Log *slog.Logger
	// Scenario is the default scenario (MOCK_LLM_SCENARIO).
	Scenario string
	// SlowDelay is how long the slow scenarios hold a request or a stream;
	// zero means two minutes.
	SlowDelay time.Duration
	// ChunkDelay is the pause between streamed chunks (MOCK_LLM_CHUNK_DELAY_MS).
	ChunkDelay time.Duration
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
func (m *mock) sighting(key [32]byte) int {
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

// envelope is the user message the backend sends: the brief and, for
// content, the limits it has to respect.
type envelope struct {
	Brief     string          `json:"brief"`
	Sets      []string        `json:"sets"`
	Repair    json.RawMessage `json:"repair"`
	SMSFooter string          `json:"sms_footer"`
	Variables []struct {
		Name      string `json:"name"`
		MaxLength int    `json:"max_length"`
	} `json:"variables"`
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
	stream, _ := doc["stream"].(bool)

	// The user message is the JSON envelope the backend sends; a plain
	// text message is treated as the brief.
	var env envelope
	if json.Unmarshal([]byte(req.userText), &env) != nil {
		env = envelope{Brief: req.userText}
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
	key := sha256.Sum256(body)
	n := m.sighting(key)
	m.d.Log.Info("mock-llm request", "scenario", scenario, "sighting", n, "repair", repair, "stream", stream)

	p := m.plan(req, env, scenario, n, repair, stream)
	if p.delay > 0 && !pause(r.Context(), p.delay) {
		return
	}
	if p.status != 0 {
		for k, v := range p.headers {
			w.Header().Set(k, v)
		}
		writeError(w, &apiError{status: p.status, errType: p.errType, message: p.message})
		return
	}
	if stream {
		m.stream(r.Context(), w, req, p, binary.BigEndian.Uint64(key[:8]))
		return
	}
	m.reply(w, req, p)
}

func pause(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// plan is what the mock answers: an HTTP error before any stream, or a
// message, and how a stream of it misbehaves.
type plan struct {
	status  int
	errType string
	message string
	headers map[string]string
	delay   time.Duration // before the answer (slow)

	model   string
	blocks  []block
	stop    string
	details map[string]any

	errorMid, cutMid bool          // an error event, or a cut, halfway
	firstDelay       time.Duration // before the first byte of the stream
	thinkDelay       time.Duration // silence after message_start
	stallAt, pingAt  int           // after this chunk: a silent gap, or a gap with pings
	gap              time.Duration
}

type block struct {
	fallback bool
	text     string
}

const brokenJSON = `{"status": "ok", "conditions": [`

func (p *plan) text(s string) { p.blocks = []block{{text: s}} }

func (p *plan) fail(status int, errType, message string) {
	p.status, p.errType, p.message = status, errType, message
}

// plan turns a scenario into an answer. first is the first call of a
// generation (an odd sighting that is no repair); a repair carries its own
// marker.
func (m *mock) plan(req *request, env envelope, scenario string, n int, repair, stream bool) plan {
	first := n%2 == 1 && !repair
	task := taskOf(req.schema)
	p := plan{model: req.model, stop: "end_turn"}
	good := func() string { return m.output(req, env, scenario, task, false) }
	p.text(good())

	refuse := func() {
		p.stop = "refusal"
		p.details = map[string]any{"type": "refusal", "category": "general_harms", "explanation": "The request was declined (mock)."}
		partial := []rune(good())
		cut := string(partial[:len(partial)*2/5])
		switch {
		case req.fallbacks: // the fallback model declined too
			p.model = FallbackModel
			p.blocks = []block{{text: cut}, {fallback: true}}
		case stream:
			p.blocks = []block{{text: cut}}
		default:
			p.blocks = nil
		}
	}

	switch scenario {
	case "invalid_json":
		p.text(brokenJSON)
	case "invalid_json_once":
		if !repair {
			p.text(brokenJSON)
		}
	case "markdown_fence":
		p.text("```json\n" + good() + "\n```")
	case "extra_text":
		p.text(good() + "\nUmarım işinize yarar.")
	case "empty":
		p.blocks = nil
	case "schema_violation":
		extra := `"sql":"SELECT * FROM users"`
		if task == taskContent {
			extra = `"html":"<b>indirim</b>"`
		}
		p.text(strings.TrimSuffix(good(), "}") + "," + extra + "}")
	case "empty_rule":
		if task == taskContent {
			p.text(`{"sms_text":"","email_subject":"","email_body":""}`)
		} else {
			p.text(`{"status":"ok","reason":"","conditions":[],"unmapped":[],"channel_hint":"none"}`)
		}
	case "sms_too_long_once":
		if !repair {
			p.text(m.output(req, env, "sms_too_long", task, false))
		}
	case "sql_injection":
		p.text(m.output(req, env, scenario, task, true))
	case "sql_injection_once":
		p.text(m.output(req, env, scenario, task, !repair))
	case "max_tokens":
		// A complete-looking answer, but cut: it must still not be used.
		p.stop = "max_tokens"
	case "refusal":
		refuse()
	case "fallback":
		if !req.fallbacks {
			refuse()
			break
		}
		p.model = FallbackModel
		text := []rune(good())
		if stream { // the fallback model continues the text after the hand-over
			half := len(text) / 2
			p.blocks = []block{{text: string(text[:half])}, {fallback: true}, {text: string(text[half:])}}
		} else {
			p.blocks = []block{{fallback: true}, {text: string(text)}}
		}
	case "rate_limited":
		p.fail(429, "rate_limit_error", "rate limited (mock)")
		p.headers = map[string]string{"Retry-After": "1"}
	case "rate_limited_once":
		if first {
			p.fail(429, "rate_limit_error", "rate limited (mock)")
			p.headers = map[string]string{"Retry-After": "1"}
		}
	case "rate_limited_long":
		// A wait longer than any step, as an HTTP date: the step must end
		// instead of retrying early (D20).
		p.fail(429, "rate_limit_error", "rate limited for two minutes (mock)")
		p.headers = map[string]string{"Retry-After": time.Now().Add(2 * time.Minute).UTC().Format(http.TimeFormat)}
	case "overloaded":
		p.fail(529, "overloaded_error", "overloaded (mock)")
	case "bad_request":
		p.fail(400, "invalid_request_error", "messages: the request is invalid (mock)")
	case "billing":
		p.fail(402, "billing_error", "your credit balance is too low (mock)")
	case "forbidden":
		p.fail(403, "permission_error", "your API key does not have permission (mock)")
	case "model_not_found":
		p.fail(404, "not_found_error", "model: not found (mock)")
	case "server_error":
		p.fail(500, "api_error", "internal server error (mock)")
	case "flaky":
		// Odd sightings overload, even ones answer broken JSON: retries and
		// repairs alternate until the call budget ends (D6).
		if n%2 == 1 {
			p.fail(529, "overloaded_error", "overloaded (mock)")
		} else {
			p.text(brokenJSON)
		}
	case "slow":
		p.delay = m.d.SlowDelay
	// The stream scenarios touch streamed calls only: the audience step is
	// not streamed and answers normally, so the scenario shows in the content
	// step of the UI.
	case "stream_error", "stream_error_once":
		if stream && (scenario == "stream_error" || first) {
			p.errorMid = true
		}
	case "cut":
		if stream {
			p.cutMid = true
		}
	case "slow_stream":
		if stream {
			p.firstDelay = m.d.SlowDelay
		}
	case "slow_thinking":
		if stream {
			p.thinkDelay = m.d.SlowDelay
		}
	case "stall":
		p.stallAt, p.gap = 3, m.d.SlowDelay
	case "ping_gap":
		p.pingAt, p.gap = 3, m.d.SlowDelay
	}
	return p
}

// output is the brain's answer for the request's task; inject replaces the
// first city value of a segment rule with SQL.
func (m *mock) output(req *request, env envelope, scenario, task string, inject bool) string {
	var v any
	switch task {
	case taskSegment:
		r := segmentRule(env.Brief, cityCodes(req.schema))
		if scenario == "uninterpretable" {
			r = rule{Status: "uninterpretable", Reason: uninterpretableReason, Conditions: []condition{}, Unmapped: []string{}, ChannelHint: "none"}
		}
		if inject {
			r.Status, r.Reason = "ok", ""
			if len(r.Conditions) > 0 && r.Conditions[0].Field == "city" {
				r.Conditions[0].Values = []string{InjectedCity}
			} else {
				r.Conditions = append([]condition{{Field: "city", Op: "in", Values: []string{InjectedCity}}}, r.Conditions...)
			}
		}
		v = r
	case taskContent:
		v = contentDoc(env, scenario)
	default:
		return "{}"
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return strings.TrimSpace(b.String())
}

func thinkingBlock() map[string]any {
	return map[string]any{"type": "thinking", "thinking": "", "signature": "bW9jay1zaWduYXR1cmU="}
}

func fallbackBlock(from string) map[string]any {
	return map[string]any{
		"type":    "fallback",
		"from":    map[string]any{"model": from},
		"to":      map[string]any{"model": FallbackModel},
		"trigger": map[string]any{"type": "refusal", "category": "general_harms"},
	}
}

func messageID() string {
	id := make([]byte, 12)
	_, _ = rand.Read(id)
	return "msg_mock_" + hex.EncodeToString(id)
}

func tokens(s string) int { return len(s)/4 + 1 }

// reply writes a Messages API response. An empty thinking block comes first,
// as on claude-opus-5-5, whose thinking is adaptive and not displayed.
func (m *mock) reply(w http.ResponseWriter, req *request, p plan) {
	content := []any{thinkingBlock()}
	out := 0
	for _, b := range p.blocks {
		if b.fallback {
			content = append(content, fallbackBlock(req.model))
			continue
		}
		content = append(content, map[string]any{"type": "text", "text": b.text})
		out += tokens(b.text)
	}
	var details any
	if p.details != nil {
		details = p.details
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"id":            messageID(),
		"type":          "message",
		"role":          "assistant",
		"model":         p.model,
		"content":       content,
		"stop_reason":   p.stop,
		"stop_sequence": nil,
		"stop_details":  details,
		"usage":         map[string]any{"input_tokens": tokens(req.userText), "output_tokens": out},
	})
}

// chunks cuts a text at random code point boundaries, 1 to 12 at a time,
// so JSON escapes are split too.
func chunks(s string, rng *mrand.Rand) []string {
	runes := []rune(s)
	var out []string
	for len(runes) > 0 {
		n := min(1+rng.IntN(12), len(runes))
		out = append(out, string(runes[:n]))
		runes = runes[n:]
	}
	return out
}

// stream writes the answer as the real API streams it: message_start, an
// empty thinking block with its signature, text deltas with pings between
// them, message_delta with the stop reason, message_stop.
func (m *mock) stream(ctx context.Context, w http.ResponseWriter, req *request, p plan, seed uint64) {
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	rc := http.NewResponseController(w)
	send := func(event string, data map[string]any) bool {
		data["type"] = event
		b, _ := json.Marshal(data)
		if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	ping := func() bool { return send("ping", map[string]any{}) }

	if p.firstDelay > 0 && !pause(ctx, p.firstDelay) {
		return
	}
	if !send("message_start", map[string]any{"message": map[string]any{
		"id": messageID(), "type": "message", "role": "assistant", "model": req.model, "content": []any{},
		"stop_reason": nil, "stop_sequence": nil, "usage": map[string]any{"input_tokens": tokens(req.userText), "output_tokens": 1},
	}}) || !ping() {
		return
	}
	if p.thinkDelay > 0 && !pause(ctx, p.thinkDelay) {
		return
	}
	send("content_block_start", map[string]any{"index": 0, "content_block": map[string]any{"type": "thinking", "thinking": "", "signature": ""}})
	send("content_block_delta", map[string]any{"index": 0, "delta": map[string]any{"type": "signature_delta", "signature": "bW9jay1zaWduYXR1cmU="}})
	send("content_block_stop", map[string]any{"index": 0})

	rng := mrand.New(mrand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	pieces := make([][]string, len(p.blocks))
	total := 0
	for i, b := range p.blocks {
		if !b.fallback {
			pieces[i] = chunks(b.text, rng)
			total += len(pieces[i])
		}
	}
	mid := max(1, total/2)
	k, out := 0, 0
	for i, b := range p.blocks {
		index := i + 1
		if b.fallback {
			fb := fallbackBlock(req.model)
			delete(fb, "type")
			send("content_block_start", map[string]any{"index": index, "content_block": map[string]any{
				"type": "fallback", "from": fb["from"], "to": fb["to"], "trigger": fb["trigger"],
			}})
			send("content_block_stop", map[string]any{"index": index})
			continue
		}
		send("content_block_start", map[string]any{"index": index, "content_block": map[string]any{"type": "text", "text": ""}})
		for _, piece := range pieces[i] {
			k++
			if m.d.ChunkDelay > 0 && !pause(ctx, m.d.ChunkDelay) {
				return
			}
			if p.errorMid && k == mid {
				send("error", map[string]any{"error": map[string]any{"type": "overloaded_error", "message": "overloaded (mock)"}})
				return
			}
			if p.cutMid && k == mid {
				return // the connection ends without message_stop
			}
			if !send("content_block_delta", map[string]any{"index": index, "delta": map[string]any{"type": "text_delta", "text": piece}}) {
				return
			}
			out += tokens(piece)
			if k%5 == 0 && !ping() {
				return
			}
			switch k {
			case p.stallAt:
				if !pause(ctx, p.gap) {
					return
				}
			case p.pingAt:
				step := max(p.gap/10, time.Millisecond)
				for waited := time.Duration(0); waited < p.gap; waited += step {
					if !pause(ctx, step) || !ping() {
						return
					}
				}
			}
		}
		send("content_block_stop", map[string]any{"index": index})
	}
	var details any
	if p.details != nil {
		details = p.details
	}
	send("message_delta", map[string]any{
		"delta": map[string]any{"stop_reason": p.stop, "stop_sequence": nil, "stop_details": details},
		"usage": map[string]any{"output_tokens": out},
	})
	send("message_stop", map[string]any{})
}

// Tasks, told apart by the response schema.
const (
	taskSegment = "segment"
	taskContent = "content"
)

func taskOf(schema map[string]any) string {
	switch {
	case schema == nil:
		return ""
	case prop(schema, "conditions") != nil:
		return taskSegment
	case prop(schema, "sms_text") != nil:
		return taskContent
	}
	return ""
}
