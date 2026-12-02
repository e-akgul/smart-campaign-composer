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

// RetryAfter reads the server's wait (RFC 9110 §10.2.3; R17b, Y11): the
// Retry-After-Ms header in whole milliseconds if it is one, else Retry-After
// in whole seconds or as an HTTP date read against ref (ResponseRef: the
// response's Date, else now). A past date means now; a value too large is the bound, never
// zero; anything else (negative, fractional, "inf") is ignored. It is the
// only reader of these headers (D32, TestRetryAfterIsReadInOnePlace).
func RetryAfter(h http.Header, ref time.Time) (time.Duration, bool) {
	if d, ok := wholeUnits(h.Get("Retry-After-Ms"), time.Millisecond); ok {
		return d, true
	}
	v := strings.TrimSpace(h.Get("Retry-After"))
	if d, ok := wholeUnits(v, time.Second); ok {
		return d, true
	}
	if t, err := http.ParseTime(v); err == nil {
		return min(max(t.Sub(ref), 0), maxRetryAfter), true
	}
	return 0, false
}

// ResponseRef is the moment an HTTP-date Retry-After is read against: the
// response's own Date, so that a clock difference between the server and
// this host does not shorten or lengthen the wait; now when the response has
// no readable Date (R17b, Y11, D32).
func ResponseRef(h http.Header, now time.Time) time.Time {
	if d, err := http.ParseTime(h.Get("Date")); err == nil {
		return d
	}
	return now
}

// wholeUnits parses a non-negative integer count of unit (digits only); a
// number too large becomes maxRetryAfter.
func wholeUnits(v string, unit time.Duration) (time.Duration, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	for _, c := range v {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n > int64(maxRetryAfter/unit) {
		return maxRetryAfter, true
	}
	return time.Duration(n) * unit, true
}
