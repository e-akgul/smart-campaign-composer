package segment

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Querier is satisfied by pgxpool.Pool, pgx.Conn and pgx.Tx.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Excluded explains why matched users do not receive a message on a channel
// (R4a). Every matched user lands in exactly one bucket:
// matched = reachable + no_consent + invalid_contact + duplicate_address.
type Excluded struct {
	NoConsent        int `json:"no_consent"`
	InvalidContact   int `json:"invalid_contact"`
	DuplicateAddress int `json:"duplicate_address"`
}

// ChannelCounts is the audience of one channel.
type ChannelCounts struct {
	Reachable int      `json:"reachable"`
	Excluded  Excluded `json:"excluded"`
}

// Counts is the audience of a rule at AsOf.
type Counts struct {
	AsOf       time.Time     `json:"as_of"`
	TotalUsers int           `json:"total_users"`
	Matched    int           `json:"matched"`
	SMS        ChannelCounts `json:"sms"`
	Email      ChannelCounts `json:"email"`
}

// Channel returns the counts of a channel by name.
func (c Counts) Channel(name string) ChannelCounts {
	if name == "email" {
		return c.Email
	}
	return c.SMS
}

// Count computes the audience of r in one statement, at clock.app_now().
func Count(ctx context.Context, q Querier, r Rule) (Counts, error) {
	var c Counts
	if err := q.QueryRow(ctx, "SELECT clock.app_now()").Scan(&c.AsOf); err != nil {
		return c, fmt.Errorf("read clock: %w", err)
	}
	b := &Builder{}
	where := Where(b, r, c.AsOf)
	sql := `WITH m AS (SELECT u.sms_consent, u.email_consent, u.phone_e164, u.email_norm FROM users u WHERE ` + where + `)
SELECT (SELECT count(*) FROM users), count(*),
       count(*) FILTER (WHERE sms_consent IS NOT TRUE),
       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NULL),
       count(*) FILTER (WHERE sms_consent IS TRUE AND phone_e164 IS NOT NULL),
       count(DISTINCT phone_e164) FILTER (WHERE sms_consent IS TRUE),
       count(*) FILTER (WHERE email_consent IS NOT TRUE),
       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NULL),
       count(*) FILTER (WHERE email_consent IS TRUE AND email_norm IS NOT NULL),
       count(DISTINCT email_norm) FILTER (WHERE email_consent IS TRUE)
FROM m`
	var smsWithAddress, emailWithAddress int
	err := q.QueryRow(ctx, sql, b.Args()...).Scan(&c.TotalUsers, &c.Matched,
		&c.SMS.Excluded.NoConsent, &c.SMS.Excluded.InvalidContact, &smsWithAddress, &c.SMS.Reachable,
		&c.Email.Excluded.NoConsent, &c.Email.Excluded.InvalidContact, &emailWithAddress, &c.Email.Reachable)
	if err != nil {
		return c, fmt.Errorf("count audience: %w", err)
	}
	c.SMS.Excluded.DuplicateAddress = smsWithAddress - c.SMS.Reachable
	c.Email.Excluded.DuplicateAddress = emailWithAddress - c.Email.Reachable
	return c, nil
}

// Warning is a soft rule finding; approval needs it acknowledged (R13g).
type Warning struct {
	ID     string         `json:"id"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Warning codes of the audience step.
const (
	WarnUnmapped = "UNMAPPED_CRITERIA" // R2c
	WarnBroad    = "BROAD_AUDIENCE"    // R3e
)

// Warnings returns the soft findings of a rule and its counts.
func Warnings(r Rule, c Counts) []Warning {
	out := []Warning{}
	if len(r.Unmapped) > 0 {
		out = append(out, Warning{ID: WarnUnmapped, Code: WarnUnmapped, Params: map[string]any{"items": r.Unmapped}})
	}
	if c.TotalUsers > 0 && c.Matched*2 > c.TotalUsers {
		out = append(out, Warning{ID: WarnBroad, Code: WarnBroad, Params: map[string]any{"matched": c.Matched, "total": c.TotalUsers}})
	}
	return out
}
