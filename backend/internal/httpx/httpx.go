// Package httpx holds the HTTP plumbing shared by every service: server
// timeouts, graceful shutdown, health endpoints and the JSON error envelope.
package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"time"
)

// ShutdownGrace is how long in-flight requests get after SIGTERM (R35a: <= 10 s).
const ShutdownGrace = 10 * time.Second

// ReadyTimeout bounds every readiness probe (R23b: unhealthy within 5 s).
const ReadyTimeout = 2 * time.Second

// NewServer returns a server with conservative timeouts. WriteTimeout is left
// unset on purpose: SSE responses will stream for minutes.
func NewServer(h http.Handler) *http.Server {
	return &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
}

// Serve accepts connections on ln until ctx is done, then drains in-flight
// requests for at most grace.
func Serve(ctx context.Context, srv *http.Server, ln net.Listener, log *slog.Logger, grace time.Duration) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	log.Info("http server started", "addr", ln.Addr().String())

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down", "grace", grace.String())
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), grace)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Info("stopped")
	return nil
}

// ListenAndServe listens on addr and calls Serve.
func ListenAndServe(ctx context.Context, addr string, h http.Handler, log *slog.Logger) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}
	return Serve(ctx, NewServer(h), ln, log, ShutdownGrace)
}

// Check reports whether a dependency is usable.
type Check func(ctx context.Context) error

// Liveness answers 200 while the process is up.
func Liveness(service string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "service": service})
	}
}

// Readiness runs every check within timeout and answers 200 when all pass,
// 503 otherwise. Check names are reported; error details are only logged.
func Readiness(service string, timeout time.Duration, checks map[string]Check, log *slog.Logger) http.HandlerFunc {
	names := make([]string, 0, len(checks))
	for name := range checks {
		names = append(names, name)
	}
	slices.Sort(names)

	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		results := make(map[string]string, len(names))
		ready := true
		for _, name := range names {
			if err := checks[name](ctx); err != nil {
				ready = false
				results[name] = "fail"
				log.Warn("readiness check failed", "check", name, "error", err.Error())
				continue
			}
			results[name] = "ok"
		}

		status, state := http.StatusOK, "ok"
		if !ready {
			status, state = http.StatusServiceUnavailable, "unavailable"
		}
		WriteJSON(w, status, map[string]any{"status": state, "service": service, "checks": results})
	}
}

// ErrorBody is the API error envelope (Y24): a stable machine code, optional
// parameters and an English developer message. The UI renders Turkish text
// from the code.
type ErrorBody struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail is the content of ErrorBody.
type ErrorDetail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Params  map[string]any `json:"params,omitempty"`
}

// WriteError writes the error envelope.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: ErrorDetail{Code: code, Message: message}})
}

// NotFound answers every unknown /api/ path with a JSON 404, which also proves
// that the web proxy reaches the Go service rather than serving its own page.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	WriteError(w, http.StatusNotFound, "NOT_FOUND", "route not found")
}

// WriteJSON encodes v as the response body.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
