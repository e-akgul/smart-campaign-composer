package dispatch

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// DB is satisfied by pgxpool.Pool, pgxpool.Conn and pgx.Tx.
type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Leased is a message the worker holds under a lease.
type Leased struct {
	ID               string
	CampaignID       string
	UserID           int64
	Channel          string
	Address          string
	ContentVersionID string
	Attempts         int
	CrashCount       int
	Ambiguous        bool           // an earlier attempt was ambiguous or the message crashed
	Reclaimed        bool           // taken again after its lease expired (S12–S14)
	SinceFirst       *time.Duration // since the first attempt; nil before any
	LeaseLeft        time.Duration
	Rendered         []byte // nil until rendered once
}

// leaseSQL takes due messages: the sources of lease and of relet, written as
// literals from the transition table so the partial due index applies.
var leaseSQL = `WITH due AS (
		SELECT id, status AS was FROM messages
		WHERE channel = $1 AND status IN (` + literal(sources(ActLease), sources(ActRelet)) + `) AND next_attempt_at <= clock.app_now()
		ORDER BY next_attempt_at, id
		LIMIT $2
		FOR UPDATE SKIP LOCKED)
	UPDATE messages m SET status = $5, lease_token = $3::uuid,
		crash_count = CASE WHEN m.status = ANY($6::text[]) THEN least(m.crash_count + 1, 5) ELSE m.crash_count END,
		next_attempt_at = clock.app_now() + $4::bigint * interval '1 microsecond', updated_at = clock.app_now()
	FROM due WHERE m.id = due.id
	RETURNING m.id::text, m.campaign_id::text, m.user_id, m.channel, m.address_norm, m.content_version_id::text,
		m.attempts, m.crash_count, m.ambiguous OR m.crash_count > 0,
		extract(epoch FROM clock.app_now() - m.first_attempt_at)::float8,
		extract(epoch FROM m.next_attempt_at - clock.app_now())::float8, m.rendered,
		due.was = ANY($6::text[])`

// Lease takes up to n due messages of a channel, oldest first, under token
// for lease, in one statement committed before any send (D1): pending and
// retry messages, and in-flight ones whose lease expired (relet, crash_count
// + 1, capped at 5 so the CHECK never stops a channel, S38).
func Lease(ctx context.Context, db DB, channel string, n int, token string, lease time.Duration) ([]Leased, error) {
	rows, err := db.Query(ctx, leaseSQL, channel, n, token, lease.Microseconds(), string(Target(ActLease)), sources(ActRelet))
	if err != nil {
		return nil, fmt.Errorf("lease: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Leased, error) {
		var (
			m     Leased
			since *float64
			left  float64
		)
		err := row.Scan(&m.ID, &m.CampaignID, &m.UserID, &m.Channel, &m.Address, &m.ContentVersionID,
			&m.Attempts, &m.CrashCount, &m.Ambiguous, &since, &left, &m.Rendered, &m.Reclaimed)
		if since != nil {
			d := seconds(*since)
			m.SinceFirst = &d
		}
		m.LeaseLeft = seconds(left)
		return m, err
	})
}

// Release gives leased messages back without counting anything (D1, S20):
// pending when no attempt was made, retry otherwise, due now.
func Release(ctx context.Context, db DB, token string, ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := db.Exec(ctx, `UPDATE messages
		SET status = CASE WHEN attempts = 0 THEN $3 ELSE $4 END, lease_token = NULL,
		    next_attempt_at = clock.app_now(), updated_at = clock.app_now()
		WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($5::text[])`,
		ids, token, string(Target(ActReleaseNew)), string(Target(ActReleaseRetry)), sources(ActReleaseNew))
	if err != nil {
		return fmt.Errorf("release: %w", err)
	}
	return nil
}
