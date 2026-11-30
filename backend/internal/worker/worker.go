// Package worker is the background sender: the expansion that creates the
// messages of an accepted send, the dispatcher of every channel, the
// finalizer that completes campaigns and the sweeper of old idempotency
// records, next to the health endpoints.
package worker

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/dispatch"
	"scc/internal/httpx"
	"scc/internal/provider"
)

// Deps are the worker's dependencies. DB is the control pool (leases, slots,
// finalizer); Results is the pool of result writes and of the expansion
// (D2).
type Deps struct {
	Log           *slog.Logger
	DB            *pgxpool.Pool
	Results       *pgxpool.Pool
	Provider      *provider.Client
	Dispatch      dispatch.Config
	ExpandEvery   time.Duration // 200 ms
	FinalizeEvery time.Duration // 1 s
	SweepEvery    time.Duration // 60 s
}

// NewHandler returns the worker's internal HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
	return mux
}
