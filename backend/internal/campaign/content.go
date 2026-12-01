package campaign

import (
	"context"
	"crypto/md5" //nolint:gosec // a bucket, not a secret: the same hash as the SQL split
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
	"scc/internal/content"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/segment"
	"scc/internal/textx"
)

// MessageConfig is what rendering needs beyond the campaign: the SMS footer
// (Y25) and the unsubscribe link (D15).
type MessageConfig struct {
	SMSFooter      string
	PublicBaseURL  string
	UnsubscribeKey string
}

// ContentMaxTokens bounds the content answer, thinking included (phase 4
// plan, decision 6).
const ContentMaxTokens = 64000

// ContentVersion is one immutable content_versions row. Warnings are computed
// against the current brief and link whenever the campaign is read; the row
// keeps the ones of its own time for audit.
type ContentVersion struct {
	ID        string          `json:"id"`
	Seq       int             `json:"seq"`
	Source    string          `json:"source"`
	LLMCallID *string         `json:"-"`
	Content   content.Content `json:"content"`
	// Variants are the other text sets (D30): "en" for English speakers.
	Variants map[string]content.Content `json:"variants"`
	Warnings []content.Warning          `json:"warnings"`
	Lengths  ContentLengths             `json:"lengths"`
	// VariantLengths are the worst-case lengths of the other sets.
	VariantLengths map[string]ContentLengths `json:"variant_lengths,omitempty"`
	Digest         string                    `json:"digest"`
	LLM            *LLMInfo                  `json:"llm,omitempty"`
	CreatedAt      time.Time                 `json:"created_at"`
}

// Set is every text set of the version, the Turkish one under "tr".
func (v ContentVersion) Set() content.Set {
	s := content.Set{content.SetTR: v.Content}
	for k, c := range v.Variants {
		s[k] = c
	}
	return s
}

// ContentLengths are the worst-case lengths of the three texts (Y4).
type ContentLengths struct {
	SMS     int `json:"sms"`
	Subject int `json:"subject"`
	Body    int `json:"body"`
}

// ContentEnv tells the editor how the server measures (Y4): the footer and,
// per channel, the longest value of each variable in the audience.
type ContentEnv struct {
	SMSFooter string             `json:"sms_footer"`
	Variables []content.Variable `json:"variables"`
	// VariablesByLanguage are the variables with each language's fallbacks
	// (D30): the editor measures the English set with the English ones.
	VariablesByLanguage map[string][]content.Variable `json:"variables_by_language"`
	Bounds              struct {
		SMS   content.Bounds `json:"sms"`
		Email content.Bounds `json:"email"`
	} `json:"bounds"`
}

func newContentEnv(env content.Env) *ContentEnv {
	e := &ContentEnv{SMSFooter: env.Footer, Variables: content.Variables, VariablesByLanguage: map[string][]content.Variable{}}
	for _, l := range content.Languages {
		e.VariablesByLanguage[l] = content.VariablesFor(l)
	}
	e.Bounds.SMS, e.Bounds.Email = env.SMS, env.Email
	return e
}

var (
	smsChannel, _   = segment.ChannelByName("sms")
	emailChannel, _ = segment.ChannelByName("email")
)

// contentEnv measures the audience of a rule: the longest value of every
// variable among the people each channel reaches (Y4).
func (s *Service) contentEnv(ctx context.Context, q Query, r segment.Rule) (content.Env, error) {
	sms, err := variableBounds(ctx, q, r, smsChannel)
	if err != nil {
		return content.Env{}, err
	}
	email, err := variableBounds(ctx, q, r, emailChannel)
	if err != nil {
		return content.Env{}, err
	}
	return content.Env{Footer: s.messages.SMSFooter, SMS: sms, Email: email}, nil
}

// ContentJob is a content generation in progress: StartContent took the
// lease, Run streams the step and writes the result, Close releases the
// lease if Run did not.
type ContentJob struct {
	s        *Service
	id       string
	version  int
	token    string
	lease    lease
	audience string
	env      content.Env

	mu       sync.Mutex
	released bool
}

// StartContent does every check that can fail before the stream starts: a
// stale version, a running generation, a missing audience (409s) (R7, R33d).
func (s *Service) StartContent(ctx context.Context, id string, version int) (*ContentJob, error) {
	if !ids.Valid(id) {
		return nil, notFound()
	}
	if s.runner == nil {
		return nil, apperr.New(apperr.LLMUnavailable, "no LLM is configured")
	}
	token := ids.New()
	l, err := acquireLease(ctx, s.db, id, version, token)
	if err != nil {
		return nil, err
	}
	j := &ContentJob{s: s, id: id, version: version, token: token, lease: l}
	if l.segmentVersionID == nil {
		j.Close()
		return nil, apperr.New(apperr.SegmentRequired, "content needs an audience first")
	}
	sv, err := getSegmentVersion(ctx, s.db, *l.segmentVersionID)
	if err == nil {
		j.env, err = s.contentEnv(ctx, s.db, sv.Rule)
	}
	if err != nil {
		j.Close()
		return nil, err
	}
	j.audience = audienceSummary(sv.Rule)
	return j, nil
}

// Run streams the content step to obs and stores a valid result with a CAS
// on the version and the lease (D13). A failure saves nothing (R7d).
func (j *ContentJob) Run(ctx context.Context, obs llm.Observer) (Detail, error) {
	keys := content.SetKeys(j.lease.languages, j.lease.ab)
	step := ContentStep(j.env, j.lease.brief, j.audience, j.lease.channels, keys, obs)
	res, err := j.s.runner.Run(ctx, step, j.s.recorder(j.id))
	if err != nil {
		j.Close()
		return Detail{}, j.s.ran("content", llmError(err))
	}
	_ = j.s.ran("content", nil)
	set, ok := res.Value.(content.Set)
	if !ok {
		j.Close()
		return Detail{}, fmt.Errorf("content step returned %T", res.Value)
	}
	callID := res.CallID
	cv := ContentVersion{ID: ids.New(), Source: "llm", LLMCallID: &callID, Content: set[content.SetTR], Variants: variantsOf(set)}
	var d Detail
	err = pgx.BeginFunc(ctx, j.s.db, func(tx pgx.Tx) error {
		if _, err := editLeased(ctx, tx, j.id, j.version, j.token, []assign{setContentVersion(cv.ID)}); err != nil {
			return err
		}
		warnings := content.WarningsSet(j.lease.brief, j.lease.cta, j.lease.channels, cv.Set())
		if err := insertContentVersion(ctx, tx, j.id, &cv, warnings); err != nil {
			return err
		}
		var err error
		d, err = j.s.detail(ctx, tx, j.id)
		return err
	})
	if err != nil {
		j.Close()
		return Detail{}, err
	}
	j.mu.Lock()
	j.released = true // the CAS released the lease
	j.mu.Unlock()
	return d, nil
}

// Fields are the flat answer fields of the sets the job asks for, in the
// order the draft shows them (D30).
func (j *ContentJob) Fields() []string {
	var out []string
	for _, key := range content.SetKeys(j.lease.languages, j.lease.ab) {
		for _, f := range []string{content.FieldSMS, content.FieldSubject, content.FieldBody} {
			out = append(out, content.FieldName(key, f))
		}
	}
	return out
}

// Close releases the lease if the job still holds it; it is safe to call
// more than once.
func (j *ContentJob) Close() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.released {
		return
	}
	j.released = true
	j.s.release(context.Background(), j.id, j.token)
}

// PutContent stores texts written or edited by a person (R11) after the same
// checks as LLM output, in the worst case of the current audience.
// ContentInput is the body of PUT /content: the Turkish texts and, for a
// campaign with more languages, the other sets (D30).
type ContentInput struct {
	content.Content
	Variants map[string]content.Content `json:"variants"`
}

// variantsOf is a set without its Turkish texts: what the variants column
// holds.
func variantsOf(s content.Set) map[string]content.Content {
	out := map[string]content.Content{}
	for k, c := range s {
		if k != content.SetTR {
			out[k] = c
		}
	}
	return out
}

func (s *Service) PutContent(ctx context.Context, id string, version int, in ContentInput) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	c, err := get(ctx, s.db, id)
	if err != nil {
		return Detail{}, err
	}
	if c.SegmentVersionID == nil {
		return Detail{}, apperr.New(apperr.SegmentRequired, "content needs an audience first")
	}
	sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
	if err != nil {
		return Detail{}, err
	}
	env, err := s.contentEnv(ctx, s.db, sv.Rule)
	if err != nil {
		return Detail{}, err
	}
	// Only the sets the campaign writes for are taken (D30).
	allowed := content.SetKeys(c.ContentLanguages, c.ABTest)
	set := content.Set{content.SetTR: in.Content}
	for k, v := range in.Variants {
		if !slices.Contains(allowed, k) || k == content.SetTR {
			return Detail{}, apperr.New(apperr.ValidationFailed, "the campaign does not use this text set").WithFields([]apperr.Field{
				{Path: "/variants/" + textx.Truncate(k, 10), Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": allowed}}})
		}
		set[k] = v
	}
	canonSet, issues := content.CheckSet(set, env)
	if len(issues) > 0 {
		return Detail{}, apperr.New(apperr.ContentInvalid, "the content is invalid").WithFields(Fields(issues))
	}
	canon := canonSet[content.SetTR]
	cv := ContentVersion{ID: ids.New(), Source: "human", Content: canon, Variants: variantsOf(canonSet)}
	var d Detail
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := edit(ctx, tx, id, version, []assign{setContentVersion(cv.ID)}); err != nil {
			return err
		}
		if err := insertContentVersion(ctx, tx, id, &cv, content.WarningsSet(c.Brief, c.CTAURL, c.Channels, cv.Set())); err != nil {
			return err
		}
		var err error
		d, err = s.detail(ctx, tx, id)
		return err
	})
	return d, err
}

// Preview is the content rendered for one recipient and in the worst case
// (R10f).
type Preview struct {
	WorstCase Rendered `json:"worst_case"`
	// WorstCases are the other sets' worst cases (D30), by set key.
	WorstCases map[string]Rendered `json:"worst_cases,omitempty"`
	Recipient  *Rendered           `json:"recipient"`
	Recipients []Recipient         `json:"recipients"`
}

// Rendered is what a recipient would get. SMS includes the footer; the
// e-mail body includes the campaign link and the unsubscribe line, which
// BodyLen does not count (R9e).
type Rendered struct {
	UserID int64 `json:"user_id,omitempty"`
	// Variant is the text set the recipient gets (D30): "tr" or "en".
	Variant      string `json:"variant"`
	SMS          string `json:"sms"`
	SMSLength    int    `json:"sms_length"`
	EmailSubject string `json:"email_subject"`
	EmailBody    string `json:"email_body"`
	SubjectLen   int    `json:"subject_length"`
	BodyLen      int    `json:"body_length"`
}

// Recipient is one selectable recipient of the preview: no address.
type Recipient struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// Preview renders the campaign's content (R10f): in the worst case of the
// audience, and for one recipient of it when userID is set.
func (s *Service) Preview(ctx context.Context, id string, userID int64) (Preview, error) {
	if !ids.Valid(id) {
		return Preview{}, notFound()
	}
	c, err := get(ctx, s.db, id)
	if err != nil {
		return Preview{}, err
	}
	if c.ContentVersionID == nil {
		return Preview{}, apperr.New(apperr.ContentRequired, "the campaign has no content yet")
	}
	if c.SegmentVersionID == nil {
		return Preview{}, apperr.New(apperr.SegmentRequired, "the campaign has no audience yet")
	}
	sv, err := getSegmentVersion(ctx, s.db, *c.SegmentVersionID)
	if err != nil {
		return Preview{}, err
	}
	cv, err := getContentVersion(ctx, s.db, *c.ContentVersionID)
	if err != nil {
		return Preview{}, err
	}
	var p Preview
	smsWorst, err := longestValues(ctx, s.db, sv.Rule, smsChannel)
	if err != nil {
		return p, err
	}
	emailWorst, err := longestValues(ctx, s.db, sv.Rule, emailChannel)
	if err != nil {
		return p, err
	}
	sample, err := s.unsubscribeURL(ctx, c.ID, 0)
	if err != nil {
		return p, err
	}
	p.WorstCase = s.render(c, cv.Content, content.SetTR, smsWorst, emailWorst, sample, true, true)
	used, _ := usedSet(c, &cv)
	for _, k := range used.Keys() {
		if k == content.SetTR {
			continue
		}
		if p.WorstCases == nil {
			p.WorstCases = map[string]Rendered{}
		}
		p.WorstCases[k] = s.render(c, used[k], k, smsWorst, emailWorst, sample, true, true)
	}
	if p.Recipients, err = recipients(ctx, s.db, sv.Rule, c.Channels); err != nil {
		return p, err
	}
	if userID > 0 {
		r, err := recipient(ctx, s.db, sv.Rule, c, userID)
		if err != nil {
			return p, err
		}
		url, err := s.unsubscribeURL(ctx, c.ID, userID)
		if err != nil {
			return p, err
		}
		key := variantFor(c, &cv, r.language, userID)
		out := s.render(c, cv.Set()[key], key, r.values, r.values, url, r.sms, r.email)
		out.UserID = userID
		p.Recipient = &out
	}
	return p, nil
}

// variantFor is the set a recipient gets (D30): the English one for an
// English speaker when the campaign writes for English and has it, Turkish
// otherwise; with an A/B test, the B set of that language for the half of
// the people whose bucket is 1 (abBucket). dispatch.Enqueue makes the same
// choice in SQL.
func variantFor(c Campaign, cv *ContentVersion, language string, userID int64) string {
	key := content.SetTR
	if language == "en" && contains(c.ContentLanguages, "en") {
		if _, ok := cv.Variants[content.SetEN]; ok {
			key = content.SetEN
		}
	}
	if c.ABTest && abBucket(c.ID, userID) == 1 {
		if _, ok := cv.Variants[key+"_b"]; ok {
			key += "_b"
		}
	}
	return key
}

// abBucket is a person's arm of a campaign's A/B test: the first byte of
// md5("<campaign id>:<user id>"), even or odd. Deterministic, so a person
// gets the same arm on every channel and every expansion (D30).
func abBucket(campaignID string, userID int64) int {
	sum := md5.Sum([]byte(campaignID + ":" + strconv.FormatInt(userID, 10)))
	return int(sum[0] % 2)
}

func (s *Service) render(c Campaign, tpl content.Content, key string, smsValues, emailValues map[string]string, unsubscribe string, sms, email bool) Rendered {
	out := Rendered{Variant: key}
	lang := content.LangOf(key)
	if sms && contains(c.Channels, "sms") {
		out.SMS = content.SMS(content.RenderLang(tpl.SMSText, smsValues, lang), s.messages.SMSFooter)
		out.SMSLength = textx.Len(out.SMS)
	}
	if email && contains(c.Channels, "email") {
		out.EmailSubject = content.RenderLang(tpl.EmailSubject, emailValues, lang)
		body := content.RenderLang(tpl.EmailBody, emailValues, lang)
		out.EmailBody = content.EmailBodyLang(body, c.CTAURL, unsubscribe, lang)
		out.SubjectLen, out.BodyLen = textx.Len(out.EmailSubject), textx.Len(body)
	}
	return out
}

// unsubscribeURL is the link the e-mail of a recipient will carry: the
// message id is the one the worker's expansion will create (D3, D15).
func (s *Service) unsubscribeURL(ctx context.Context, campaignID string, userID int64) (string, error) {
	var messageID string
	if err := s.db.QueryRow(ctx, `SELECT message_id($1, 'email', $2)::text`, campaignID, userID).Scan(&messageID); err != nil {
		return "", err
	}
	return content.UnsubscribeURL(s.messages.PublicBaseURL, s.messages.UnsubscribeKey, messageID), nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// ContentStep is the content.v2 step for a campaign (D30: every set asked): the prompt, the schema,
// the JSON envelope (the brief as data, the limits, the variables with their
// longest values, the footer) and the validator every answer must pass.
// Nothing about a recipient reaches the model (R30d).
func ContentStep(env content.Env, brief, audience string, channels, sets []string, obs llm.Observer) llm.Step {
	if len(sets) == 0 {
		sets = []string{content.SetTR}
	}
	// The longest value a variable can take in any set: the audience's
	// longest, or the longest fallback of the languages asked (D30).
	vars := make([]envVariable, len(content.Variables))
	for i, v := range content.Variables {
		n := max(env.SMS[v.Name], env.Email[v.Name])
		for _, key := range sets {
			for _, lv := range content.VariablesFor(content.LangOf(key)) {
				if lv.Name == v.Name {
					n = max(n, textx.Len(lv.Fallback))
				}
			}
		}
		vars[i] = envVariable{Name: v.Name, MaxLength: n}
	}
	return llm.Step{
		Name:          "content",
		PromptVersion: llm.PromptContentV2,
		System:        llm.Prompt(llm.PromptContentV2),
		Schema:        content.SetAPISchema(sets),
		MaxTokens:     ContentMaxTokens,
		Envelope: func(r *llm.Repair) (string, error) {
			e := contentEnvelope{
				Brief: brief, Audience: audience, Channels: channels, Sets: sets, Variables: vars, SMSFooter: env.Footer,
				Limits: map[string]int{"sms_text": content.SMSLimit, "email_subject": content.SubjectLimit, "email_body": content.BodyLimit},
			}
			if r != nil {
				e.Repair = &repairInput{Round: r.Round, PreviousOutput: r.PreviousOutput, Errors: r.Issues}
			}
			return marshalEnvelope(e)
		},
		Validate: func(out string) llm.Verdict {
			set, issues := content.ValidateSet([]byte(out), sets, env)
			if len(issues) > 0 {
				return llm.Verdict{Issues: issues}
			}
			return llm.Verdict{Value: set}
		},
		Observer: obs,
	}
}

type contentEnvelope struct {
	Brief     string         `json:"brief"`
	Audience  string         `json:"audience"`
	Channels  []string       `json:"channels"`
	Sets      []string       `json:"sets"`
	Limits    map[string]int `json:"limits"`
	Variables []envVariable  `json:"variables"`
	SMSFooter string         `json:"sms_footer"`
	Repair    *repairInput   `json:"repair,omitempty"`
}

type envVariable struct {
	Name      string `json:"name"`
	MaxLength int    `json:"max_length"`
}

// audienceSummary describes a rule for the model, without any recipient.
func audienceSummary(r segment.Rule) string {
	parts := make([]string, 0, len(r.Conditions))
	for _, c := range r.Conditions {
		switch {
		case len(c.Values) > 0:
			parts = append(parts, c.Field+" "+c.Op+" ["+strings.Join(c.Values, ", ")+"]")
		case c.Value != nil && c.WindowDays != nil:
			parts = append(parts, c.Field+" "+c.Op+" "+strconv.Itoa(*c.Value)+" in the last "+strconv.Itoa(*c.WindowDays)+" days")
		}
	}
	return strings.Join(parts, "; ")
}
