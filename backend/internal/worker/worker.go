// Package worker is the background sender. In Phase 3 it only exposes health
// endpoints; the queue loop arrives with the sending phase.
package worker

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/httpx"
)

// Deps are the worker's dependencies.
type Deps struct {
	Log *slog.Logger
	DB  *pgxpool.Pool
}

// NewHandler returns the worker's internal HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
	return mux
}
