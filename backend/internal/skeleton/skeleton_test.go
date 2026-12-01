package skeleton_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"scc/internal/api"
	"scc/internal/db"
	"scc/internal/mockllm"
	"scc/internal/mockprovider"
	"scc/internal/testdb"
	"scc/internal/worker"
)

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func get(t *testing.T, srv *httptest.Server, path string) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("%s: body is not JSON: %v", path, err)
	}
	return resp.StatusCode, body
}

func TestSkeletonServices(t *testing.T) {
	d := testdb.New(t)
	log := quiet()

	services := map[string]http.Handler{
		"api":           api.NewHandler(api.Deps{Log: log, DB: d.App}),
		"worker":        worker.NewHandler(worker.Deps{Log: log, DB: d.App}),
		"mock-provider": mockprovider.NewHandler(mockprovider.Deps{Log: log, DB: d.Mock}),
		"mock-llm":      mockllm.NewHandler(mockllm.Deps{Log: log}),
	}
	for name, h := range services {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(h)
			defer srv.Close()
			for _, path := range []string{"/healthz", "/readyz"} {
				if code, body := get(t, srv, path); code != http.StatusOK || body["status"] != "ok" {
					t.Errorf("%s %s = %d %v", name, path, code, body)
				}
			}
		})
	}
}

func TestUnknownAPIRouteIsJSON404(t *testing.T) {
	d := testdb.New(t)
	srv := httptest.NewServer(api.NewHandler(api.Deps{Log: quiet(), DB: d.App}))
	defer srv.Close()

	code, body := get(t, srv, "/api/__unknown__")
	errBody, _ := body["error"].(map[string]any)
	if code != http.StatusNotFound || errBody["code"] != "NOT_FOUND" {
		t.Fatalf("got %d %v", code, body)
	}
}

// The mock provider's readiness proves it can use its own schema: with the
// application role (no USAGE on mock_provider) it must report unavailable.
func TestMockProviderReadinessNeedsItsSchema(t *testing.T) {
	d := testdb.New(t)
	srv := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: quiet(), DB: d.App}))
	defer srv.Close()

	code, body := get(t, srv, "/readyz")
	checks, _ := body["checks"].(map[string]any)
	if code != http.StatusServiceUnavailable || checks["schema"] != "fail" {
		t.Fatalf("got %d %v", code, body)
	}
}

// R23b: in one process with one pool, readiness reports a lost database within
// 5 s and recovers on its own when the database is back.
func TestReadinessFollowsTheDatabase(t *testing.T) {
	d := testdb.New(t)
	proxy := newDBProxy(t, net.JoinHostPort(d.AppInfo.Host, strconv.Itoa(d.AppInfo.Port)))
	pool, err := db.NewPool(context.Background(), proxy.info(d.AppInfo), 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	srv := httptest.NewServer(api.NewHandler(api.Deps{Log: quiet(), DB: pool}))
	t.Cleanup(srv.Close)
	ready := func() int {
		code, _ := get(t, srv, "/readyz")
		return code
	}

	if code := ready(); code != http.StatusOK {
		t.Fatalf("database up: /readyz = %d, want 200", code)
	}

	proxy.down()
	start := time.Now()
	if code := ready(); code != http.StatusServiceUnavailable {
		t.Fatalf("database down: /readyz = %d, want 503", code)
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("database down: 503 took %s, want at most 5s", took)
	}

	proxy.up()
	deadline := time.Now().Add(10 * time.Second)
	for ready() != http.StatusOK {
		if time.Now().After(deadline) {
			t.Fatal("database back: /readyz did not return to 200 within 10s")
		}
		time.Sleep(200 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
}

// dbProxy forwards TCP connections to the test database. down closes the
// listener and every open connection, as if the database went away; up
// listens on the same address again.
type dbProxy struct {
	t      *testing.T
	target string
	addr   string

	mu    sync.Mutex
	ln    net.Listener
	conns map[net.Conn]struct{}
}

func newDBProxy(t *testing.T, target string) *dbProxy {
	t.Helper()
	p := &dbProxy{t: t, target: target, addr: "127.0.0.1:0", conns: map[net.Conn]struct{}{}}
	p.up()
	t.Cleanup(p.down)
	return p
}

func (p *dbProxy) up() {
	p.t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", p.addr)
	if err != nil {
		p.t.Fatal(err)
	}
	p.mu.Lock()
	p.ln, p.addr = ln, ln.Addr().String()
	p.mu.Unlock()
	go p.serve(ln)
}

func (p *dbProxy) serve(ln net.Listener) {
	for {
		client, err := ln.Accept()
		if err != nil {
			return
		}
		server, err := (&net.Dialer{Timeout: 2 * time.Second}).DialContext(context.Background(), "tcp", p.target)
		if err != nil {
			_ = client.Close()
			continue
		}
		p.mu.Lock()
		if p.ln != ln { // went down meanwhile
			p.mu.Unlock()
			_ = client.Close()
			_ = server.Close()
			return
		}
		p.conns[client], p.conns[server] = struct{}{}, struct{}{}
		p.mu.Unlock()
		go pipe(client, server)
		go pipe(server, client)
	}
}

func pipe(dst, src net.Conn) {
	_, _ = io.Copy(dst, src)
	_ = dst.Close()
	_ = src.Close()
}

func (p *dbProxy) down() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ln != nil {
		_ = p.ln.Close()
		p.ln = nil
	}
	for c := range p.conns {
		_ = c.Close()
	}
	clear(p.conns)
}

// info returns base with the proxy as host and port.
func (p *dbProxy) info(base db.ConnInfo) db.ConnInfo {
	p.t.Helper()
	host, port, err := net.SplitHostPort(p.addr)
	if err != nil {
		p.t.Fatal(err)
	}
	base.Host = host
	if base.Port, err = strconv.Atoi(port); err != nil {
		p.t.Fatal(err)
	}
	return base
}
