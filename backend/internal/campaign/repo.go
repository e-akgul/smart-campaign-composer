package campaign

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/segment"
)

// Campaign is one campaigns row.
type Campaign struct {
	ID               string     `json:"id"`
	Brief            string     `json:"brief"`
	Channels         []string   `json:"channels"`
	CTAURL           *string    `json:"cta_url"`
	Status           Status     `json:"status"`
	Version          int        `json:"version"`
	SegmentVersionID *string    `json:"-"`
	ContentVersionID *string    `json:"-"`
	ApprovedVersion  *int       `json:"-"`
	ApprovedAt       *time.Time `json:"-"`
	GenLeaseUntil    *time.Time `json:"-"`
	SendStartedAt    *time.Time `json:"send_started_at"`
	CompletedAt      *time.Time `json:"completed_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// Query is satisfied by pgxpool.Pool and pgx.Tx.
type Query interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

const campaignColumns = `id::text, brief, channels, cta_url, status, version, segment_version_id::text,
	content_version_id::text, approved_version, approved_at, gen_lease_until, send_started_at, completed_at,
	created_at, updated_at`

func scanCampaign(row pgx.Row) (Campaign, error) {
	var (
		c      Campaign
		status string
	)
	err := row.Scan(&c.ID, &c.Brief, &c.Channels, &c.CTAURL, &status, &c.Version, &c.SegmentVersionID,
		&c.ContentVersionID, &c.ApprovedVersion, &c.ApprovedAt, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
		&c.CreatedAt, &c.UpdatedAt)
	c.Status = Status(status)
	return c, err
}

func notFound() error { return apperr.New(apperr.NotFound, "campaign not found") }

// insert creates a draft campaign at version 1 ("[*] → draft").
func insert(ctx context.Context, tx pgx.Tx, id, brief string, channels []string, cta *string) (Campaign, error) {
	c, err := scanCampaign(tx.QueryRow(ctx,
		`INSERT INTO campaigns (id, brief, channels, cta_url, status, version) VALUES ($1, $2, $3, $4, $5, 1)
		 RETURNING `+campaignColumns, id, brief, channels, cta, string(Draft)))
	if err != nil {
		return Campaign{}, fmt.Errorf("insert campaign: %w", err)
	}
	return c, nil
}

// get reads a campaign.
func get(ctx context.Context, q Query, id string) (Campaign, error) {
	c, err := scanCampaign(q.QueryRow(ctx, "SELECT "+campaignColumns+" FROM campaigns WHERE id = $1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, notFound()
	}
	if err != nil {
		return Campaign{}, fmt.Errorf("read campaign: %w", err)
	}
	return c, nil
}

// assign is one column change of an edit. Columns are whitelisted constants.
type assign struct {
	column string
	value  any
}

func setBrief(v string) assign           { return assign{"brief", v} }
func setChannels(v []string) assign      { return assign{"channels", v} }
func setCTAURL(v *string) assign         { return assign{"cta_url", v} }
func setSegmentVersion(id string) assign { return assign{"segment_version_id", id} }

// edit applies an Edit transition with one conditional UPDATE (D8, D13): the
// row changes only if it still has the version the client saw and a status
// that allows editing. The version goes up, the status becomes draft and any
// approval is dropped (S5, S6).
func edit(ctx context.Context, tx pgx.Tx, id string, version int, changes []assign) (Campaign, error) {
	args := []any{id, version, fromStates(Edit), string(Target(Edit))}
	set := ""
	for _, a := range changes {
		args = append(args, a.value)
		set += a.column + " = $" + strconv.Itoa(len(args)) + ", "
	}
	sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
		approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
		approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
		approved_by = NULL, approved_at = NULL, approval_note = NULL, updated_at = clock.app_now()
		WHERE id = $1 AND version = $2 AND status = ANY($3::text[])
		RETURNING ` + campaignColumns
	c, err := scanCampaign(tx.QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return Campaign{}, diagnose(ctx, tx, id, version, Edit)
	}
	if err != nil {
		return Campaign{}, fmt.Errorf("edit campaign: %w", err)
	}
	return c, nil
}

// diagnose explains a CAS miss: unknown campaign, stale version (S7) or a
// status that does not allow the action (R34b).
func diagnose(ctx context.Context, q Query, id string, version int, a Action) error {
	var (
		current int
		status  string
	)
	err := q.QueryRow(ctx, "SELECT version, status FROM campaigns WHERE id = $1", id).Scan(&current, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return notFound()
	}
	if err != nil {
		return fmt.Errorf("read campaign: %w", err)
	}
	if current != version {
		return apperr.New(apperr.VersionConflict, "the campaign changed since it was read").
			With("current_version", current).With("status", status)
	}
	return apperr.New(apperr.InvalidTransition, "the action is not allowed in this status").
		With("status", status).With("action", string(a))
}

// SegmentVersion is one immutable segment_versions row.
type SegmentVersion struct {
	ID        string            `json:"id"`
	Seq       int               `json:"seq"`
	Source    string            `json:"source"`
	LLMCallID *string           `json:"-"`
	Rule      segment.Rule      `json:"rule"`
	Counts    segment.Counts    `json:"counts"`
	Warnings  []segment.Warning `json:"warnings"`
	CreatedAt time.Time         `json:"created_at"`
}

// insertSegmentVersion appends a version. seq is the next number of the
// campaign; the caller holds the campaign row lock (its edit ran first in the
// same transaction), so concurrent inserts cannot pick the same number.
func insertSegmentVersion(ctx context.Context, tx pgx.Tx, campaignID string, v *SegmentVersion) error {
	err := tx.QueryRow(ctx,
		`INSERT INTO segment_versions (id, campaign_id, seq, rule, source, llm_call_id, counts, warnings)
		 SELECT $1, $2, coalesce(max(seq), 0) + 1, $3, $4, $5, $6, $7 FROM segment_versions WHERE campaign_id = $2
		 RETURNING seq, created_at`,
		v.ID, campaignID, v.Rule, v.Source, v.LLMCallID, v.Counts, v.Warnings).Scan(&v.Seq, &v.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert segment version: %w", err)
	}
	return nil
}

func getSegmentVersion(ctx context.Context, q Query, id string) (SegmentVersion, error) {
	var v SegmentVersion
	err := q.QueryRow(ctx,
		`SELECT id::text, seq, source, llm_call_id::text, rule, counts, warnings, created_at
		 FROM segment_versions WHERE id = $1`, id).
		Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Rule, &v.Counts, &v.Warnings, &v.CreatedAt)
	if err != nil {
		return SegmentVersion{}, fmt.Errorf("read segment version: %w", err)
	}
	return v, nil
}

// Summary is one row of the campaign list.
type Summary struct {
	ID        string    `json:"id"`
	Brief     string    `json:"brief_excerpt"`
	Status    Status    `json:"status"`
	Channels  []string  `json:"channels"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func list(ctx context.Context, q Query, limit int, after *cursor) ([]Summary, error) {
	args := []any{limit}
	where := ""
	if after != nil {
		args = append(args, after.CreatedAt, after.ID)
		where = "WHERE (created_at, id) < ($2, $3)"
	}
	rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at
		FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
		var (
			s      Summary
			status string
		)
		err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt)
		s.Status = Status(status)
		return s, err
	})
}
