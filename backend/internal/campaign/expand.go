package campaign

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/dispatch"
)

// Beginner is satisfied by pgxpool.Pool.
type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Expand creates the messages of the campaigns whose send was accepted
// (R14a, D24), oldest first, each in a transaction of its own under a row
// lock that other workers skip: per approved channel the messages of the
// audience frozen by the send, then the campaign is marked expanded; the
// finalizer waits for that. A campaign whose expansion fails is rolled
// back and passed over until the next call, so it holds up no other. It
// returns the campaigns it expanded and the failures.
func Expand(ctx context.Context, db Beginner) ([]string, error) { return ExpandWith(ctx, db, nil) }

// ExpandWith is Expand that passes over the campaigns b holds back and
// records the outcome of each in b.
func ExpandWith(ctx context.Context, db Beginner, b *Backoff) ([]string, error) {
	var (
		done []string
		errs []error
	)
	failed := b.waiting()
	for {
		id, err := expandOne(ctx, db, failed)
		if err != nil && id == "" {
			return done, errors.Join(append(errs, err)...)
		}
		if err != nil {
			failed = append(failed, id)
			b.failed(id)
			errs = append(errs, fmt.Errorf("expand campaign %s: %w", id, err))
			continue
		}
		if id == "" {
			return done, errors.Join(errs...)
		}
		b.succeeded(id)
		done = append(done, id)
	}
}

// expandOne expands the oldest campaign that no other worker holds and that
// did not fail in this pass. It returns "" when none is left; with an error
// it returns the campaign it failed on, or "" when it could not pick one.
func expandOne(ctx context.Context, db Beginner, skip []string) (id string, err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("expand: %w", err)
	}
	defer func() {
		// The rollback runs even when the worker is stopping, but not for
		// longer than the drain allows (R35a).
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		_ = tx.Rollback(rctx)
	}()
	if skip == nil {
		skip = []string{}
	}
	var (
		contentID string
		channels  []string
		now       time.Time
	)
	err = tx.QueryRow(ctx, `SELECT id::text, approved_content_version_id::text, approved_channels, clock.app_now()
		FROM campaigns WHERE status = $1 AND expanded_at IS NULL AND id <> ALL($2::uuid[])
		ORDER BY send_started_at, id LIMIT 1 FOR UPDATE SKIP LOCKED`, string(Sending), skip).
		Scan(&id, &contentID, &channels, &now)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("expand: %w", err)
	}
	// A panic from here on is this campaign's error (review A #1).
	defer recovered(&err)
	hook("expand", id)
	for _, ch := range channels {
		if _, err := dispatch.Enqueue(ctx, tx, id, contentID, ch, now); err != nil {
			return id, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE campaigns SET expanded_at = clock.app_now(), updated_at = clock.app_now()
		WHERE id = $1 AND expanded_at IS NULL`, id); err != nil {
		return id, err
	}
	if err := tx.Commit(ctx); err != nil {
		return id, err
	}
	return id, nil
}
