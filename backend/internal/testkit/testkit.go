// Package testkit holds helpers shared by integration and end-to-end tests.
// Only _test.go files import it.
package testkit

import (
	"context"
	_ "embed"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SampleBriefSQL is the hand-written reference query of the sample brief's
// reachable audience; scripts/api-smoke.sh runs the same file with psql.
//
//go:embed sample_brief.sql
var SampleBriefSQL string

// SampleBriefReach runs the reference query and returns the reachable SMS and
// e-mail audience of the sample brief.
func SampleBriefReach(t testing.TB, pool *pgxpool.Pool) (sms, email int) {
	t.Helper()
	if err := pool.QueryRow(context.Background(), SampleBriefSQL).Scan(&sms, &email); err != nil {
		t.Fatalf("sample brief reference query: %v", err)
	}
	return sms, email
}
