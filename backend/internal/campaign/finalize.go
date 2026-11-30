package campaign

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Finalize completes the sending campaigns that have no unfinished message
// (D8, R20e): completed_with_failures when a message failed, completed
// otherwise; skipped messages are not failures. It is a CAS on the status:
// concurrent finalizers on every worker make one transition, and a message
// that is still moving only defers completion to the next pass.
func Finalize(ctx context.Context, db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}) ([]string, error) {
	var done []string
	for _, a := range []Action{FinalizeFailed, FinalizeOK} {
		failed := "EXISTS"
		if a == FinalizeOK {
			failed = "NOT EXISTS"
		}
		rows, err := db.Query(ctx, `UPDATE campaigns c SET status = $1, completed_at = clock.app_now(), updated_at = clock.app_now()
			WHERE c.status = ANY($2::text[]) AND c.expanded_at IS NOT NULL
			  AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status IN ('pending', 'retry', 'in_flight'))
			  AND `+failed+` (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status = 'failed')
			RETURNING c.id::text`, string(Target(a)), fromStates(a))
		if err != nil {
			return done, fmt.Errorf("finalize: %w", err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return done, fmt.Errorf("finalize: %w", err)
		}
		done = append(done, ids...)
	}
	return done, nil
}
