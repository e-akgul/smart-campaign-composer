package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"scc/internal/content"
	"scc/internal/segment"
)

// RenderConfig is what rendering needs beyond the approved content.
type RenderConfig struct {
	PublicBaseURL  string
	UnsubscribeKey string
}

// Ready is a prepared message: the exact request body it is sent with.
type Ready struct {
	Leased
	Payload []byte
}

// Settle is a leased message that is not sent again; the provider's record
// of its key decides how it ends (D4): it crashed too often (S38), or its
// recipient withdrew after an attempt the provider may have accepted. Skip
// is the skip reason for when the provider has no record of it.
type Settle struct {
	Leased
	Skip string
}

// add counts n messages.
func (e Ended) add(status, reason string, n int) {
	if n > 0 {
		e[[2]string{status, reason}] += n
	}
}

// Ended counts messages Prepare finished without a send, by status and
// reason, once their write committed (metrics, D25).
type Ended map[[2]string]int

// Prepare re-checks consent and contact (R6c, S36), renders what is not
// rendered yet from the approved content, the values of the send and the
// frozen footer (R13d, Y4) and stores it once (D3, S21), then builds the
// request bodies. Messages that crashed too often are returned apart: they
// are not sent again (S38). Skips, render failures and renders are written
// under the lease token.
func Prepare(ctx context.Context, db DB, token string, batch []Leased, rc RenderConfig) (ready []Ready, settle []Settle, ended Ended, err error) {
	ended = Ended{}
	var check []Leased
	for _, m := range batch {
		if m.CrashCount >= 5 {
			settle = append(settle, Settle{Leased: m})
			continue
		}
		check = append(check, m)
	}
	if len(check) == 0 {
		return nil, settle, nil, nil
	}
	ids := make([]string, len(check))
	for i, m := range check {
		ids[i] = m.ID
	}
	sms, email := segment.Channels[0], segment.Channels[1]
	rows, err := db.Query(ctx, `SELECT m.id::text,
		CASE m.channel WHEN 'sms' THEN `+sms.Consent+` IS TRUE ELSE `+email.Consent+` IS TRUE END,
		CASE m.channel WHEN 'sms' THEN `+sms.Address+` ELSE `+email.Address+` END,
		m.vars,
		CASE WHEN m.variant = 'tr' THEN cv.sms_text ELSE cv.variants -> m.variant ->> 'sms_text' END,
		CASE WHEN m.variant = 'tr' THEN cv.email_subject ELSE cv.variants -> m.variant ->> 'email_subject' END,
		CASE WHEN m.variant = 'tr' THEN cv.email_body ELSE cv.variants -> m.variant ->> 'email_body' END,
		c.approved_sms_footer, c.cta_url, m.variant
		FROM messages m JOIN users u ON u.id = m.user_id JOIN campaigns c ON c.id = m.campaign_id
		JOIN content_versions cv ON cv.id = m.content_version_id
		WHERE m.id = ANY($1::uuid[]) AND m.lease_token = $2::uuid AND m.status = 'in_flight'`, ids, token)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("prepare: %w", err)
	}
	type info struct {
		consent bool
		address *string
		vars    map[string]string
		tpl     content.Content
		// missing: the message's set is not in the version (D30); the
		// database refuses incomplete sets and Enqueue picks only sets that
		// exist, so this does not happen; if it did, the message fails
		// rather than going out in another language.
		missing bool
		footer  *string
		cta     *string
		variant string
	}
	infos := map[string]info{}
	for rows.Next() {
		var (
			id string
			i  info
		)
		var sms, subject, body *string
		if err := rows.Scan(&id, &i.consent, &i.address, &i.vars, &sms, &subject, &body,
			&i.footer, &i.cta, &i.variant); err != nil {
			rows.Close()
			return nil, nil, nil, fmt.Errorf("prepare: %w", err)
		}
		if sms == nil || subject == nil || body == nil {
			i.missing = true
		} else {
			i.tpl = content.Content{SMSText: *sms, EmailSubject: *subject, EmailBody: *body}
		}
		infos[id] = i
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("prepare: %w", err)
	}

	var (
		skipIDs, skipReasons []string
		limitIDs             []string
		renderIDs            []string
		renders              [][]byte
	)
	for _, m := range check {
		i, ok := infos[m.ID]
		if !ok {
			continue // the lease was lost meanwhile
		}
		skip := ""
		switch {
		case !i.consent:
			skip = "no_consent"
		case i.address == nil || *i.address != m.Address:
			skip = "invalid_contact"
		}
		if skip != "" {
			// Not sent again either way. After an attempt the provider may
			// have accepted, its record decides between sent and skipped
			// (D4): the dashboard must not say skipped for a message that
			// went out.
			if m.Ambiguous {
				settle = append(settle, Settle{Leased: m, Skip: skip})
			} else {
				skipIDs, skipReasons = append(skipIDs, m.ID), append(skipReasons, skip)
			}
			continue
		}
		rendered := m.Rendered
		if rendered == nil && i.missing {
			limitIDs = append(limitIDs, m.ID)
			continue
		}
		if rendered == nil {
			footer := ""
			if i.footer != nil {
				footer = *i.footer
			}
			unsubscribe := ""
			if m.Channel == "email" {
				unsubscribe = content.UnsubscribeURL(rc.PublicBaseURL, rc.UnsubscribeKey, m.ID)
			}
			// The message's own set and language (D30).
			r, err := content.MessageLang(m.Channel, i.tpl, i.vars, footer, i.cta, unsubscribe, content.LangOf(i.variant))
			if err == nil {
				rendered, err = encode(r)
			}
			// A message that cannot be rendered fails on its own (render
			// limit): it does not send the whole batch back again and
			// again (audit, group 1).
			if err != nil {
				limitIDs = append(limitIDs, m.ID)
				continue
			}
			renderIDs, renders = append(renderIDs, m.ID), append(renders, rendered)
		}
		payload, err := body(m.Address, rendered)
		if err != nil {
			limitIDs = append(limitIDs, m.ID)
			continue
		}
		ready = append(ready, Ready{Leased: m, Payload: payload})
	}

	if len(skipIDs) > 0 {
		rows, err := db.Query(ctx, `UPDATE messages m SET status = $4, reason = v.reason, lease_token = NULL,
			updated_at = clock.app_now()
			FROM unnest($1::uuid[], $2::text[]) v(id, reason)
			WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = ANY($5::text[])
			RETURNING m.reason`,
			skipIDs, skipReasons, token, string(Target(ActSkip)), sources(ActSkip))
		if err != nil {
			return nil, nil, nil, fmt.Errorf("skip: %w", err)
		}
		reasons, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, nil, ended, fmt.Errorf("skip: %w", err)
		}
		for _, r := range reasons {
			ended.add(string(Target(ActSkip)), r, 1)
		}
	}
	if len(limitIDs) > 0 {
		tag, err := db.Exec(ctx, `UPDATE messages SET status = $3, reason = 'render_limit', lease_token = NULL,
			updated_at = clock.app_now()
			WHERE id = ANY($1::uuid[]) AND lease_token = $2::uuid AND status = ANY($4::text[])`,
			limitIDs, token, string(Target(ActFail)), sources(ActFail))
		if err != nil {
			return nil, nil, ended, fmt.Errorf("render limit: %w", err)
		}
		ended.add(string(Target(ActFail)), "render_limit", int(tag.RowsAffected()))
	}
	if len(renderIDs) > 0 {
		stored, err := db.Query(ctx, `UPDATE messages m SET rendered = v.r, updated_at = clock.app_now()
			FROM unnest($1::uuid[], $2::jsonb[]) v(id, r)
			WHERE m.id = v.id AND m.lease_token = $3::uuid AND m.status = 'in_flight' AND m.rendered IS NULL
			RETURNING m.id::text`, renderIDs, renders, token)
		if err != nil {
			return nil, nil, ended, fmt.Errorf("store renders: %w", err)
		}
		kept, err := pgx.CollectRows(stored, pgx.RowTo[string])
		if err != nil {
			return nil, nil, ended, fmt.Errorf("store renders: %w", err)
		}
		// Only what is stored goes out: a lost lease drops its render.
		keep := map[string]bool{}
		for _, id := range kept {
			keep[id] = true
		}
		fresh := map[string]bool{}
		for _, id := range renderIDs {
			fresh[id] = true
		}
		out := ready[:0]
		for _, r := range ready {
			if !fresh[r.ID] || keep[r.ID] {
				out = append(out, r)
			}
		}
		ready = out
	}
	return ready, settle, ended, nil
}

// encode is the stored form of a rendered message (the rendered column).
func encode(r content.Rendered) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(r); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// body is the request body: the address and the rendered fields, always in
// the same order, so every attempt sends the same bytes (D3).
func body(to string, rendered []byte) ([]byte, error) {
	var r content.Rendered
	if err := json.Unmarshal(rendered, &r); err != nil {
		return nil, fmt.Errorf("rendered message: %w", err)
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(struct {
		To      string `json:"to"`
		Text    string `json:"text,omitempty"`
		Subject string `json:"subject,omitempty"`
		Body    string `json:"body,omitempty"`
	}{to, r.Text, r.Subject, r.Body})
	if err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}
