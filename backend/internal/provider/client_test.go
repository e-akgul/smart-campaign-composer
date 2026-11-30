package provider_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"scc/internal/provider"
)

// D4: a refused dial never reached the provider; a timeout after the request
// was written is ambiguous.
func TestClientKnowsIfTheRequestWasWritten(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	r := provider.New("http://"+addr, time.Second).Send(context.Background(), "sms", "k1", []byte(`{"to":"x","text":"y"}`))
	if r.Err == nil || r.Written {
		t.Fatalf("refused dial: %+v", r)
	}

	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		<-req.Context().Done()
	}))
	defer slow.Close()
	r = provider.New(slow.URL, 100*time.Millisecond).Send(context.Background(), "sms", "k1", []byte(`{"to":"x","text":"y"}`))
	if r.Err == nil || !r.Written {
		t.Fatalf("timeout after the write: %+v", r)
	}
}

// D2, D3: net/http may send a request with an Idempotency-Key again on its
// own when a reused connection breaks; that would be a second arrival with
// no slot and no attempt record. The client never lets it.
func TestClientNeverResendsOnItsOwn(t *testing.T) {
	var arrivals atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		if arrivals.Add(1) == 2 {
			// Close the reused connection without an answer.
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			_ = conn.Close()
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"pm_1"}`)
	}))
	defer srv.Close()
	c := provider.New(srv.URL, time.Second)
	if r := c.Send(context.Background(), "sms", "k1", []byte(`{}`)); r.Status != 200 {
		t.Fatalf("first: %+v", r)
	}
	r := c.Send(context.Background(), "sms", "k2", []byte(`{}`))
	if r.Err == nil || arrivals.Load() != 2 {
		t.Fatalf("second: %+v after %d arrivals", r, arrivals.Load())
	}
}

// Architecture §7.4: answers are parsed strictly and with a size limit; the
// request carries the key, JSON and no proxy.
func TestClientParsesStrictly(t *testing.T) {
	var got http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		got = req.Header.Clone()
		switch req.URL.Path {
		case "/v1/sms/messages":
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"error":{"code":"rate_limited"}}`)
		case "/v1/email/messages":
			_, _ = io.WriteString(w, `{"id":"pm_9","replayed":true}`)
		case "/v1/messages/big":
			_, _ = io.WriteString(w, `{"status":"accepted","id":"`+strings.Repeat("x", 64<<10)+`"}`)
		case "/v1/messages/k9":
			_, _ = io.WriteString(w, `{"status":"accepted","id":"pm_9"}`)
		default:
			// The provider's own answer for a key it does not know; any
			// other 404 is TestStatusNeedsTheProvidersNotFound's case.
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"status":"not_found"}`)
		}
	}))
	defer srv.Close()
	c := provider.New(srv.URL, time.Second)
	r := c.Send(context.Background(), "sms", "k9", []byte(`{"to":"x","text":"y"}`))
	if r.Status != 429 || r.RetryAfter != 2*time.Second || r.Code != "rate_limited" {
		t.Fatalf("429: %+v", r)
	}
	if got.Get("Idempotency-Key") != "k9" || got.Get("Content-Type") != "application/json" {
		t.Fatalf("headers %v", got)
	}
	if r := c.Send(context.Background(), "email", "k9", []byte(`{}`)); r.Status != 200 || r.ID != "pm_9" || !r.Replayed {
		t.Fatalf("200: %+v", r)
	}
	if s := c.Status(context.Background(), "k9"); s.State != "accepted" || s.ID != "pm_9" {
		t.Fatalf("status: %+v", s)
	}
	if s := c.Status(context.Background(), "big"); s.Err == nil {
		t.Fatalf("an oversized answer was accepted: %+v", s)
	}
	if s := c.Status(context.Background(), "missing"); s.State != "not_found" || s.Err != nil {
		t.Fatalf("404: %+v", s)
	}
}

// D4, S28: only the provider's own "not_found" means it has no record of a
// key. Any other 404 (a wrong path, something in between) is not a clean
// "never sent": it is an error, so the outcome stays unknown.
func TestStatusNeedsTheProvidersNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		if strings.HasSuffix(r.URL.Path, "/known") {
			_, _ = w.Write([]byte(`{"status":"not_found"}`))
			return
		}
		_, _ = w.Write([]byte(`<html>404</html>`))
	}))
	defer srv.Close()
	p := provider.New(srv.URL, time.Second)
	if s := p.Status(context.Background(), "known"); s.Err != nil || s.State != "not_found" {
		t.Fatalf("the provider's not_found: %+v", s)
	}
	if s := p.Status(context.Background(), "other"); s.Err == nil || s.State != "" {
		t.Fatalf("a foreign 404 counted as no record: %+v", s)
	}
}

// R17b, Y11, closing review of phase 4: a Retry-After given as an HTTP date
// is read against the response's Date, not the worker's clock: a provider
// whose clock runs an hour ahead still means "in 3 seconds".
func TestRetryAfterDateIsReadAgainstTheResponseDate(t *testing.T) {
	ahead := time.Now().Add(time.Hour).UTC()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		_, _ = io.Copy(io.Discard, req.Body)
		w.Header().Set("Date", ahead.Format(http.TimeFormat))
		w.Header().Set("Retry-After", ahead.Add(3*time.Second).Format(http.TimeFormat))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":"fault_429"}`)
	}))
	defer srv.Close()
	r := provider.New(srv.URL, time.Second).Send(context.Background(), "sms", "k1", []byte(`{}`))
	if r.Status != 429 || r.RetryAfter < 2*time.Second || r.RetryAfter > 4*time.Second {
		t.Fatalf("status %d, Retry-After %v, want about 3 s", r.Status, r.RetryAfter)
	}
}
