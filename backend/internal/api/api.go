// Package api is the HTTP surface of the api service. In Phase 3 it only
// serves health endpoints and a JSON 404 for every /api/ route.
package api

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/httpx"
)

// Deps are the api's dependencies.
type Deps struct {
	Log *slog.Logger
	DB  *pgxpool.Pool
}

// NewHandler returns the api router.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("api"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("api", httpx.ReadyTimeout, map[string]httpx.Check{"database": d.DB.Ping}, d.Log))
	mux.HandleFunc("/api/", httpx.NotFound)
	return mux
}
