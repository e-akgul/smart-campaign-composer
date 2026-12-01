package campaign

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/apperr"
	"scc/internal/ids"
	"scc/internal/segment"
)

// Scheduled send (D28): an approved campaign is planned for a later moment
// instead of being sent at once. The plan is a row state (scheduled, send_at)
// in the database, so it survives restarts. When the moment comes the worker
// starts it exactly like Send: the audience of that moment is frozen, so a
// rule with "son 30 gün" is measured then, not when it was planned.
const (
	// ScheduleMinLead is how far ahead a plan must be at least.
	ScheduleMinLead = time.Minute
	// ScheduleMaxAhead is how far ahead a plan may be at most.
	ScheduleMaxAhead = 30 * 24 * time.Hour
)

// Schedule plans an approved campaign at the version the person saw. The
// approval stays; the estimate is the reachable audience of now per
// approved channel. The state is checked before the moment, so a planned
// campaign answers CAMPAIGN_SCHEDULED whatever moment is asked; a running
// generation blocks the plan like it blocks Send (its result would be
// refused afterwards). The moment is kept to the second: the cancel names
// it back (Unschedule).
func (s *Service) Schedule(ctx context.Context, tx pgx.Tx, id string, version int, sendAt time.Time) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	sendAt = sendAt.Truncate(time.Second)
	var (
		segID    string
		channels []string
		now      time.Time
	)
	err := tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
		WHERE id = $1 AND version = $2 AND status = ANY($3::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now()) FOR UPDATE`,
		id, version, fromStates(Schedule)).Scan(&segID, &channels, &now)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, tx, id, version, Schedule); err != nil {
			return Detail{}, err
		}
		return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
	}
	if err != nil {
		return Detail{}, fmt.Errorf("read campaign: %w", err)
	}
	if sendAt.Before(now.Add(ScheduleMinLead)) {
		return Detail{}, apperr.New(apperr.SendAtInPast, "send_at must be at least a minute ahead").
			With("min_seconds", int(ScheduleMinLead.Seconds()))
	}
	if sendAt.After(now.Add(ScheduleMaxAhead)) {
		return Detail{}, apperr.New(apperr.SendAtTooFar, "send_at is too far ahead").
			With("max_days", int(ScheduleMaxAhead.Hours()/24))
	}
	seg, err := getSegmentVersion(ctx, tx, segID)
	if err != nil {
		return Detail{}, err
	}
	counts, err := segment.Count(ctx, tx, seg.Rule)
	if err != nil {
		return Detail{}, err
	}
	estimate := map[string]int{}
	for _, ch := range channels {
		estimate[ch] = counts.Channel(ch).Reachable
	}
	if _, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3, send_at = $4, schedule_estimate = $5,
		schedule_failure = NULL, updated_at = clock.app_now()
		WHERE id = $1 AND status = ANY($2::text[])`,
		id, fromStates(Schedule), string(Target(Schedule)), sendAt, estimate); err != nil {
		return Detail{}, fmt.Errorf("schedule: %w", err)
	}
	return s.detail(ctx, tx, id)
}

// Unschedule cancels the plan the person saw: the version in If-Match and
// the moment in the body. Planning does not change the version, so the
// moment tells a plan made since in another tab from the one seen; a cancel
// of an older plan is a VERSION_CONFLICT. The campaign is approved again,
// as before planning.
func (s *Service) Unschedule(ctx context.Context, tx pgx.Tx, id string, version int, seen time.Time) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $4, send_at = NULL, schedule_estimate = NULL,
		schedule_failure = NULL, updated_at = clock.app_now()
		WHERE id = $1 AND version = $2 AND status = ANY($3::text[]) AND send_at = $5`,
		id, version, fromStates(Unschedule), string(Target(Unschedule)), seen)
	if err != nil {
		return Detail{}, fmt.Errorf("unschedule: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if err := diagnose(ctx, tx, id, version, Unschedule); err != nil {
			return Detail{}, err
		}
		return Detail{}, apperr.New(apperr.VersionConflict, "the plan changed since it was read")
	}
	return s.detail(ctx, tx, id)
}

// StartDue starts the scheduled campaigns whose moment has come and returns
// how many it started (the worker calls it every second). One plan that
// cannot start does not hold back the others: its error is collected with
// the campaign id and the loop goes on; the next tick tries it again.
func StartDue(ctx context.Context, db *pgxpool.Pool) (int, error) { return StartDueWith(ctx, db, nil) }

// StartDueWith is StartDue that passes over the plans b holds back (they
// failed lately) and records each plan's outcome in b: twenty plans that
// keep failing do not take every turn from the ones behind them.
func StartDueWith(ctx context.Context, db *pgxpool.Pool, b *Backoff) (int, error) {
	rows, err := db.Query(ctx, `SELECT id::text FROM campaigns
		WHERE status = $1 AND send_at <= clock.app_now() AND id <> ALL($2::uuid[]) ORDER BY send_at LIMIT 20`,
		string(Scheduled), b.waiting())
	if err != nil {
		return 0, fmt.Errorf("due plans: %w", err)
	}
	due, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("due plans: %w", err)
	}
	started := 0
	var errs []error
	for _, id := range due {
		ok, err := startScheduled(ctx, db, id)
		if err != nil {
			b.failed(id)
			errs = append(errs, fmt.Errorf("campaign %s: %w", id, err))
			continue
		}
		b.succeeded(id)
		if ok {
			started++
		}
	}
	return started, errors.Join(errs...)
}

// startScheduled starts one plan in one transaction, like Send. The row is
// locked first and only while it is still scheduled and due: a cancel or
// another worker that came first leaves nothing to lock (the lock lets
// exactly one of them through). The audience of now is frozen per approved
// channel; with nobody reachable the freeze is undone and the plan returns
// to approved with the reason (R4e), in the same transaction.
func startScheduled(ctx context.Context, db *pgxpool.Pool, id string) (ok bool, err error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var (
		segID    string
		channels []string
		asOf     time.Time
	)
	err = tx.QueryRow(ctx, `SELECT approved_segment_version_id::text, approved_channels, clock.app_now() FROM campaigns
		WHERE id = $1 AND status = ANY($2::text[]) AND send_at <= clock.app_now() FOR UPDATE SKIP LOCKED`,
		id, fromStates(StartScheduled)).Scan(&segID, &channels, &asOf)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil // cancelled, started, or being started by another worker
	}
	if err != nil {
		return false, fmt.Errorf("lock scheduled send: %w", err)
	}
	// A panic from here on is this plan's error (review A #1).
	defer recovered(&err)
	hook("start", id)
	freeze, err := tx.Begin(ctx) // a savepoint: undone when nobody is left
	if err != nil {
		return false, fmt.Errorf("savepoint: %w", err)
	}
	_, total, err := freezeAudiences(ctx, freeze, id, segID, channels, asOf)
	if err != nil {
		return false, err
	}
	a := StartScheduled
	if total == 0 {
		if err := freeze.Rollback(ctx); err != nil {
			return false, fmt.Errorf("undo freeze: %w", err)
		}
		a = ScheduleFailed
	} else if err := freeze.Commit(ctx); err != nil {
		return false, fmt.Errorf("release savepoint: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE campaigns SET status = $3,
		send_started_at = CASE WHEN $3 = 'sending' THEN $4::timestamptz END,
		schedule_failure = CASE WHEN $3 = 'sending' THEN NULL ELSE 'audience_empty' END,
		updated_at = clock.app_now()
		WHERE id = $1 AND status = ANY($2::text[])`,
		id, fromStates(a), string(Target(a)), asOf)
	if err != nil {
		return false, fmt.Errorf("%s: %w", a, err)
	}
	if tag.RowsAffected() != 1 {
		return false, fmt.Errorf("%s: the locked plan was not scheduled", a)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("commit: %w", err)
	}
	return a == StartScheduled, nil
}
