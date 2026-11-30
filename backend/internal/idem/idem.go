// Package idem stores the responses of repeated requests (D13, R33a).
//
// The record is written in the same transaction as the request's effect. A
// concurrent request with the same key blocks on the uncommitted row until
// the first commits (then it replays the stored response) or rolls back (then
// it proceeds itself). Only 2xx responses are stored: an error rolls the
// effect back together with the key.
package idem

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Outcome of Begin.
type Outcome int

// Outcomes.
const (
	// Fresh: the key is new; run the effect and call Complete.
	Fresh Outcome = iota
	// Replay: the key was used with the same request; return Stored.
	Replay
	// Mismatch: the key was used with a different request (422).
	Mismatch
)

// Stored is a recorded response.
type Stored struct {
	Status  int               `json:"-"`
	Headers map[string]string `json:"-"`
	Body    []byte            `json:"-"`
}

// Hash identifies a request: its scope and its exact body bytes.
func Hash(scope string, body []byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(scope))
	h.Write([]byte{0})
	h.Write(body)
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Begin claims (scope, key) inside tx.
func Begin(ctx context.Context, tx pgx.Tx, scope, key string, hash [32]byte) (Outcome, *Stored, error) {
	var inserted int
	err := tx.QueryRow(ctx,
		`INSERT INTO idempotency_keys (scope, key, request_hash) VALUES ($1, $2, $3)
		 ON CONFLICT (scope, key) DO NOTHING RETURNING 1`, scope, key, hash[:]).Scan(&inserted)
	switch {
	case err == nil:
		return Fresh, nil, nil
	case !errors.Is(err, pgx.ErrNoRows):
		return 0, nil, fmt.Errorf("claim idempotency key: %w", err)
	}

	var (
		stored  Stored
		reqHash []byte
		status  *int16
	)
	err = tx.QueryRow(ctx,
		`SELECT request_hash, response_status, response_headers, response_body
		 FROM idempotency_keys WHERE scope = $1 AND key = $2`, scope, key).
		Scan(&reqHash, &status, &stored.Headers, &stored.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("read idempotency key: %w", err)
	}
	if string(reqHash) != string(hash[:]) {
		return Mismatch, nil, nil
	}
	if status == nil {
		// Committed rows always carry a response; this means a stored row
		// from a bug or a manual edit. Refuse instead of guessing.
		return 0, nil, errors.New("idempotency key has no stored response")
	}
	stored.Status = int(*status)
	return Replay, &stored, nil
}

// Complete records the 2xx response of a Fresh key, in the same transaction.
func Complete(ctx context.Context, tx pgx.Tx, scope, key string, st Stored) error {
	if st.Status < 200 || st.Status > 299 {
		return fmt.Errorf("idempotency: only 2xx responses are stored, got %d", st.Status)
	}
	if st.Headers == nil {
		st.Headers = map[string]string{}
	}
	tag, err := tx.Exec(ctx,
		`UPDATE idempotency_keys SET response_status = $3, response_headers = $4, response_body = $5
		 WHERE scope = $1 AND key = $2 AND response_status IS NULL`, scope, key, st.Status, st.Headers, st.Body)
	if err != nil {
		return fmt.Errorf("store idempotent response: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return errors.New("idempotency key was not claimed in this transaction")
	}
	return nil
}

// Sweep deletes the records older than olderThan (D13: 24 h).
func Sweep(ctx context.Context, db interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}, olderThan time.Duration) (int64, error) {
	tag, err := db.Exec(ctx, `DELETE FROM idempotency_keys
		WHERE created_at < clock.app_now() - $1::bigint * interval '1 microsecond'`, olderThan.Microseconds())
	if err != nil {
		return 0, fmt.Errorf("sweep idempotency keys: %w", err)
	}
	return tag.RowsAffected(), nil
}
