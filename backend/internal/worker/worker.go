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
	"github.com/prometheus/client_golang/prometheus"

	"scc/internal/dispatch"
	"scc/internal/httpx"
	"scc/internal/metrics"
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
	// Registry and Send are the worker's metrics (R22); nil: none.
	Registry *prometheus.Registry
	Send     *metrics.Send
}

// NewMetrics returns the worker's registry: the sending counters, the queue
// gauges read through db (the results pool: a scrape never waits in front of
// leases and slots, D2), and the Go runtime series.
func NewMetrics(db *pgxpool.Pool) (*prometheus.Registry, *metrics.Send) {
	r := metrics.NewRegistry()
	s := metrics.NewSend(r)
	metrics.NewQueue(r, db)
	return r, s
}

// NewHandler returns the worker's internal HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("worker"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("worker", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
	if d.Registry != nil {
		mux.Handle("GET /metrics", metrics.Handler(d.Registry))
	}
	return mux
}
