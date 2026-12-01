package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"scc/internal/db"
)

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestLivenessAndNotFound(t *testing.T) {
	rec := httptest.NewRecorder()
	Liveness("api")(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("liveness = %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	NotFound(rec, httptest.NewRequest(http.MethodGet, "/api/nope", nil))
	var body ErrorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("404 body is not the JSON envelope: %v", err)
	}
	if rec.Code != http.StatusNotFound || body.Error.Code != "NOT_FOUND" {
		t.Fatalf("got %d %+v", rec.Code, body)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("content type %q", ct)
	}
}

func TestReadinessReportsFailingChecks(t *testing.T) {
	ok := func(context.Context) error { return nil }
	bad := func(context.Context) error { return errors.New("down") }

	rec := httptest.NewRecorder()
	Readiness("x", time.Second, map[string]Check{"a": ok}, quietLog())(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("all checks ok: got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	Readiness("x", time.Second, map[string]Check{"a": ok, "b": bad}, quietLog())(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("failing check: got %d", rec.Code)
	}
	if body := rec.Body.String(); !json.Valid([]byte(body)) || strings.Contains(body, "down") {
		t.Fatalf("readiness must answer JSON without error details: %s", body)
	}
}

// R23b: readiness turns 503 within 5 s when the database is unreachable,
// whether the connection is refused or the server never answers.
func TestReadinessFailsFastWithoutDatabase(t *testing.T) {
	hang, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer hang.Close()
	go func() {
		for {
			c, err := hang.Accept()
			if err != nil {
				return
			}
			defer c.Close() // accept and never answer
		}
	}()
	hangPort := hang.Addr().(*net.TCPAddr).Port

	for name, port := range map[string]int{"refused": 1, "hanging": hangPort} {
		t.Run(name, func(t *testing.T) {
			pool, err := db.NewPool(context.Background(), db.ConnInfo{Host: "127.0.0.1", Port: port, Database: "x", User: "x", Password: "x"}, 1)
			if err != nil {
				t.Fatal(err)
			}
			defer pool.Close()

			handler := Readiness("api", ReadyTimeout, map[string]Check{"database": pool.Ping}, quietLog())
			start := time.Now()
			rec := httptest.NewRecorder()
			handler(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if rec.Code != http.StatusServiceUnavailable {
				t.Fatalf("got %d, want 503", rec.Code)
			}
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Fatalf("readiness took %s, want <= 5s", elapsed)
			}
		})
	}
}

func TestServeDrainsInFlightRequests(t *testing.T) {
	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(300 * time.Millisecond) //nolint:forbidigo // a slow handler for the shutdown drain
		_, _ = io.WriteString(w, "done")
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, NewServer(handler), ln, quietLog(), 5*time.Second) }()

	type result struct {
		body string
		err  error
	}
	got := make(chan result, 1)
	go func() {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+ln.Addr().String(), nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			got <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		got <- result{body: string(b), err: err}
	}()

	<-started
	cancel() // SIGTERM while the request is in flight
	r := <-got
	if r.err != nil || r.body != "done" {
		t.Fatalf("in-flight request was not drained: %q, %v", r.body, r.err)
	}
	if err := <-served; err != nil {
		t.Fatalf("Serve: %v", err)
	}
}

// An open stream must not hold the drain for the whole grace period (otherwise
// Serve returns "context deadline exceeded" and the process exits 1).
func TestShutdownEndsOpenStreams(t *testing.T) {
	streaming := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := StreamContext(r)
		defer cancel()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush()
		close(streaming)
		<-ctx.Done()
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, NewServer(handler), ln, quietLog(), 5*time.Second) }()

	go func() {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://"+ln.Addr().String(), nil)
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
	}()
	<-streaming
	start := time.Now()
	cancel()
	if err := <-served; err != nil {
		t.Fatalf("Serve: %v", err)
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("shutdown took %v with an open stream", took)
	}
}
