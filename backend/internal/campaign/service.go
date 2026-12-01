package campaign

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/apperr"
	"scc/internal/content"
	"scc/internal/ids"
	"scc/internal/jsonx"
	"scc/internal/llm"
	"scc/internal/metrics"
	"scc/internal/segment"
	"scc/internal/textx"
)

// Brief limits (R1).
const (
	BriefMin = 10
	BriefMax = 2000
)

// Service implements the campaign use cases behind the API.
type Service struct {
	db       *pgxpool.Pool
	catalog  *segment.Catalog
	runner   *llm.Runner
	messages MessageConfig
	metrics  *metrics.LLM
}

// WithMetrics makes the service count its model calls and runs (R22b).
func (s *Service) WithMetrics(m *metrics.LLM) *Service {
	s.metrics = m
	return s
}

// NewService returns a service over db; runner calls the LLM, messages
// configures rendering.
func NewService(db *pgxpool.Pool, catalog *segment.Catalog, runner *llm.Runner, messages MessageConfig) *Service {
	return &Service{db: db, catalog: catalog, runner: runner, messages: messages}
}

// Detail is the campaign as the UI shows it.
type Detail struct {
	Campaign
	Generation Generation      `json:"generation"`
	Segment    *SegmentVersion `json:"segment"`
	Content    *ContentVersion `json:"content"`
	ContentEnv *ContentEnv     `json:"content_env"`
	Readiness  *Readiness      `json:"readiness"`
	Approval   *Approval       `json:"approval"`
}

// Generation tells whether an LLM generation holds the campaign's lease.
type Generation struct {
	InProgress bool `json:"in_progress"`
}

// CreateInput is the body of POST /api/campaigns.
type CreateInput struct {
	Brief    string   `json:"brief"`
	Channels []string `json:"channels"`
	CTAURL   *string  `json:"cta_url"`
	// ContentLanguages: Turkish always; "en" adds an English set (D30).
	ContentLanguages []string `json:"content_languages"`
	// ABTest: a second text set per language (D30, R53).
	ABTest bool `json:"ab_test"`
}

// Create validates the input and inserts a draft campaign inside tx (the API
// writes the idempotency record in the same transaction).
func (s *Service) Create(ctx context.Context, tx pgx.Tx, in CreateInput) (Detail, error) {
	brief, err := checkBrief(in.Brief)
	if err != nil {
		return Detail{}, err
	}
	channels := in.Channels
	if channels == nil {
		channels = []string{"sms", "email"} // Y6: both channels by default
	}
	if channels, err = checkChannels(channels); err != nil {
		return Detail{}, err
	}
	cta, err := checkCTA(in.CTAURL)
	if err != nil {
		return Detail{}, err
	}
	languages, err := checkLanguages(in.ContentLanguages)
	if err != nil {
		return Detail{}, err
	}
	c, err := insert(ctx, tx, ids.New(), brief, channels, cta, languages, in.ABTest)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Campaign: c}, nil
}

// Get returns the campaign detail.
func (s *Service) Get(ctx context.Context, id string) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	return s.detail(ctx, s.db, id)
}

func (s *Service) detail(ctx context.Context, q Query, id string) (Detail, error) {
	c, err := get(ctx, q, id)
	if err != nil {
		return Detail{}, err
	}
	d := Detail{Campaign: c}
	d.Generation.InProgress = c.GenInProgress
	var env content.Env
	if c.SegmentVersionID != nil {
		v, err := getSegmentVersion(ctx, q, *c.SegmentVersionID)
		if err != nil {
			return Detail{}, err
		}
		d.Segment = &v
		if env, err = s.contentEnv(ctx, q, v.Rule); err != nil {
			return Detail{}, err
		}
		d.ContentEnv = newContentEnv(env)
	}
	if c.ContentVersionID != nil {
		cv, err := getContentVersion(ctx, q, *c.ContentVersionID)
		if err != nil {
			return Detail{}, err
		}
		// Warnings follow the current brief and link (R12, R13g), for every
		// set the campaign writes for (D30).
		used, _ := usedSet(c, &cv)
		cv.Warnings = content.WarningsSet(c.Brief, c.CTAURL, c.Channels, used)
		cv.Lengths.SMS, cv.Lengths.Subject, cv.Lengths.Body = content.Lengths(cv.Content, env)
		for k, t := range cv.Variants {
			e := env
			e.Lang = content.LangOf(k)
			var l ContentLengths
			l.SMS, l.Subject, l.Body = content.Lengths(t, e)
			if cv.VariantLengths == nil {
				cv.VariantLengths = map[string]ContentLengths{}
			}
			cv.VariantLengths[k] = l
		}
		d.Content = &cv
	}
	if c.Status == Draft {
		r, err := s.readiness(ctx, q, c, d.Segment, d.Content, env)
		if err != nil {
			return Detail{}, err
		}
		d.Readiness = r
	}
	if c.ApprovedAt != nil {
		d.Approval = &Approval{
			ApprovedAt: *c.ApprovedAt, Channels: c.ApprovedChannels, Note: c.ApprovalNote,
			AcceptedWarnings: c.AcceptedWarnings,
		}
		if c.ApprovedBy != nil {
			d.Approval.ApprovedBy = *c.ApprovedBy
		}
		if c.ApprovedFooter != nil {
			d.Approval.SMSFooter = *c.ApprovedFooter
		}
	}
	return d, nil
}

// PatchInput is the body of PATCH /api/campaigns/{id}; absent fields keep
// their value, an empty cta_url clears it.
type PatchInput struct {
	Brief            *string   `json:"brief"`
	Channels         *[]string `json:"channels"`
	CTAURL           *string   `json:"cta_url"`
	ContentLanguages *[]string `json:"content_languages"`
	ABTest           *bool     `json:"ab_test"`
}

// Patch edits brief, channel set or CTA link at the version the client saw.
func (s *Service) Patch(ctx context.Context, id string, version int, in PatchInput) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	var changes []assign
	if in.Brief != nil {
		brief, err := checkBrief(*in.Brief)
		if err != nil {
			return Detail{}, err
		}
		changes = append(changes, setBrief(brief))
	}
	if in.Channels != nil {
		channels, err := checkChannels(*in.Channels)
		if err != nil {
			return Detail{}, err
		}
		changes = append(changes, setChannels(channels))
	}
	if in.ContentLanguages != nil {
		languages, err := checkLanguages(*in.ContentLanguages)
		if err != nil {
			return Detail{}, err
		}
		changes = append(changes, setLanguages(languages))
	}
	if in.ABTest != nil {
		changes = append(changes, setABTest(*in.ABTest))
	}
	if in.CTAURL != nil {
		cta, err := checkCTA(in.CTAURL)
		if err != nil {
			return Detail{}, err
		}
		changes = append(changes, setCTAURL(cta))
	}
	if len(changes) == 0 {
		return Detail{}, apperr.New(apperr.ValidationFailed, "nothing to change")
	}
	var d Detail
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if _, err := edit(ctx, tx, id, version, changes); err != nil {
			return err
		}
		var err error
		d, err = s.detail(ctx, tx, id)
		return err
	})
	return d, err
}

// PutSegment stores a rule written or corrected by a person (R5c, Y7). It
// goes through the same validator as LLM output; the result is a new,
// immutable version with fresh counts.
func (s *Service) PutSegment(ctx context.Context, id string, version int, body []byte) (Detail, error) {
	if !ids.Valid(id) {
		return Detail{}, notFound()
	}
	doc, err := segmentDocument(body)
	if err != nil {
		return Detail{}, err
	}
	v, err := s.catalog.Validator(ctx)
	if err != nil {
		return Detail{}, err
	}
	rule, issues := v.Parse(doc)
	if len(issues) > 0 {
		return Detail{}, apperr.New(apperr.SegmentInvalid, "the segment rule is invalid").WithFields(Fields(issues))
	}
	var d Detail
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		sv := SegmentVersion{ID: ids.New(), Source: "human", Rule: rule}
		if _, err := edit(ctx, tx, id, version, []assign{setSegmentVersion(sv.ID)}); err != nil {
			return err
		}
		counts, err := segment.Count(ctx, tx, rule)
		if err != nil {
			return err
		}
		sv.Counts, sv.Warnings = counts, segment.Warnings(rule, counts)
		if err := insertSegmentVersion(ctx, tx, id, &sv); err != nil {
			return err
		}
		d, err = s.detail(ctx, tx, id)
		return err
	})
	return d, err
}

// segmentDocument turns the body of PUT /segment ({conditions, unmapped?,
// channel_hint?}) into a segment.v1 document with status ok.
func segmentDocument(body []byte) ([]byte, error) {
	var in struct {
		Conditions  json.RawMessage `json:"conditions"`
		Unmapped    json.RawMessage `json:"unmapped"`
		ChannelHint json.RawMessage `json:"channel_hint"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		return nil, apperr.New(apperr.ValidationFailed, "invalid segment body").
			WithFields([]apperr.Field{{Path: "", Code: jsonx.CodeUnknownField, Params: map[string]any{"detail": err.Error()}}})
	}
	if len(in.Conditions) == 0 {
		return nil, apperr.New(apperr.SegmentInvalid, "conditions are required").
			WithFields([]apperr.Field{{Path: "/conditions", Code: jsonx.CodeMissingField}})
	}
	if len(in.Unmapped) == 0 {
		in.Unmapped = json.RawMessage(`[]`)
	}
	if len(in.ChannelHint) == 0 {
		in.ChannelHint = json.RawMessage(`"none"`)
	}
	var b bytes.Buffer
	b.WriteString(`{"status":"ok","reason":"","conditions":`)
	b.Write(in.Conditions)
	b.WriteString(`,"unmapped":`)
	b.Write(in.Unmapped)
	b.WriteString(`,"channel_hint":`)
	b.Write(in.ChannelHint)
	b.WriteString(`}`)
	return b.Bytes(), nil
}

// Fields converts validation issues into API field errors.
func Fields(issues []jsonx.Issue) []apperr.Field {
	out := make([]apperr.Field, len(issues))
	for i, is := range issues {
		out[i] = apperr.Field{Path: is.Path, Code: is.Code, Params: publicParams(is.Params)}
	}
	return out
}

// publicParams leaves out the free-text "detail" of a parser or schema
// checker: it can quote the model's output without bound (R7c). The repair
// prompt and llm_calls keep it.
func publicParams(p map[string]any) map[string]any {
	if _, ok := p["detail"]; !ok {
		return p
	}
	out := make(map[string]any, len(p))
	for k, v := range p {
		if k != "detail" {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// List returns campaigns newest first. The cursor is opaque to clients.
func (s *Service) List(ctx context.Context, limit int, rawCursor, status string) ([]Summary, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	// D29: an optional status filter, one of the state machine's statuses.
	if status != "" && !slices.Contains(Statuses, Status(status)) {
		return nil, "", apperr.New(apperr.ValidationFailed, "unknown status").WithFields([]apperr.Field{
			{Path: "/status", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": Statuses}}})
	}
	var after *cursor
	if rawCursor != "" {
		c, err := decodeCursor(rawCursor)
		if err != nil {
			return nil, "", apperr.New(apperr.ValidationFailed, "invalid cursor")
		}
		after = &c
	}
	items, err := list(ctx, s.db, limit+1, after, status)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		next = encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for i := range items {
		items[i].Brief = textx.Truncate(items[i].Brief, 140)
	}
	return items, next, nil
}

type cursor struct {
	CreatedAt time.Time `json:"t"`
	ID        string    `json:"id"`
}

func encodeCursor(c cursor) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeCursor(s string) (cursor, error) {
	var c cursor
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if !ids.Valid(c.ID) {
		return c, errors.New("invalid cursor id")
	}
	return c, nil
}

// checkBrief normalizes (NFC, trimmed) and checks the length in code points
// (R1, Y4).
func checkBrief(s string) (string, error) {
	brief := textx.TrimSpace(textx.NFC(s))
	n := textx.Len(brief)
	switch {
	case n == 0:
		return "", apperr.New(apperr.BriefEmpty, "the brief is empty")
	case n < BriefMin:
		return "", apperr.New(apperr.BriefTooShort, "the brief is too short").With("min", BriefMin).With("length", n)
	case n > BriefMax:
		return "", apperr.New(apperr.BriefTooLong, "the brief is too long").With("max", BriefMax).With("length", n)
	}
	return brief, nil
}

// checkChannels accepts a non-empty subset of sms and email and returns it in
// canonical order.
func checkChannels(in []string) ([]string, error) {
	var out []string
	for _, ch := range segment.Channels {
		if slices.Contains(in, ch.Name) {
			out = append(out, ch.Name)
		}
	}
	for _, c := range in {
		if _, ok := segment.ChannelByName(c); !ok {
			return nil, apperr.New(apperr.ChannelsInvalid, "unknown channel").With("channel", textx.Truncate(c, 20))
		}
	}
	if len(out) == 0 {
		return nil, apperr.New(apperr.ChannelsInvalid, "at least one channel is required")
	}
	return out, nil
}

// checkLanguages returns the content languages in canonical order with
// Turkish always first (D30); the schema already refused unknown ones.
func checkLanguages(in []string) ([]string, error) {
	out := []string{"tr"}
	for _, l := range content.Languages[1:] {
		if slices.Contains(in, l) {
			out = append(out, l)
		}
	}
	for _, l := range in {
		if !slices.Contains(content.Languages, l) {
			return nil, apperr.New(apperr.ValidationFailed, "unknown content language").WithFields([]apperr.Field{
				{Path: "/content_languages", Code: jsonx.CodeSchemaViolation, Params: map[string]any{"enum": content.Languages}}})
		}
	}
	return out, nil
}

// checkCTA accepts an optional https link (D15); an empty value clears it.
func checkCTA(in *string) (*string, error) {
	if in == nil {
		return nil, nil
	}
	v := textx.TrimSpace(textx.NFC(*in))
	if v == "" {
		return nil, nil
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || textx.Len(v) > 500 ||
		strings.ContainsAny(v, "{}") {
		return nil, apperr.New(apperr.CTAURLInvalid, "the CTA link must be an https URL without braces")
	}
	// url.Parse reads the scheme in any case and gives it in lower case;
	// the stored link starts the way the database expects (https://).
	v = u.Scheme + v[len(u.Scheme):]
	return &v, nil
}
