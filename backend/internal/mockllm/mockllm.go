// Package mockllm imitates the Anthropic Messages API. In Phase 3 it only
// exposes health endpoints. It is stateless, so readiness equals liveness.
package mockllm

import (
	"log/slog"
	"net/http"

	"scc/internal/httpx"
)

// Deps are the mock LLM's dependencies.
type Deps struct {
	Log *slog.Logger
}

// NewHandler returns the mock LLM's HTTP handler.
func NewHandler(_ Deps) http.Handler {
	mux := http.NewServeMux()
	live := httpx.Liveness("mock-llm")
	mux.HandleFunc("GET /healthz", live)
	mux.HandleFunc("GET /readyz", live)
	return mux
}
