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
