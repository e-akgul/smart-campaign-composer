// Package mockprovider imitates the SMS/e-mail provider. In Phase 3 it only
// exposes health endpoints; readiness also proves that the scc_mock role can
// use its own schema, so a grant regression makes the service unhealthy.
package mockprovider

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/httpx"
)

// Deps are the mock provider's dependencies.
type Deps struct {
	Log *slog.Logger
	DB  *pgxpool.Pool
}

// NewHandler returns the mock provider's HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", httpx.Liveness("mock-provider"))
	mux.HandleFunc("GET /readyz", httpx.Readiness("mock-provider", httpx.ReadyTimeout, map[string]httpx.Check{
		"database": d.DB.Ping,
		"schema":   schemaCheck(d.DB),
	}, d.Log))
	return mux
}

func schemaCheck(pool *pgxpool.Pool) httpx.Check {
	return func(ctx context.Context) error {
		var ok bool
		if err := pool.QueryRow(ctx, "SELECT has_schema_privilege('mock_provider', 'USAGE')").Scan(&ok); err != nil {
			return err
		}
		if !ok {
			return errors.New("no USAGE privilege on schema mock_provider")
		}
		return nil
	}
}
