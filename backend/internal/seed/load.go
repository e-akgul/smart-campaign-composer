package seed

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrMismatch means the database holds a different seed than this binary
// would generate. The fix is to recreate the database (`make reset`).
var ErrMismatch = errors.New("seed mismatch")

// EnsureLoaded loads the dataset once. It runs in one transaction that holds
// an exclusive lock on seed_meta, so concurrent callers wait and then see the
// row; deterministic primary keys make a duplicate load fail instead of
// doubling data. It returns true when it loaded the data.
func EnsureLoaded(ctx context.Context, pool *pgxpool.Pool, users int) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	if _, err := tx.Exec(ctx, "LOCK TABLE seed_meta IN EXCLUSIVE MODE"); err != nil {
		return false, fmt.Errorf("lock seed_meta: %w", err)
	}

	var version, count int
	var seedValue int64
	err = tx.QueryRow(ctx, "SELECT version, seed, user_count FROM seed_meta WHERE id = 1").Scan(&version, &seedValue, &count)
	switch {
	case err == nil:
		if version != Version || seedValue != Seed || count != users {
			return false, fmt.Errorf("%w: database has version=%d seed=%d users=%d but this build wants version=%d seed=%d users=%d; run `make reset` to recreate the database",
				ErrMismatch, version, seedValue, count, Version, Seed, users)
		}
		return false, tx.Commit(ctx)
	case errors.Is(err, pgx.ErrNoRows):
	default:
		return false, fmt.Errorf("read seed_meta: %w", err)
	}

	ds, err := Generate(users)
	if err != nil {
		return false, err
	}
	var anchor time.Time
	if err := tx.QueryRow(ctx, "SELECT clock.app_now()").Scan(&anchor); err != nil {
		return false, fmt.Errorf("read clock: %w", err)
	}
	if err := copyDataset(ctx, tx, ds, anchor); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx,
		"INSERT INTO seed_meta (id, version, seed, user_count, anchor_at, loaded_at) VALUES (1, $1, $2, $3, $4, clock.app_now())",
		Version, int64(Seed), users, anchor); err != nil {
		return false, fmt.Errorf("write seed_meta: %w", err)
	}
	return true, tx.Commit(ctx)
}

func copyDataset(ctx context.Context, tx pgx.Tx, ds Dataset, anchor time.Time) error {
	cities := make([][]any, len(ds.Cities))
	for i, c := range ds.Cities {
		cities[i] = []any{c.Code, c.Display, c.Aliases}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"cities"}, []string{"code", "display", "aliases"}, pgx.CopyFromRows(cities)); err != nil {
		return fmt.Errorf("copy cities: %w", err)
	}

	users := make([][]any, len(ds.Users))
	for i, u := range ds.Users {
		users[i] = []any{u.ID, u.FirstName, u.LastName, u.Email, u.EmailNorm, u.PhoneRaw, u.PhoneE164,
			u.CityCode, u.Language, u.SMSConsent, u.EmailConsent, anchor.Add(-u.CreatedAgo)}
	}
	userCols := []string{"id", "first_name", "last_name", "email", "email_norm", "phone_raw", "phone_e164",
		"city_code", "language", "sms_consent", "email_consent", "created_at"}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"users"}, userCols, pgx.CopyFromRows(users)); err != nil {
		return fmt.Errorf("copy users: %w", err)
	}

	events := make([][]any, len(ds.Events))
	for i, e := range ds.Events {
		events[i] = []any{e.ID, e.UserID, e.Type, anchor.Add(-e.Ago)}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"user_events"}, []string{"id", "user_id", "type", "occurred_at"}, pgx.CopyFromRows(events)); err != nil {
		return fmt.Errorf("copy user_events: %w", err)
	}
	return nil
}

// Shift moves every seed timestamp forward by the time elapsed since the
// anchor (D11), so relative windows such as "last 30 days" keep matching the
// same rows on a long-lived volume. Each row keeps its offset from the anchor.
// Differences under one second are ignored. It returns the applied interval,
// or an empty string when nothing moved.
func Shift(ctx context.Context, pool *pgxpool.Pool) (string, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	var delta string
	var negligible bool
	err = tx.QueryRow(ctx,
		"SELECT (clock.app_now() - anchor_at)::text, abs(extract(epoch FROM clock.app_now() - anchor_at)) < 1 FROM seed_meta WHERE id = 1 FOR UPDATE").
		Scan(&delta, &negligible)
	if err != nil {
		return "", fmt.Errorf("read seed anchor: %w", err)
	}
	if negligible {
		return "", tx.Commit(ctx)
	}
	for _, stmt := range []string{
		"UPDATE user_events SET occurred_at = occurred_at + $1::interval",
		"UPDATE users SET created_at = created_at + $1::interval",
		"UPDATE seed_meta SET anchor_at = anchor_at + $1::interval WHERE id = 1",
	} {
		if _, err := tx.Exec(ctx, stmt, delta); err != nil {
			return "", fmt.Errorf("shift seed timestamps: %w", err)
		}
	}
	return delta, tx.Commit(ctx)
}
