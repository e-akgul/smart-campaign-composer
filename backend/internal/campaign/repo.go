package campaign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/llm"
	"scc/internal/segment"
	"scc/internal/textx"
)

// Campaign is one campaigns row.
type Campaign struct {
	ID               string         `json:"id"`
	Brief            string         `json:"brief"`
	Channels         []string       `json:"channels"`
	CTAURL           *string        `json:"cta_url"`
	Status           Status         `json:"status"`
	Version          int            `json:"version"`
	SegmentVersionID *string        `json:"-"`
	ContentVersionID *string        `json:"-"`
	ApprovedVersion  *int           `json:"-"`
	ApprovedAt       *time.Time     `json:"-"`
	ApprovedChannels []string       `json:"-"`
	ApprovedFooter   *string        `json:"-"`
	ApprovedBy       *string        `json:"-"`
	ApprovalNote     *string        `json:"-"`
	AcceptedWarnings []ReadyWarning `json:"-"`
	GenLeaseUntil    *time.Time     `json:"-"`
	GenInProgress    bool           `json:"-"`
	SendStartedAt    *time.Time     `json:"send_started_at"`
	CompletedAt      *time.Time     `json:"completed_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	// Schedule is the plan of a scheduled send (D28): set while scheduled,
	// kept after the start (the delay is SendStartedAt - SendAt) and when a
	// plan could not start (Failure); nil when never planned or cancelled.
	Schedule *SendPlan `json:"schedule"`
	// ContentLanguages are the languages the campaign writes for (D30,
	// R54): Turkish always, English on request; a recipient gets the set
	// of their language.
	ContentLanguages []string `json:"content_languages"`
	// ABTest asks for a second text set per language (D30, R53); each
	// language's recipients are split in two.
	ABTest bool `json:"ab_test"`
}

// SendPlan is a planned send (D28).
type SendPlan struct {
	SendAt time.Time `json:"send_at"`
	// Estimate is the reachable audience per approved channel when the
	// plan was made; the send freezes the audience of its start.
	Estimate map[string]int `json:"estimate"`
	// Failure is why a due plan did not start: audience_empty.
	Failure *string `json:"failure"`
}

// Query is satisfied by pgxpool.Pool and pgx.Tx.
type Query interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

const campaignColumns = `id::text, brief, channels, cta_url, status, version, segment_version_id::text,
	content_version_id::text, approved_version, approved_at, approved_channels, approved_sms_footer, approved_by,
	approval_note, accepted_warnings, gen_lease_until, send_started_at, completed_at,
	created_at, updated_at, coalesce(gen_lease_until > clock.app_now(), false),
	send_at, schedule_estimate, schedule_failure, content_languages, ab_test`

func scanCampaign(row pgx.Row) (Campaign, error) {
	var (
		c        Campaign
		status   string
		accepted []byte
		sendAt   *time.Time
		estimate []byte
		failure  *string
	)
	err := row.Scan(&c.ID, &c.Brief, &c.Channels, &c.CTAURL, &status, &c.Version, &c.SegmentVersionID,
		&c.ContentVersionID, &c.ApprovedVersion, &c.ApprovedAt, &c.ApprovedChannels, &c.ApprovedFooter, &c.ApprovedBy,
		&c.ApprovalNote, &accepted, &c.GenLeaseUntil, &c.SendStartedAt, &c.CompletedAt,
		&c.CreatedAt, &c.UpdatedAt, &c.GenInProgress, &sendAt, &estimate, &failure, &c.ContentLanguages, &c.ABTest)
	c.Status = Status(status)
	if err == nil && accepted != nil {
		err = json.Unmarshal(accepted, &c.AcceptedWarnings)
	}
	if err == nil && sendAt != nil {
		c.Schedule = &SendPlan{SendAt: *sendAt, Estimate: map[string]int{}, Failure: failure}
		if estimate != nil {
			err = json.Unmarshal(estimate, &c.Schedule.Estimate)
		}
	}
	return c, err
}

func notFound() error { return apperr.New(apperr.NotFound, "campaign not found") }

// insert creates a draft campaign at version 1 ("[*] → draft").
func insert(ctx context.Context, tx pgx.Tx, id, brief string, channels []string, cta *string, languages []string, ab bool) (Campaign, error) {
	if languages == nil {
		languages = []string{"tr"}
	}
	c, err := scanCampaign(tx.QueryRow(ctx,
		`INSERT INTO campaigns (id, brief, channels, cta_url, status, version, content_languages, ab_test) VALUES ($1, $2, $3, $4, $5, 1, $6, $7)
		 RETURNING `+campaignColumns, id, brief, channels, cta, string(Draft), languages, ab))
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
func setLanguages(v []string) assign     { return assign{"content_languages", v} }
func setABTest(v bool) assign            { return assign{"ab_test", v} }
func setSegmentVersion(id string) assign { return assign{"segment_version_id", id} }
func setContentVersion(id string) assign { return assign{"content_version_id", id} }

// edit applies an Edit transition with one conditional UPDATE (D8, D13): the
// row changes only if it still has the version the client saw and a status
// that allows editing. The version goes up, the status becomes draft and any
// approval is dropped (S5, S6).
func edit(ctx context.Context, tx pgx.Tx, id string, version int, changes []assign) (Campaign, error) {
	return update(ctx, tx, id, version, "", changes)
}

// editLeased is edit for the result of an LLM generation: the row must also
// still carry the generation's lease token, and the lease is released in the
// same statement.
func editLeased(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
	return update(ctx, tx, id, version, token, changes)
}

func update(ctx context.Context, tx pgx.Tx, id string, version int, token string, changes []assign) (Campaign, error) {
	args := []any{id, version, fromStates(Edit), string(Target(Edit))}
	set, where := "", ""
	for _, a := range changes {
		args = append(args, a.value)
		set += a.column + " = $" + strconv.Itoa(len(args)) + ", "
	}
	if token != "" {
		args = append(args, token)
		set += "gen_lease_token = NULL, gen_lease_until = NULL, "
		where = " AND gen_lease_token = $" + strconv.Itoa(len(args))
	}
	sql := "UPDATE campaigns SET " + set + `version = version + 1, status = $4,
		approved_version = NULL, approved_segment_version_id = NULL, approved_content_version_id = NULL,
		approved_channels = NULL, approved_sms_footer = NULL, approved_digest = NULL, accepted_warnings = NULL,
		approved_by = NULL, approved_at = NULL, approval_note = NULL,
		send_at = NULL, schedule_estimate = NULL, schedule_failure = NULL, updated_at = clock.app_now()
		WHERE id = $1 AND version = $2 AND status = ANY($3::text[])` + where + `
		RETURNING ` + campaignColumns
	c, err := scanCampaign(tx.QueryRow(ctx, sql, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, tx, id, version, Edit); err != nil {
			return Campaign{}, err
		}
		if token != "" {
			// Version and status match: the lease was lost (it expired
			// and another generation took it).
			return Campaign{}, apperr.New(apperr.GenerationInProgress, "another generation holds the campaign")
		}
		return Campaign{}, apperr.New(apperr.VersionConflict, "the campaign changed since it was read")
	}
	if err != nil {
		return Campaign{}, fmt.Errorf("edit campaign: %w", err)
	}
	return c, nil
}

// lease is what a generation works on, read in the statement that took the
// lease: nothing can change it while the lease and the version hold.
type lease struct {
	brief            string
	channels         []string
	cta              *string
	segmentVersionID *string
	languages        []string
	ab               bool
}

// acquireLease takes the generation lease (R33d) at the version the client
// saw, if the status allows editing and no live lease exists.
func acquireLease(ctx context.Context, q Query, id string, version int, token string) (lease, error) {
	var l lease
	err := q.QueryRow(ctx, `UPDATE campaigns
		SET gen_lease_token = $3, gen_lease_until = clock.app_now() + make_interval(secs => $4)
		WHERE id = $1 AND version = $2 AND status = ANY($5::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
		RETURNING brief, channels, cta_url, segment_version_id::text, content_languages, ab_test`, id, version, token, LeaseDuration, fromStates(Edit)).
		Scan(&l.brief, &l.channels, &l.cta, &l.segmentVersionID, &l.languages, &l.ab)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, q, id, version, Edit); err != nil {
			return lease{}, err
		}
		return lease{}, apperr.New(apperr.GenerationInProgress, "a generation is already running for this campaign")
	}
	if err != nil {
		return lease{}, fmt.Errorf("acquire generation lease: %w", err)
	}
	return l, nil
}

// releaseLease frees the lease if this generation still holds it.
func releaseLease(ctx context.Context, q Query, id, token string) error {
	var released string
	err := q.QueryRow(ctx, `UPDATE campaigns SET gen_lease_token = NULL, gen_lease_until = NULL
		WHERE id = $1 AND gen_lease_token = $2 RETURNING id::text`, id, token).Scan(&released)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("release generation lease: %w", err)
	}
	return nil
}

// diagnose explains a CAS miss: unknown campaign, stale version (S7) or a
// status that does not allow the action (R34b). It returns nil when version
// and status match, i.e. another condition of the CAS failed.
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
	if Status(status) == Scheduled && !Allowed(Scheduled, a) {
		// D28: a planned campaign is not edited or sent at once.
		return apperr.New(apperr.CampaignScheduled, "the campaign is scheduled; cancel the plan first")
	}
	if !Allowed(Status(status), a) {
		return apperr.New(apperr.InvalidTransition, "the action is not allowed in this status").
			With("status", status).With("action", string(a))
	}
	return nil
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
	LLM       *LLMInfo          `json:"llm,omitempty"`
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
	var (
		v                            SegmentVersion
		attempt                      *int
		provider, model, servedModel *string
		fallbackUsed                 *bool
	)
	err := q.QueryRow(ctx,
		`SELECT sv.id::text, sv.seq, sv.source, sv.llm_call_id::text, sv.rule, sv.counts, sv.warnings, sv.created_at,
		        lc.attempt, lc.provider, lc.model, lc.served_model, lc.fallback_used
		 FROM segment_versions sv LEFT JOIN llm_calls lc ON lc.id = sv.llm_call_id
		 WHERE sv.id = $1`, id).
		Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Rule, &v.Counts, &v.Warnings, &v.CreatedAt,
			&attempt, &provider, &model, &servedModel, &fallbackUsed)
	if err != nil {
		return SegmentVersion{}, fmt.Errorf("read segment version: %w", err)
	}
	if attempt != nil {
		// The accepted call is the run's last: its number is the attempt count.
		v.LLM = &LLMInfo{Attempts: *attempt, Provider: deref(provider), Model: deref(model),
			ServedModel: deref(servedModel), FallbackUsed: fallbackUsed != nil && *fallbackUsed}
	}
	return v, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// insertLLMCall records one LLM attempt (R32). Only the raw output, never a
// prompt with personal data, is stored; the output is data for audit. Text
// from the model or the API may carry U+0000, which Postgres text and jsonb
// cannot store: it becomes U+FFFD, so the record never fails on it.
func insertLLMCall(ctx context.Context, q Query, campaignID string, a llm.Attempt) error {
	var issues any
	if len(a.Issues) > 0 {
		clean := make([]map[string]any, len(a.Issues))
		for i, is := range a.Issues {
			m := map[string]any{"path": noNUL(is.Path), "code": is.Code}
			if len(is.Params) > 0 {
				m["params"] = scrubNUL(is.Params)
			}
			clean[i] = m
		}
		issues = clean
	}
	// U+FFFD is three bytes: the raw output is cut again to the limit.
	a.RawOutput = textx.TruncateBytes(noNUL(a.RawOutput), llm.MaxRawOutput)
	a.ServedModel, a.StopReason = noNUL(a.ServedModel), noNUL(a.StopReason)
	a.RefusalCategory, a.ErrorCode = noNUL(a.RefusalCategory), noNUL(a.ErrorCode)
	var id string
	err := q.QueryRow(ctx, `INSERT INTO llm_calls (id, campaign_id, step, run_id, attempt, kind, provider, prompt_version,
			model, served_model, fallback_used, effort, stream, latency_ms, http_status, input_tokens, output_tokens,
			stop_reason, refusal_category, outcome, error_code, validation_errors, raw_output, first_event_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
		RETURNING id::text`,
		a.ID, campaignID, a.Step, a.RunID, a.Number, a.Kind, a.Provider, a.PromptVersion,
		a.Model, nullable(a.ServedModel), a.FallbackUsed, a.Effort, a.Stream, a.Latency.Milliseconds(),
		nullableInt(a.HTTPStatus), nullableInt(int(a.InputTokens)), nullableInt(int(a.OutputTokens)),
		nullable(a.StopReason), nullable(a.RefusalCategory), a.Outcome, nullable(a.ErrorCode), issues,
		nullable(a.RawOutput), firstEventMS(a)).Scan(&id)
	if err != nil {
		return fmt.Errorf("insert llm call: %w", err)
	}
	return nil
}

// firstEventMS is the time to the first streamed byte (R32a); unstreamed
// calls have none.
func firstEventMS(a llm.Attempt) any {
	if !a.Stream || a.FirstEvent <= 0 {
		return nil
	}
	return a.FirstEvent.Milliseconds()
}

func noNUL(s string) string { return strings.ReplaceAll(s, "\x00", "\uFFFD") }

// scrubNUL applies noNUL to every string inside a decoded JSON value.
func scrubNUL(v any) any {
	switch t := v.(type) {
	case string:
		return noNUL(t)
	case []string:
		out := make([]string, len(t))
		for i, s := range t {
			out[i] = noNUL(s)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, x := range t {
			out[i] = scrubNUL(x)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, x := range t {
			out[noNUL(k)] = scrubNUL(x)
		}
		return out
	default:
		return v
	}
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func nullableInt(n int) *int {
	if n == 0 {
		return nil
	}
	return &n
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
	// SendAt is the planned moment of a scheduled campaign (D28).
	SendAt *time.Time `json:"send_at"`
}

func list(ctx context.Context, q Query, limit int, after *cursor, status string) ([]Summary, error) {
	args := []any{limit, status}
	where := "WHERE ($2 = '' OR status = $2)"
	if after != nil {
		args = append(args, after.CreatedAt, after.ID)
		where += " AND (created_at, id) < ($3, $4)"
	}
	rows, err := q.Query(ctx, `SELECT id::text, brief, status, channels, version, created_at, updated_at,
		       CASE WHEN status = 'scheduled' THEN send_at END
		FROM campaigns `+where+` ORDER BY created_at DESC, id DESC LIMIT $1`, args...)
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Summary, error) {
		var (
			s      Summary
			status string
		)
		err := row.Scan(&s.ID, &s.Brief, &status, &s.Channels, &s.Version, &s.CreatedAt, &s.UpdatedAt, &s.SendAt)
		s.Status = Status(status)
		return s, err
	})
}
