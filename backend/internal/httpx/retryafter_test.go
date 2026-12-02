package httpx_test

import (
	"net/http"
	"testing"
	"time"

	"scc/internal/httpx"
)

// R17b, Y11, D4: Retry-After as delta seconds or as an HTTP date read
// against the response's own Date; a past date means now; anything else is
// ignored.
func TestRetryAfterForms(t *testing.T) {
	ref := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		name, value string
		want        time.Duration
		ok          bool
	}{
		{"seconds", "3", 3 * time.Second, true},
		{"zero", "0", 0, true},
		{"date", ref.Add(90 * time.Second).Format(http.TimeFormat), 90 * time.Second, true},
		{"past date", ref.Add(-time.Minute).Format(http.TimeFormat), 0, true},
		{"negative", "-5", 0, false},
		{"garbage", "soon", 0, false},
		{"fraction", "1.5", 0, false},
		{"absent", "", 0, false},
		{"plus sign", "+5", 0, false},
		{"overflow is the bound", "99999999999999999999", 24 * time.Hour, true},
	} {
		h := http.Header{}
		if c.value != "" {
			h.Set("Retry-After", c.value)
		}
		got, ok := httpx.RetryAfter(h, ref)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %v %v, want %v %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// D32: Retry-After-Ms (whole milliseconds) comes first; a bad one falls back
// to Retry-After.
func TestRetryAfterMilliseconds(t *testing.T) {
	ref := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	h := http.Header{}
	h.Set("Retry-After-Ms", "1500")
	h.Set("Retry-After", "9")
	if got, ok := httpx.RetryAfter(h, ref); got != 1500*time.Millisecond || !ok {
		t.Fatalf("ms first: %v %v", got, ok)
	}
	h.Set("Retry-After-Ms", "soon")
	if got, ok := httpx.RetryAfter(h, ref); got != 9*time.Second || !ok {
		t.Fatalf("bad ms falls back: %v %v", got, ok)
	}
}

// D32: the reference moment of an HTTP-date Retry-After is the response's
// own Date; without a readable one, now.
func TestResponseRef(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	server := now.Add(-time.Minute)
	for name, c := range map[string]struct {
		date string
		want time.Time
	}{
		"date":       {server.Format(http.TimeFormat), server},
		"none":       {"", now},
		"unreadable": {"soon", now},
	} {
		h := http.Header{}
		if c.date != "" {
			h.Set("Date", c.date)
		}
		if got := httpx.ResponseRef(h, now); !got.Equal(c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
}
