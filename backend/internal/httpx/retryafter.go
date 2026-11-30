package httpx

import (
	"net/http"
	"strconv"
	"strings"
	"time"
)

// maxRetryAfter bounds a Retry-After value; anything longer is far past every
// deadline anyway.
const maxRetryAfter = 24 * time.Hour

// RetryAfter reads a Retry-After header (R17b, Y11): delta seconds, or an
// HTTP date read against ref (the response's Date, else now). A past date
// means now; a negative, fractional or unreadable value is ignored.
func RetryAfter(h http.Header, ref time.Time) (time.Duration, bool) {
	v := strings.TrimSpace(h.Get("Retry-After"))
	if v == "" {
		return 0, false
	}
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		if n < 0 {
			return 0, false
		}
		if n > int64(maxRetryAfter/time.Second) {
			return maxRetryAfter, true
		}
		return time.Duration(n) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		return min(max(t.Sub(ref), 0), maxRetryAfter), true
	}
	return 0, false
}
