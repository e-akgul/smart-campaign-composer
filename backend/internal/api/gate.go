package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"mime"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"scc/internal/apperr"
	"scc/internal/textx"
)

// maxBody bounds every request body (R36b).
const maxBody = 64 << 10

var (
	idempotencyKeyFormat = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)
	requestIDFormat      = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)
	// allowedHosts guards against DNS rebinding (D10): a page on evil.example
	// that rebinds its name to 127.0.0.1 still sends Host: evil.example.
	allowedHosts = []string{"localhost", "127.0.0.1", "::1"}
)

type ctxKey int

const requestIDKey ctxKey = 0

// RequestID returns the request id of a request context.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// gate is the request gate in front of every /api/ route (D10, architecture
// §7.1): request id, panic recovery, access log, Host allowlist and, for
// requests that change data, same-origin, JSON content type, an
// Idempotency-Key and a body limit. A foreign page cannot send JSON with a
// custom header without a CORS preflight, and the API answers no preflight.
func (a *API) gate(route string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rid := r.Header.Get("X-Request-ID")
		if !requestIDFormat.MatchString(rid) {
			rid = newRequestID()
		}
		r = r.WithContext(context.WithValue(r.Context(), requestIDKey, rid))
		w.Header().Set("X-Request-ID", rid)
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		start := time.Now()
		defer func() {
			if p := recover(); p != nil {
				a.log.Error("panic in handler", "request_id", rid, "panic", textx.Truncate(stringify(p), 300))
				if !rec.wrote {
					a.fail(rec, r, apperr.New(apperr.Internal, "internal error"))
				}
			}
			a.log.Info("request", "request_id", rid, "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
			a.http.Observe(route, rec.status, time.Since(start))
		}()

		if !hostAllowed(r.Host) {
			a.fail(rec, r, apperr.New(apperr.HostNotAllowed, "host not allowed"))
			return
		}
		if unsafeMethod(r.Method) {
			if !sameOrigin(r) {
				a.fail(rec, r, apperr.New(apperr.OriginNotAllowed, "cross-origin requests are not allowed"))
				return
			}
			if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
				a.fail(rec, r, apperr.New(apperr.UnsupportedMediaType, "Content-Type must be application/json"))
				return
			}
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				a.fail(rec, r, apperr.New(apperr.IdempotencyKeyRequired, "Idempotency-Key header is required"))
				return
			}
			if !idempotencyKeyFormat.MatchString(key) {
				a.fail(rec, r, apperr.New(apperr.IdempotencyKeyInvalid, "Idempotency-Key must be 8-64 characters of [A-Za-z0-9_-]"))
				return
			}
			r.Body = http.MaxBytesReader(rec, r.Body, maxBody)
		}
		next.ServeHTTP(rec, r)
	})
}

func unsafeMethod(m string) bool {
	return m != http.MethodGet && m != http.MethodHead && m != http.MethodOptions
}

func hostname(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return strings.Trim(hostport, "[]")
}

func hostAllowed(host string) bool {
	return slices.Contains(allowedHosts, textx.LowerASCII(hostname(host)))
}

// sameOrigin rejects browser requests from another origin: Sec-Fetch-Site
// must be same-origin (or none: typed URL), and an Origin header must equal
// this request's own origin, port included, so another local web app on a
// different port cannot post either. Non-browser clients send neither.
func sameOrigin(r *http.Request) bool {
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	return textx.EqualASCIIFold(origin, "http://"+r.Host) || textx.EqualASCIIFold(origin, "https://"+r.Host)
}

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// recorder captures the status for the access log; Unwrap lets
// http.ResponseController reach Flush for SSE.
type recorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (r *recorder) WriteHeader(code int) {
	if !r.wrote {
		r.status, r.wrote = code, true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *recorder) Write(b []byte) (int, error) {
	r.wrote = true
	return r.ResponseWriter.Write(b)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func stringify(v any) string {
	if err, ok := v.(error); ok {
		return err.Error()
	}
	if s, ok := v.(string); ok {
		return s
	}
	return "non-string panic value"
}
