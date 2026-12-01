package api

import (
	"context"
	"math"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"scc/internal/apperr"
	"scc/internal/llm"
)

// clientLimiter allows each client n LLM generations per minute on average
// and at most n in a row (R36g): GCRA per client in memory, one emission
// every minute/n with a burst of n. A generation costs model time and money;
// a page or a script that keeps asking is told to wait instead. The limit
// lives in this api process; one api replica is the compose setup (several
// would each allow n). Its clock is the process's own (time.Now): the limit
// is not stored, so the database clock of D9 has no part in it.
type clientLimiter struct {
	mu        sync.Mutex
	interval  time.Duration
	burst     int
	tat       map[string]time.Time
	lastSweep time.Time
}

func newClientLimiter(perMinute int) *clientLimiter {
	if perMinute <= 0 {
		return nil
	}
	return &clientLimiter{interval: time.Minute / time.Duration(perMinute), burst: perMinute, tat: map[string]time.Time{}}
}

// allow reports whether key may start a generation at now, else how long to
// wait.
func (l *clientLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)
	t := l.tat[key]
	if t.Before(now) {
		t = now
	}
	if ahead, slack := t.Sub(now), time.Duration(l.burst-1)*l.interval; ahead > slack {
		return false, ahead - slack
	}
	l.tat[key] = t.Add(l.interval)
	return true, 0
}

// refund gives back the turn of a request that never reached the model.
func (l *clientLimiter) refund(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.tat[key]
	if !ok {
		return
	}
	if t = t.Add(-l.interval); t.After(now) {
		l.tat[key] = t
	} else {
		delete(l.tat, key)
	}
}

// sweep forgets idle clients, at most once a minute: a client whose turns
// are all back holds no state.
func (l *clientLimiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < time.Minute {
		return
	}
	l.lastSweep = now
	for k, t := range l.tat {
		if !t.After(now) {
			delete(l.tat, k)
		}
	}
}

// size is the number of clients the limiter holds (tests).
func (l *clientLimiter) size() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.tat)
}

// clientKey is the client the request came from. X-Real-IP is believed only
// from the proxy (trusted): nginx sets it to the real peer and overwrites what
// a browser sent; anyone else could choose it freely and dodge the limit.
func clientKey(r *http.Request, trusted func(net.IP) bool) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if peer := net.ParseIP(host); peer != nil && trusted != nil && trusted(peer) {
		if ip := net.ParseIP(r.Header.Get("X-Real-IP")); ip != nil {
			return ip.String()
		}
	}
	return host
}

// ProxyTrust trusts the addresses the proxy's host name resolves to (the web
// service, D16), looked up at most every 30 s.
func ProxyTrust(host string) func(net.IP) bool {
	var (
		mu      sync.Mutex
		addrs   []net.IP
		fetched time.Time
	)
	return func(ip net.IP) bool {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(fetched) > 30*time.Second {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			found, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			cancel()
			if err == nil {
				addrs = addrs[:0]
				for _, a := range found {
					addrs = append(addrs, a.IP)
				}
				fetched = time.Now()
			}
		}
		for _, a := range addrs {
			if a.Equal(ip) {
				return true
			}
		}
		return false
	}
}

// llmLimited wraps an LLM generation route with the client limit: over it,
// 429 RATE_LIMITED with Retry-After and the wait in whole seconds. A request
// that ends before any model call gives its turn back.
func (a *API) llmLimited(next http.HandlerFunc) http.HandlerFunc {
	if a.llmLimit == nil {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		key := clientKey(r, a.trustProxy)
		ok, wait := a.llmLimit.allow(key, time.Now())
		if !ok {
			secs := int(math.Ceil(wait.Seconds()))
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			a.fail(w, r, apperr.New(apperr.RateLimited, "too many LLM requests from this client").With("retry_after", secs))
			return
		}
		ctx, calls := llm.WithCallCounter(r.Context())
		next(w, r.WithContext(ctx))
		if calls.Load() == 0 {
			a.llmLimit.refund(key, time.Now())
		}
	}
}
