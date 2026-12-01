package api

import (
	"net"
	"net/http/httptest"
	"testing"
	"time"
)

// R36g, D19 (phase 5 revision): the limit's arithmetic on a clock the test
// sets. Two per minute: two in a row, the third waits exactly 30 s, then
// one more each 30 s; a refunded turn is free again; idle clients are
// forgotten by the minute's sweep.
func TestClientLimiterArithmetic(t *testing.T) {
	l := newClientLimiter(2)
	t0 := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for i := range 2 {
		if ok, _ := l.allow("a", t0); !ok {
			t.Fatalf("request %d refused", i+1)
		}
	}
	if ok, wait := l.allow("a", t0); ok || wait != 30*time.Second {
		t.Fatalf("third: ok=%v wait=%v, want a refusal with 30 s", ok, wait)
	}
	if ok, _ := l.allow("b", t0); !ok {
		t.Fatal("another client was refused")
	}
	if ok, _ := l.allow("a", t0.Add(30*time.Second)); !ok {
		t.Fatal("refused after the wait")
	}
	if ok, wait := l.allow("a", t0.Add(30*time.Second)); ok || wait != 30*time.Second {
		t.Fatalf("after one refill: ok=%v wait=%v", ok, wait)
	}
	l.refund("a", t0.Add(30*time.Second))
	if ok, _ := l.allow("a", t0.Add(30*time.Second)); !ok {
		t.Fatal("a refunded turn is not free again")
	}
	if n := l.size(); n != 2 {
		t.Fatalf("%d clients held, want 2", n)
	}
	// Two minutes later both are idle; the next call sweeps them.
	if ok, _ := l.allow("c", t0.Add(3*time.Minute)); !ok {
		t.Fatal("refused later")
	}
	if n := l.size(); n != 1 {
		t.Fatalf("%d clients held after the sweep, want only the new one", n)
	}
}

// R36g: X-Real-IP names the client only when the proxy sent the request;
// from anyone else it is ignored, so it cannot be used to dodge the limit.
func TestClientKeyTrustsOnlyTheProxy(t *testing.T) {
	proxy := func(ip net.IP) bool { return ip.Equal(net.ParseIP("10.0.0.2")) }
	r := httptest.NewRequest("POST", "/api/campaigns/x/segment", nil)
	r.Header.Set("X-Real-IP", "192.0.2.7")
	r.RemoteAddr = "10.0.0.2:41000"
	if got := clientKey(r, proxy); got != "192.0.2.7" {
		t.Fatalf("from the proxy: %q", got)
	}
	r.RemoteAddr = "10.0.0.9:41000"
	if got := clientKey(r, proxy); got != "10.0.0.9" {
		t.Fatalf("from another peer: %q", got)
	}
	if got := clientKey(r, nil); got != "10.0.0.9" {
		t.Fatalf("with no proxy: %q", got)
	}
}
