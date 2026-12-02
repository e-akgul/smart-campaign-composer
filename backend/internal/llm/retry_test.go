package llm

import (
	"net/http"
	"testing"
	"time"
)

// R26b, D20: the server's wait is read in every documented form and never
// shortened; a value that is not a whole number or a date is ignored, so the
// backoff applies.
func TestRetryAfterForms(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	date := func(d time.Duration) string { return now.Add(d).Format(http.TimeFormat) }
	for _, c := range []struct {
		name    string
		headers map[string]string
		want    time.Duration
	}{
		{"seconds", map[string]string{"Retry-After": "1"}, time.Second},
		{"long seconds are not shortened", map[string]string{"Retry-After": "90"}, 90 * time.Second},
		{"zero", map[string]string{"Retry-After": "0"}, 0},
		{"http date", map[string]string{"Retry-After": date(30 * time.Second)}, 30 * time.Second},
		{"long http date", map[string]string{"Retry-After": date(10 * time.Minute)}, 10 * time.Minute},
		{"past http date", map[string]string{"Retry-After": date(-time.Minute)}, 0},
		{"milliseconds first", map[string]string{"Retry-After-Ms": "1500", "Retry-After": "9"}, 1500 * time.Millisecond},
		{"bad milliseconds fall back", map[string]string{"Retry-After-Ms": "soon", "Retry-After": "2"}, 2 * time.Second},
		{"overflow is the limit, not zero", map[string]string{"Retry-After": "99999999999999999999"}, retryAfterLimit},
		{"negative", map[string]string{"Retry-After": "-5"}, 0},
		{"fraction", map[string]string{"Retry-After": "1.5"}, 0},
		{"inf", map[string]string{"Retry-After": "inf"}, 0},
		{"exponent", map[string]string{"Retry-After": "1e30"}, 0},
		{"none", nil, 0},
		// D32: an HTTP date is read against the response's Date: a server
		// clock a minute behind ours still means a 30 s wait.
		{"date against the server's clock", map[string]string{"Date": now.Add(-time.Minute).Format(http.TimeFormat), "Retry-After": now.Add(-30 * time.Second).Format(http.TimeFormat)}, 30 * time.Second},
		{"unreadable Date falls back to our clock", map[string]string{"Date": "soon", "Retry-After": date(30 * time.Second)}, 30 * time.Second},
	} {
		h := http.Header{}
		for k, v := range c.headers {
			h.Set(k, v)
		}
		if got := retryAfterAt(h, now); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// D20: without a configured backoff, retry n waits 2^(n-1) s ±20%, and the
// waits differ (jitter).
func TestDefaultBackoffJitter(t *testing.T) {
	r := NewRunner(Config{})
	for n, base := range map[int]time.Duration{1: time.Second, 2: 2 * time.Second} {
		lo, hi := base-base/5, base+base/5
		seen := map[time.Duration]bool{}
		for range 2000 {
			d := r.backoff(n)
			if d < lo || d > hi {
				t.Fatalf("retry %d waits %v, outside [%v, %v]", n, d, lo, hi)
			}
			seen[d] = true
		}
		if len(seen) < 100 {
			t.Errorf("retry %d: only %d distinct waits; no jitter", n, len(seen))
		}
	}
}
