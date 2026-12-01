package campaign

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/content"
	"scc/internal/dispatch"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/segment"
	"scc/internal/textx"
)

// ApproveInput is the body of POST /api/campaigns/{id}/approve: the ids of
// the warnings the person accepts and, when there are warnings, the reason
// (R12c, R13g).
type ApproveInput struct {
	Acks []string `json:"acks"`
	Note string   `json:"note"`
}

// Readiness tells whether the campaign can be approved now (R13a, D8): what
// blocks it and which soft warnings approval must accept. It is measured in
// the audience of the moment.
type Readiness struct {
	Ready    bool           `json:"ready"`
	Blockers []Blocker      `json:"blockers"`
	Warnings []ReadyWarning `json:"warnings"`
}

// Blocker is a hard reason approval is refused, with the error it gives.
type Blocker struct {
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
	Errors []BlockerField `json:"errors,omitempty"`
}

// BlockerField is one field error of a blocker (CONTENT_INVALID).
type BlockerField struct {
	Path   string         `json:"path"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// ReadyWarning is a soft finding of the audience or the content that
// approval must accept by its id.
type ReadyWarning struct {
	ID     string         `json:"id"`
	Source string         `json:"source"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}

// Approval is the approval record (R13e): who, when, what was locked and
// which warnings were accepted with which reason.
type Approval struct {
	ApprovedAt       time.Time      `json:"approved_at"`
	ApprovedBy       string         `json:"approved_by"`
	Channels         []string       `json:"channels"`
	SMSFooter        string         `json:"sms_footer"`
	AcceptedWarnings []ReadyWarning `json:"accepted_warnings"`
	Note             *string        `json:"note"`
}

// SendResult is the answer of POST /send: the campaign's new status and the
// frozen audience per approved channel, the messages the worker queues.
// It stays small: the send must answer quickly (R14a); the page reads the
// campaign afterwards.
type SendResult struct {
	ID            string         `json:"id"`
	Status        Status         `json:"status"`
	Version       int            `json:"version"`
	SendStartedAt time.Time      `json:"send_started_at"`
	Queued        map[string]int `json:"queued"`
}

// Actor is the fixed approver of the MVP (Y1, D10).
const Actor = "demo-operator"

// MaxApprovalNote is the longest reason in code points after NFC (R13g).
const MaxApprovalNote = 500

// channelOfField is the channel a content field goes out on; a path of
// another set ("/en/sms_text") goes by its last part.
var channelOfField = map[string]string{
	content.FieldSMS: "sms", content.FieldSubject: "email", content.FieldBody: "email",
}

func channelOfPath(path string) string {
	return channelOfField[path[strings.LastIndex(path, "/")+1:]]
}

// usedSet is the part of a version's sets the campaign writes for (D30), and
// the sets it lacks.
func usedSet(c Campaign, cv *ContentVersion) (content.Set, []string) {
	all := cv.Set()
	used := content.Set{}
	var missing []string
	for _, k := range content.SetKeys(c.ContentLanguages, c.ABTest) {
		if t, ok := all[k]; ok {
			used[k] = t
		} else {
			missing = append(missing, k)
		}
	}
	return used, missing
}

// readiness measures a draft against the audience of now (D8, D22): a
// running generation, a missing audience or content, nobody reachable, or a
// text that no longer fits the longest values block approval; the warnings
// of the audience and of the content must be accepted.
func (s *Service) readiness(ctx context.Context, q Query, c Campaign, seg *SegmentVersion, cv *ContentVersion, env content.Env) (*Readiness, error) {
	r := &Readiness{Blockers: []Blocker{}, Warnings: []ReadyWarning{}}
	if c.GenInProgress {
		r.Blockers = append(r.Blockers, Blocker{Code: apperr.GenerationInProgress})
	}
	if seg == nil {
		r.Blockers = append(r.Blockers, Blocker{Code: apperr.SegmentRequired})
	} else {
		counts, err := segment.Count(ctx, q, seg.Rule)
		if err != nil {
			return nil, err
		}
		reach := 0
		for _, ch := range c.Channels {
			reach += counts.Channel(ch).Reachable
		}
		if reach == 0 {
			r.Blockers = append(r.Blockers, Blocker{Code: apperr.AudienceEmpty})
		}
		for _, w := range segment.Warnings(seg.Rule, counts) {
			r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "segment", Code: w.Code, Params: w.Params})
		}
	}
	if cv == nil {
		r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentRequired})
	} else {
		used, missing := usedSet(c, cv)
		if len(missing) > 0 {
			r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentSetsIncomplete, Params: map[string]any{"missing": missing}})
		}
		if seg != nil {
			_, issues := content.CheckSet(used, env)
			var fields []BlockerField
			for _, is := range issues {
				if slices.Contains(c.Channels, channelOfPath(is.Path)) {
					fields = append(fields, BlockerField{Path: is.Path, Code: is.Code, Params: is.Params})
				}
			}
			if len(fields) > 0 {
				r.Blockers = append(r.Blockers, Blocker{Code: apperr.ContentInvalid, Errors: fields})
			}
		}
		for _, w := range cv.Warnings {
			r.Warnings = append(r.Warnings, ReadyWarning{ID: w.ID, Source: "content", Code: w.Code, Params: w.Params})
		}
	}
	r.Ready = len(r.Blockers) == 0
	return r, nil
}

var blockerMessages = map[string]string{
	apperr.GenerationInProgress:  "a generation is running for this campaign",
	apperr.SegmentRequired:       "the campaign has no audience yet",
	apperr.ContentRequired:       "the campaign has no content yet",
	apperr.AudienceEmpty:         "nobody in the audience can be reached",
	apperr.ContentInvalid:        "the content does not fit the audience of now",
	apperr.ContentSetsIncomplete: "the content lacks a text set the campaign writes for",
}

func (b Blocker) err() error {
	e := apperr.New(b.Code, blockerMessages[b.Code])
	if len(b.Errors) > 0 {
		fields := make([]apperr.Field, len(b.Errors))
		for i, f := range b.Errors {
			fields[i] = apperr.Field{Path: f.Path, Code: f.Code, Params: f.Params}
		}
		e = e.WithFields(fields)
	}
	return e
}

// Approve locks a draft for sending (R13, D8) at the version the person saw:
// the audience and content versions, the channel set, the SMS footer of now
// and the content digest; the accepted warnings and the reason go into the
// record. Approval does not change the version (architecture §4); a later
// edit drops it.
func (s *Service) Approve(ctx context.Context, tx pgx.Tx, id string, version int, in ApproveInput) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	// The schema counted the reason as sent; NFC can make it longer (Y4).
	note := textx.TrimSpace(textx.NFC(in.Note))
	if n := textx.Len(note); n > MaxApprovalNote {
		return Detail{}, apperr.New(apperr.ValidationFailed, "the request body is invalid").WithFields([]apperr.Field{
			{Path: "/note", Code: jsonx.CodeOutOfRange, Params: map[string]any{"max": MaxApprovalNote, "length": n}}})
	}
	if err := diagnose(ctx, tx, id, version, Approve); err != nil {
		return Detail{}, err
	}
	d, err := s.detail(ctx, tx, id)
	if err != nil {
		return Detail{}, err
	}
	r := d.Readiness
	if r == nil {
		return Detail{}, fmt.Errorf("approve: no readiness for status %s", d.Status)
	}
	if !r.Ready {
		return Detail{}, r.Blockers[0].err()
	}
	missing := []string{}
	for _, w := range r.Warnings {
		if !slices.Contains(in.Acks, w.ID) {
			missing = append(missing, w.ID)
		}
	}
	if len(missing) > 0 {
		return Detail{}, apperr.New(apperr.WarningsNotAccepted, "every warning must be accepted").With("missing", missing)
	}
	if len(r.Warnings) > 0 && note == "" {
		return Detail{}, apperr.New(apperr.ApprovalNoteRequired, "accepting warnings needs a reason")
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	accepted, err := json.Marshal(r.Warnings)
	if err != nil {
		return Detail{}, err
	}
	digest, err := approvalDigest(d, s.messages.SMSFooter)
	if err != nil {
		return Detail{}, err
	}
	var got string
	err = tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, approved_version = version,
		approved_segment_version_id = segment_version_id, approved_content_version_id = content_version_id,
		approved_channels = channels, approved_sms_footer = $4, approved_digest = $5, accepted_warnings = $6::jsonb,
		approved_by = $7, approved_at = clock.app_now(), approval_note = $8, updated_at = clock.app_now()
		WHERE id = $1 AND version = $2 AND status = ANY($9::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
		  AND segment_version_id = $10 AND content_version_id = $11
		RETURNING id::text`,
		id, version, string(Target(Approve)), s.messages.SMSFooter, digest, accepted,
		Actor, notePtr, fromStates(Approve), d.Segment.ID, d.Content.ID).Scan(&got)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, tx, id, version, Approve); err != nil {
			return Detail{}, err
		}
		return Detail{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
	}
	if err != nil {
		return Detail{}, fmt.Errorf("approve campaign: %w", err)
	}
	return s.detail(ctx, tx, id)
}

// approvalDigest is the SHA-256 of what approval locks (architecture §4.2):
// brief, channels, link, SMS footer, the audience and content versions and
// the content's own digest.
func approvalDigest(d Detail, footer string) (string, error) {
	b, err := json.Marshal(struct {
		Brief            string   `json:"brief"`
		Channels         []string `json:"channels"`
		CTAURL           *string  `json:"cta_url"`
		SMSFooter        string   `json:"sms_footer"`
		SegmentVersionID string   `json:"segment_version_id"`
		ContentVersionID string   `json:"content_version_id"`
		ContentDigest    string   `json:"content_digest"`
		// Languages beyond Turkish (D30); absent for a Turkish-only
		// campaign, so its digest is the one it always had.
		Languages []string `json:"content_languages,omitempty"`
		ABTest    bool     `json:"ab_test,omitempty"`
	}{d.Brief, d.Channels, d.CTAURL, textx.NFC(footer), d.Segment.ID, d.Content.ID, contentDigest(d), extraLanguages(d.ContentLanguages), d.ABTest})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func contentDigest(d Detail) string {
	used, _ := usedSet(d.Campaign, d.Content)
	return content.DigestSet(used)
}

func extraLanguages(langs []string) []string {
	if len(langs) <= 1 {
		return nil
	}
	return langs
}

// Send starts an approved campaign in one transaction (D13, D24): approved
// → sending at the version the person saw, and per approved channel the
// audience of that moment frozen as a list (Y5): the reachable people, one
// per address. Nobody reachable rolls it back (R4e). The worker creates the
// messages from the lists afterwards (Expand), so the answer stays small
// whatever the audience (R14a).
func (s *Service) Send(ctx context.Context, tx pgx.Tx, id string, version int) (SendResult, error) {
	if !ids.Valid(id) {
		return SendResult{}, notFound()
	}
	var (
		segID    string
		channels []string
		asOf     time.Time
	)
	// A plan that did not start earlier leaves nothing behind (D28): no
	// planned moment, so no delay on the dashboard.
	err := tx.QueryRow(ctx, `UPDATE campaigns SET status = $3, send_started_at = clock.app_now(), updated_at = clock.app_now(),
		send_at = NULL, schedule_estimate = NULL, schedule_failure = NULL
		WHERE id = $1 AND version = $2 AND status = ANY($4::text[])
		  AND (gen_lease_until IS NULL OR gen_lease_until <= clock.app_now())
		RETURNING approved_segment_version_id::text, approved_channels, send_started_at`,
		id, version, string(Target(Send)), fromStates(Send)).Scan(&segID, &channels, &asOf)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := diagnose(ctx, tx, id, version, Send); err != nil {
			return SendResult{}, err
		}
		return SendResult{}, apperr.New(apperr.GenerationInProgress, blockerMessages[apperr.GenerationInProgress])
	}
	if err != nil {
		return SendResult{}, fmt.Errorf("start sending: %w", err)
	}
	queued, total, err := freezeAudiences(ctx, tx, id, segID, channels, asOf)
	if err != nil {
		return SendResult{}, err
	}
	if total == 0 {
		return SendResult{}, apperr.New(apperr.AudienceEmpty, blockerMessages[apperr.AudienceEmpty])
	}
	return SendResult{ID: id, Status: Target(Send), Version: version, SendStartedAt: asOf, Queued: queued}, nil
}

// freezeAudiences freezes, per approved channel, the reachable audience of
// asOf (Y5, D24): Send and a scheduled start (D28) do the same.
func freezeAudiences(ctx context.Context, tx pgx.Tx, id, segID string, channels []string, asOf time.Time) (map[string]int, int, error) {
	seg, err := getSegmentVersion(ctx, tx, segID)
	if err != nil {
		return nil, 0, err
	}
	queued, total := map[string]int{}, 0
	for _, ch := range segment.Channels {
		if !slices.Contains(channels, ch.Name) {
			continue
		}
		n, err := dispatch.Freeze(ctx, tx, id, ch, seg.Rule, asOf)
		if err != nil {
			return nil, 0, err
		}
		queued[ch.Name] = n
		total += n
	}
	return queued, total, nil
}
