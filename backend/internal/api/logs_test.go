package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// syncBuffer collects log lines from concurrent handlers.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) lines(t *testing.T) []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(s.b.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", l)
		}
		out = append(out, m)
	}
	return out
}

// R38a, R38b: every line the api writes while serving a request is JSON and
// carries the request id: nginx's X-Request-ID when it is well formed, a
// new one otherwise; errors and streams included.
func TestEveryRequestLogLineCarriesTheRequestID(t *testing.T) {
	d := testdb.Seeded(t)
	buf := &syncBuffer{}
	s := startWith(t, d, testkit.Options{Log: slog.New(slog.NewJSONHandler(buf, nil))})

	const given = "nginx-0123456789abcdef"
	req, _ := http.NewRequest("GET", s.base+"/api/meta", nil)
	req.Header.Set("X-Request-ID", given)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.Header.Get("X-Request-ID") != given {
		t.Fatalf("echoed request id %q", res.Header.Get("X-Request-ID"))
	}
	id := s.create(sampleBrief).body["id"].(string)
	s.do("GET", "/api/campaigns/00000000-0000-4000-8000-000000000000", "", nil)                // 404
	s.do("PATCH", "/api/campaigns/"+id, `{"brief":"x"}`, map[string]string{"If-Match": `"9"`}) // 409
	s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})  // LLM
	if r, _ := s.streamContent(id, `"2"`); r.status != 200 {                                   // SSE
		t.Fatalf("content: %d %s", r.status, r.raw)
	}

	lines := buf.lines(t)
	if len(lines) < 6 {
		t.Fatalf("only %d log lines", len(lines))
	}
	sawGiven := false
	for _, l := range lines {
		rid, _ := l["request_id"].(string)
		if rid == "" {
			t.Errorf("line without request_id: %v", l)
		}
		if rid == given {
			sawGiven = true
		}
	}
	if !sawGiven {
		t.Error("the X-Request-ID from nginx was not used")
	}
}

// R28d, R26d: with a key the provider refuses (401), the key appears in no
// log line, no error response and no call record.
func TestTheAPIKeyNeverLeaves(t *testing.T) {
	d := testdb.Seeded(t)
	key := "sk-" + "ant-" + strings.Repeat("q7", 20) // fake, built at runtime
	buf := &syncBuffer{}
	s := startWith(t, d, testkit.Options{APIKey: key, Log: slog.New(slog.NewJSONHandler(buf, nil))})
	id := s.create(sampleBrief).body["id"].(string)
	r := s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"1"`})
	if r.status == 200 || r.code() != "LLM_AUTH_FAILED" {
		t.Fatalf("segment with a refused key: %d %s", r.status, r.raw)
	}
	if strings.Contains(r.raw, key) || strings.Contains(fmt.Sprint(r.header), key) {
		t.Fatal("the key is in the error response")
	}
	buf.mu.Lock()
	logged := buf.b.String()
	buf.mu.Unlock()
	if strings.Contains(logged, key) || strings.Contains(logged, key[len(key)-12:]) {
		t.Fatal("the key is in the logs")
	}
	var leaked int
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM llm_calls
		WHERE strpos(coalesce(raw_output, '') || coalesce(error_code, '') || coalesce(validation_errors::text, ''), $1) > 0`, key).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatalf("the key is in %d call records", leaked)
	}
}
