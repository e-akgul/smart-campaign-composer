package campaign

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/content"
	"scc/internal/segment"
	"scc/internal/textx"
)

// The audience queries below use the segment compiler's condition (bound
// parameters only, D5) and a channel's reachability filter, the same pair
// the counts and the send use.

func appNow(ctx context.Context, q Query) (time.Time, error) {
	var t time.Time
	if err := q.QueryRow(ctx, "SELECT clock.app_now()").Scan(&t); err != nil {
		return t, fmt.Errorf("read clock: %w", err)
	}
	return t, nil
}

// variableBounds is the longest value of every variable among the people a
// channel reaches (Y4).
func variableBounds(ctx context.Context, q Query, r segment.Rule, ch segment.Channel) (content.Bounds, error) {
	asOf, err := appNow(ctx, q)
	if err != nil {
		return nil, err
	}
	b := &segment.Builder{}
	where := segment.Where(b, r, asOf)
	var first, last, city int
	err = q.QueryRow(ctx, `SELECT coalesce(max(char_length(u.first_name)), 0), coalesce(max(char_length(u.last_name)), 0),
		coalesce(max(char_length(ct.display)), 0)
		FROM users u LEFT JOIN cities ct ON ct.code = u.city_code
		WHERE `+where+` AND `+ch.Reachable(), b.Args()...).Scan(&first, &last, &city)
	if err != nil {
		return nil, fmt.Errorf("variable bounds: %w", err)
	}
	return content.Bounds{"first_name": first, "last_name": last, "city": city}, nil
}

// longestValues are the values of the worst case: the longest of each
// variable in a channel's audience, or "" where the fallback is longer (an
// empty value renders as the fallback).
func longestValues(ctx context.Context, q Query, r segment.Rule, ch segment.Channel) (map[string]string, error) {
	asOf, err := appNow(ctx, q)
	if err != nil {
		return nil, err
	}
	b := &segment.Builder{}
	longest := func(expr, join string) string {
		return `coalesce((SELECT ` + expr + ` FROM users u ` + join + ` WHERE ` + segment.Where(b, r, asOf) +
			` AND ` + ch.Reachable() + ` ORDER BY char_length(` + expr + `) DESC, u.id LIMIT 1), '')`
	}
	sql := `SELECT ` + longest("u.first_name", "") + `, ` + longest("u.last_name", "") + `, ` +
		longest("ct.display", "JOIN cities ct ON ct.code = u.city_code")
	var first, last, city string
	if err := q.QueryRow(ctx, sql, b.Args()...).Scan(&first, &last, &city); err != nil {
		return nil, fmt.Errorf("longest values: %w", err)
	}
	values := map[string]string{"first_name": first, "last_name": last, "city": city}
	for _, v := range content.Variables {
		if textx.Len(values[v.Name]) < textx.Len(v.Fallback) {
			values[v.Name] = ""
		}
	}
	return values, nil
}

func reachableOn(channels []string) string {
	var parts []string
	for _, name := range channels {
		if ch, ok := segment.ChannelByName(name); ok {
			parts = append(parts, "("+ch.Reachable()+")")
		}
	}
	return "(" + strings.Join(parts, " OR ") + ")"
}

// recipients are the first 20 people the campaign reaches, for the preview
// picker; only names, no address.
func recipients(ctx context.Context, q Query, r segment.Rule, channels []string) ([]Recipient, error) {
	asOf, err := appNow(ctx, q)
	if err != nil {
		return nil, err
	}
	b := &segment.Builder{}
	where := segment.Where(b, r, asOf)
	rows, err := q.Query(ctx, `SELECT u.id, u.first_name, u.last_name FROM users u
		WHERE `+where+` AND `+reachableOn(channels)+` ORDER BY u.id LIMIT 20`, b.Args()...)
	if err != nil {
		return nil, fmt.Errorf("preview recipients: %w", err)
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Recipient, error) {
		var p Recipient
		err := row.Scan(&p.ID, &p.FirstName, &p.LastName)
		return p, err
	})
}

type recipientRow struct {
	values     map[string]string
	sms, email bool
	language   string
}

// recipient reads one person of the audience; anyone else is not found.
func recipient(ctx context.Context, q Query, r segment.Rule, c Campaign, userID int64) (recipientRow, error) {
	asOf, err := appNow(ctx, q)
	if err != nil {
		return recipientRow{}, err
	}
	b := &segment.Builder{}
	where := segment.Where(b, r, asOf)
	uid := b.Arg(userID)
	var (
		first, last, city, lang string
		sms, email              bool
	)
	err = q.QueryRow(ctx, `SELECT u.first_name, u.last_name, coalesce(ct.display, ''),
		(`+smsChannel.Reachable()+`), (`+emailChannel.Reachable()+`), u.language
		FROM users u LEFT JOIN cities ct ON ct.code = u.city_code
		WHERE u.id = `+uid+` AND `+where, b.Args()...).Scan(&first, &last, &city, &sms, &email, &lang)
	notInAudience := apperr.New(apperr.NotFound, "the recipient is not in the campaign's audience")
	if errors.Is(err, pgx.ErrNoRows) {
		return recipientRow{}, notInAudience
	}
	if err != nil {
		return recipientRow{}, fmt.Errorf("preview recipient: %w", err)
	}
	row := recipientRow{
		values:   map[string]string{"first_name": first, "last_name": last, "city": city},
		language: lang,
		sms:      sms && contains(c.Channels, "sms"),
		email:    email && contains(c.Channels, "email"),
	}
	if !row.sms && !row.email {
		return recipientRow{}, notInAudience
	}
	return row, nil
}

// insertContentVersion appends a version; the caller's edit holds the row
// lock, so seq cannot collide. warnings are the ones of this moment (audit).
func insertContentVersion(ctx context.Context, tx pgx.Tx, campaignID string, v *ContentVersion, warnings []content.Warning) error {
	v.Digest = content.DigestSet(v.Set())
	variants := v.Variants
	if variants == nil {
		variants = map[string]content.Content{}
	}
	err := tx.QueryRow(ctx,
		`INSERT INTO content_versions (id, campaign_id, seq, sms_text, email_subject, email_body, source, llm_call_id, warnings, digest, variants)
		 SELECT $1, $2, coalesce(max(seq), 0) + 1, $3, $4, $5, $6, $7, $8, $9, $10 FROM content_versions WHERE campaign_id = $2
		 RETURNING seq, created_at`,
		v.ID, campaignID, v.Content.SMSText, v.Content.EmailSubject, v.Content.EmailBody, v.Source, v.LLMCallID,
		warnings, v.Digest, variants).Scan(&v.Seq, &v.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert content version: %w", err)
	}
	return nil
}

func getContentVersion(ctx context.Context, q Query, id string) (ContentVersion, error) {
	var (
		v                            ContentVersion
		attempt                      *int
		provider, model, servedModel *string
		fallbackUsed                 *bool
	)
	err := q.QueryRow(ctx,
		`SELECT cv.id::text, cv.seq, cv.source, cv.llm_call_id::text, cv.sms_text, cv.email_subject, cv.email_body,
		        cv.digest, cv.created_at, lc.attempt, lc.provider, lc.model, lc.served_model, lc.fallback_used, cv.variants
		 FROM content_versions cv LEFT JOIN llm_calls lc ON lc.id = cv.llm_call_id
		 WHERE cv.id = $1`, id).
		Scan(&v.ID, &v.Seq, &v.Source, &v.LLMCallID, &v.Content.SMSText, &v.Content.EmailSubject, &v.Content.EmailBody,
			&v.Digest, &v.CreatedAt, &attempt, &provider, &model, &servedModel, &fallbackUsed, &v.Variants)
	if err != nil {
		return ContentVersion{}, fmt.Errorf("read content version: %w", err)
	}
	if attempt != nil {
		v.LLM = &LLMInfo{Attempts: *attempt, Provider: deref(provider), Model: deref(model),
			ServedModel: deref(servedModel), FallbackUsed: fallbackUsed != nil && *fallbackUsed}
	}
	return v, nil
}
