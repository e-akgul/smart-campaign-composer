package dispatch

import (
	"context"
	"fmt"
	"time"
)

// Finish is the result write of a leased message.
type Finish struct {
	ID, Token    string
	Status       Status // Sent, Retry, Failed or Skipped
	Reason       string // failed or skipped reason
	Attempted    bool   // closes an attempt made under this lease
	Ambiguous    bool
	ProviderID   string
	Delay        time.Duration // retry delay
	Since        time.Duration // from the request start to now: started_at
	Latency      time.Duration
	HTTPStatus   int
	Outcome      string // send_attempts outcome
	ProviderCode string
	LastError    string
	CampaignID   string // for logs only (R38b)
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Apply writes a result in one statement guarded by the lease token (S15):
// the message's new status and, when an attempt was made, its record in
// send_attempts with the attempt number the message now has (R17d). A false
// result means the lease was lost: nothing was written (D1).
func Apply(ctx context.Context, db DB, f Finish) (bool, error) {
	a, ok := resultAction[f.Status]
	if !ok {
		return false, fmt.Errorf("write result: %q is not a result status", f.Status)
	}
	var httpStatus *int
	if f.HTTPStatus != 0 {
		httpStatus = &f.HTTPStatus
	}
	reason := nullable(f.Reason)
	if f.Status != Failed && f.Status != Skipped {
		reason = nil
	}
	var n int
	err := db.QueryRow(ctx, `WITH upd AS (
		UPDATE messages SET status = $3, reason = $4, lease_token = NULL,
			attempts = attempts + CASE WHEN $5 THEN 1 ELSE 0 END,
			ambiguous = ambiguous OR $6,
			provider_message_id = CASE WHEN $3 = 'sent' THEN $7 END,
			sent_at = CASE WHEN $3 = 'sent' THEN clock.app_now() END,
			next_attempt_at = CASE WHEN $3 = 'retry' THEN clock.app_now() + $8::bigint * interval '1 microsecond'
			                       ELSE next_attempt_at END,
			first_attempt_at = CASE WHEN $5 THEN coalesce(first_attempt_at, clock.app_now() - $9::bigint * interval '1 microsecond')
			                        ELSE first_attempt_at END,
			last_error = $10, updated_at = clock.app_now()
		WHERE id = $1::uuid AND lease_token = $2::uuid AND status = ANY($15::text[])
		RETURNING id, campaign_id, channel, attempts),
	ins AS (
		INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status,
			outcome, provider_code)
		SELECT id, attempts, campaign_id, channel, clock.app_now() - $9::bigint * interval '1 microsecond', $11, $12, $13, $14
		FROM upd WHERE $5
		RETURNING 1)
	SELECT (SELECT count(*) FROM upd)::int`,
		f.ID, f.Token, string(Target(a)), reason, f.Attempted, f.Ambiguous, nullable(f.ProviderID),
		f.Delay.Microseconds(), f.Since.Microseconds(), nullable(f.LastError),
		f.Latency.Milliseconds(), httpStatus, nullable(f.Outcome), nullable(f.ProviderCode), sources(a)).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("write result: %w", err)
	}
	return n == 1, nil
}
