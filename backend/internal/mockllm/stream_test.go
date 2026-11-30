package mockllm_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"scc/internal/content"
	"scc/internal/llm"
	"scc/internal/mockllm"
	"scc/internal/segment"
)

func contentBody(brief string, stream bool) map[string]any {
	user, _ := json.Marshal(map[string]any{
		"brief": brief, "audience": "city in [istanbul]", "channels": []string{"sms", "email"},
		"limits":     map[string]int{"sms_text": 160, "email_subject": 80, "email_body": 5000},
		"variables":  []map[string]any{{"name": "first_name", "max_length": 40}, {"name": "last_name", "max_length": 9}, {"name": "city", "max_length": 10}},
		"sms_footer": "",
	})
	return map[string]any{
		"model": "claude-opus-5-5", "max_tokens": 64000, "stream": stream,
		"system":        []any{map[string]any{"type": "text", "text": "system"}},
		"messages":      []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": string(user)}}}},
		"output_config": map[string]any{"effort": "low", "format": map[string]any{"type": "json_schema", "schema": content.APISchema()}},
	}
}

type event struct{ name, data string }

func streamPost(t *testing.T, body map[string]any) (int, http.Header, []event) {
	t.Helper()
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok", ChunkDelay: time.Millisecond,
	}))
	defer srv.Close()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/messages", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+llm.MockAPIKey)
	req.Header.Set("Anthropic-Version", "2023-06-01")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var events []event
	sc := bufio.NewScanner(res.Body)
	var cur event
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			cur.data = strings.TrimPrefix(line, "data: ")
		case line == "":
			if cur.name != "" {
				events = append(events, cur)
			}
			cur = event{}
		}
	}
	return res.StatusCode, res.Header, events
}

// D6, D21: the stream speaks the real wire format: message_start, an empty
// thinking block with its signature, text deltas, pings, message_delta with
// the stop reason, message_stop; the text adds up to a valid answer.
func TestStreamWireFormat(t *testing.T) {
	brief := "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
	status, header, events := streamPost(t, contentBody(brief, true))
	if status != 200 || !strings.HasPrefix(header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("status %d, content type %q", status, header.Get("Content-Type"))
	}
	if len(events) < 8 || events[0].name != "message_start" || events[len(events)-1].name != "message_stop" {
		t.Fatalf("events = %v", names(events))
	}
	var text strings.Builder
	deltas, pings, thinking, signature := 0, 0, false, false
	for _, e := range events {
		var m map[string]any
		_ = json.Unmarshal([]byte(e.data), &m)
		switch e.name {
		case "ping":
			pings++
		case "content_block_start":
			cb, _ := m["content_block"].(map[string]any)
			thinking = thinking || cb["type"] == "thinking"
		case "content_block_delta":
			d, _ := m["delta"].(map[string]any)
			switch d["type"] {
			case "text_delta":
				deltas++
				text.WriteString(d["text"].(string))
			case "signature_delta":
				signature = true
			}
		case "message_delta":
			d, _ := m["delta"].(map[string]any)
			if d["stop_reason"] != "end_turn" {
				t.Errorf("stop_reason = %v", d["stop_reason"])
			}
		}
	}
	if deltas < 5 || pings == 0 || !thinking || !signature {
		t.Fatalf("deltas %d, pings %d, thinking %v, signature %v", deltas, pings, thinking, signature)
	}
	if _, issues := content.Validate([]byte(text.String()), content.Env{SMS: content.Bounds{"first_name": 40}, Email: content.Bounds{"first_name": 40}}); len(issues) > 0 {
		t.Fatalf("the streamed answer is invalid: %+v\n%s", issues, text.String())
	}
}

func names(events []event) []string {
	out := make([]string, len(events))
	for i, e := range events {
		out[i] = e.name
	}
	return out
}

// The request rules apply to stream requests too, and an error before the
// stream is the plain JSON error.
func TestStreamRequestsAreChecked(t *testing.T) {
	b := contentBody("İstanbul'daki kullanıcılara %30 indirim", true)
	b["temperature"] = 0.3
	status, header, _ := streamPost(t, b)
	if status != 400 || !strings.HasPrefix(header.Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, content type %q", status, header.Get("Content-Type"))
	}
}

func answer(t *testing.T, brief string) content.Content {
	t.Helper()
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok"}))
	defer srv.Close()
	b, _ := json.Marshal(contentBody(brief, false))
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/messages", strings.NewReader(string(b)))
	req.Header.Set("Authorization", "Bearer "+llm.MockAPIKey)
	req.Header.Set("Anthropic-Version", "2023-06-01")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var msg struct {
		Content []struct{ Type, Text string }
	}
	_ = json.NewDecoder(res.Body).Decode(&msg)
	for _, c := range msg.Content {
		if c.Type == "text" {
			var out content.Content
			if err := json.Unmarshal([]byte(c.Text), &out); err != nil {
				t.Fatalf("not a content answer: %q", c.Text)
			}
			return out
		}
	}
	t.Fatalf("no text block (status %d)", res.StatusCode)
	return content.Content{}
}

// R29b, R7f, user request: the content brain uses the brief's discount and
// tone, fits the SMS into the worst case and invents nothing; the two R12
// scenarios put in a discount the brief lacks and a made-up link.
func TestContentBrain(t *testing.T) {
	bounds := content.Bounds{"first_name": 40, "last_name": 9, "city": 10}
	sample := "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."
	c := answer(t, sample)
	if !strings.Contains(c.SMSText, "%30") || !strings.Contains(c.SMSText, "{{first_name}}") {
		t.Errorf("sms = %q", c.SMSText)
	}
	if n := content.SMSWorstCase(c.SMSText, bounds, ""); n > content.SMSLimit {
		t.Errorf("sms worst case %d > 160: %q", n, c.SMSText)
	}
	if ws := content.Warnings(sample, nil, []string{"sms", "email"}, c); len(ws) != 0 {
		t.Errorf("the brain's answer warns: %+v", ws)
	}
	if !strings.Contains(c.EmailBody, "seni") {
		t.Errorf("samimi tone missing: %q", c.EmailBody)
	}
	formal := answer(t, "İzmir'deki kullanıcılara %20 indirim duyur. Resmi bir dil kullan.")
	if !strings.Contains(formal.EmailBody, "siz") || strings.Contains(formal.EmailBody, " seni ") {
		t.Errorf("resmi tone missing: %q", formal.EmailBody)
	}

	wrong := answer(t, sample+" [mock:wrong_discount]")
	if !strings.Contains(wrong.SMSText, "%50") || strings.Contains(wrong.SMSText, "%30") {
		t.Errorf("wrong_discount sms = %q", wrong.SMSText)
	}
	link := answer(t, sample+" [mock:invented_link]")
	if !strings.Contains(link.EmailBody, "https://") {
		t.Errorf("invented_link body = %q", link.EmailBody)
	}
}

// D21: the stream scenarios touch streamed calls only. The audience step is
// not streamed and must answer normally, or a brief with [mock:cut] could not
// reach the content step in the UI.
func TestStreamScenariosLeaveTheAudienceStepAlone(t *testing.T) {
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Scenario: "ok", SlowDelay: time.Minute,
	}))
	defer srv.Close()
	for _, sc := range []string{"stream_error", "stream_error_once", "cut", "slow_stream", "slow_thinking", "stall", "ping_gap"} {
		t.Run(sc, func(t *testing.T) {
			user, _ := json.Marshal(map[string]any{"brief": "İstanbul'daki kullanıcılar [mock:" + sc + "]"})
			b, _ := json.Marshal(map[string]any{
				"model": "claude-opus-5-5", "max_tokens": 16000,
				"system":        []any{map[string]any{"type": "text", "text": "system"}},
				"messages":      []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": string(user)}}}},
				"output_config": map[string]any{"effort": "low", "format": map[string]any{"type": "json_schema", "schema": segment.APISchema([]string{"istanbul"})}},
			})
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, srv.URL+"/v1/messages", strings.NewReader(string(b)))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+llm.MockAPIKey)
			req.Header.Set("Anthropic-Version", "2023-06-01")
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("no answer in 3 s: %v", err)
			}
			defer res.Body.Close()
			var msg struct {
				StopReason string `json:"stop_reason"`
				Content    []struct{ Type, Text string }
			}
			_ = json.NewDecoder(res.Body).Decode(&msg)
			if res.StatusCode != http.StatusOK || msg.StopReason != "end_turn" {
				t.Fatalf("status %d, stop %q", res.StatusCode, msg.StopReason)
			}
			var rule struct{ Status string }
			for _, c := range msg.Content {
				if c.Type == "text" {
					_ = json.Unmarshal([]byte(c.Text), &rule)
				}
			}
			if rule.Status != "ok" {
				t.Fatalf("not a normal rule: %+v", msg.Content)
			}
		})
	}
}
