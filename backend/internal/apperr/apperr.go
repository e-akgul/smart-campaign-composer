// Package apperr is the registry of machine error codes the API returns (Y24),
// each with its HTTP status. The API returns the code, parameters and an
// English developer message; the web client renders the Turkish text.
// docs/api.md and web/src/i18n/errors.ts list the same codes, and
// TestErrorCodesDocumented keeps the three in step (CLAUDE.md recipe
// "Yeni API hata kodu").
package apperr

import (
	"net/http"
	"slices"
)

// Error is a domain or request error with a registered code.
type Error struct {
	Code    string
	Message string
	Params  map[string]any
	Fields  []Field
}

// Field is a field-level problem: JSON pointer, field code, parameters.
type Field struct {
	Path   string
	Code   string
	Params map[string]any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// New returns an error with a registered code.
func New(code, message string) *Error {
	if _, ok := statuses[code]; !ok {
		panic("apperr: unregistered code " + code)
	}
	return &Error{Code: code, Message: message}
}

// With adds a parameter.
func (e *Error) With(key string, value any) *Error {
	if e.Params == nil {
		e.Params = map[string]any{}
	}
	e.Params[key] = value
	return e
}

// WithFields attaches field-level problems.
func (e *Error) WithFields(fields []Field) *Error {
	e.Fields = fields
	return e
}

// Status returns the HTTP status of a code (500 for an unknown code).
func Status(code string) int {
	if s, ok := statuses[code]; ok {
		return s
	}
	return http.StatusInternalServerError
}

// Request and gate codes.
const (
	HostNotAllowed         = "HOST_NOT_ALLOWED"
	OriginNotAllowed       = "ORIGIN_NOT_ALLOWED"
	UnsupportedMediaType   = "UNSUPPORTED_MEDIA_TYPE"
	IdempotencyKeyRequired = "IDEMPOTENCY_KEY_REQUIRED"
	IdempotencyKeyInvalid  = "IDEMPOTENCY_KEY_INVALID"
	IdempotencyKeyReused   = "IDEMPOTENCY_KEY_REUSED"
	InvalidJSON            = "INVALID_JSON"
	BodyTooLarge           = "BODY_TOO_LARGE"
	IfMatchRequired        = "IF_MATCH_REQUIRED"
	IfMatchInvalid         = "IF_MATCH_INVALID"
	ValidationFailed       = "VALIDATION_FAILED"
	NotFound               = "NOT_FOUND"
	MethodNotAllowed       = "METHOD_NOT_ALLOWED"
	Internal               = "INTERNAL"
	Unavailable            = "UNAVAILABLE"
)

// Domain codes.
const (
	BriefEmpty        = "BRIEF_EMPTY"
	BriefTooShort     = "BRIEF_TOO_SHORT"
	BriefTooLong      = "BRIEF_TOO_LONG"
	ChannelsInvalid   = "CHANNELS_INVALID"
	CTAURLInvalid     = "CTA_URL_INVALID"
	SegmentInvalid    = "SEGMENT_INVALID"
	VersionConflict   = "VERSION_CONFLICT"
	InvalidTransition = "INVALID_TRANSITION"
)

// LLM step codes (D6, R25, R26).
const (
	SegmentUninterpretable = "SEGMENT_UNINTERPRETABLE"
	GenerationInProgress   = "GENERATION_IN_PROGRESS"
	LLMOutputInvalid       = "LLM_OUTPUT_INVALID"
	LLMRefused             = "LLM_REFUSED"
	LLMUnavailable         = "LLM_UNAVAILABLE"
	LLMTimeout             = "LLM_TIMEOUT"
	LLMRequestRejected     = "LLM_REQUEST_REJECTED"
	LLMAuthFailed          = "LLM_AUTH_FAILED"
	RateLimited            = "RATE_LIMITED"
)

// Content codes (R8–R11).
const (
	ContentInvalid  = "CONTENT_INVALID"
	SegmentRequired = "SEGMENT_REQUIRED"
	ContentRequired = "CONTENT_REQUIRED"
	// ContentSetsIncomplete: the campaign writes for a language whose text
	// set the content does not have yet (D30).
	ContentSetsIncomplete = "CONTENT_SETS_INCOMPLETE"
)

// Approval and send codes (R4e, R13).
const (
	AudienceEmpty        = "AUDIENCE_EMPTY"
	WarningsNotAccepted  = "WARNINGS_NOT_ACCEPTED"
	ApprovalNoteRequired = "APPROVAL_NOTE_REQUIRED"
)

// Scheduled send codes (D28).
const (
	CampaignScheduled = "CAMPAIGN_SCHEDULED"
	SendAtInPast      = "SEND_AT_IN_PAST"
	SendAtTooFar      = "SEND_AT_TOO_FAR"
)

var statuses = map[string]int{
	HostNotAllowed:         http.StatusForbidden,
	OriginNotAllowed:       http.StatusForbidden,
	UnsupportedMediaType:   http.StatusUnsupportedMediaType,
	IdempotencyKeyRequired: http.StatusBadRequest,
	IdempotencyKeyInvalid:  http.StatusBadRequest,
	IdempotencyKeyReused:   http.StatusUnprocessableEntity,
	InvalidJSON:            http.StatusBadRequest,
	BodyTooLarge:           http.StatusRequestEntityTooLarge,
	IfMatchRequired:        http.StatusPreconditionRequired,
	IfMatchInvalid:         http.StatusBadRequest,
	ValidationFailed:       http.StatusUnprocessableEntity,
	NotFound:               http.StatusNotFound,
	MethodNotAllowed:       http.StatusMethodNotAllowed,
	Internal:               http.StatusInternalServerError,
	AudienceEmpty:          http.StatusConflict,
	WarningsNotAccepted:    http.StatusUnprocessableEntity,
	ApprovalNoteRequired:   http.StatusUnprocessableEntity,
	CampaignScheduled:      http.StatusConflict,
	SendAtInPast:           http.StatusUnprocessableEntity,
	SendAtTooFar:           http.StatusUnprocessableEntity,
	Unavailable:            http.StatusServiceUnavailable,

	BriefEmpty:        http.StatusUnprocessableEntity,
	BriefTooShort:     http.StatusUnprocessableEntity,
	BriefTooLong:      http.StatusUnprocessableEntity,
	ChannelsInvalid:   http.StatusUnprocessableEntity,
	CTAURLInvalid:     http.StatusUnprocessableEntity,
	SegmentInvalid:    http.StatusUnprocessableEntity,
	VersionConflict:   http.StatusConflict,
	InvalidTransition: http.StatusConflict,

	SegmentUninterpretable: http.StatusUnprocessableEntity,
	GenerationInProgress:   http.StatusConflict,
	LLMOutputInvalid:       http.StatusUnprocessableEntity,
	LLMRefused:             http.StatusUnprocessableEntity,
	LLMUnavailable:         http.StatusServiceUnavailable,
	LLMTimeout:             http.StatusGatewayTimeout,
	LLMRequestRejected:     http.StatusBadGateway,
	LLMAuthFailed:          http.StatusBadGateway,
	RateLimited:            http.StatusTooManyRequests,

	ContentInvalid:  http.StatusUnprocessableEntity,
	SegmentRequired: http.StatusConflict,
	ContentRequired: http.StatusConflict,

	ContentSetsIncomplete: http.StatusConflict,
}

// FieldCodes are the codes that appear in Error.Fields (from jsonx and the
// domain validators). They have no HTTP status of their own.
var FieldCodes = []string{
	"TOO_LARGE", "INVALID_UTF8", "INVALID_JSON", "DUPLICATE_KEY", "TOO_DEEP",
	"MISSING_FIELD", "UNKNOWN_FIELD", "WRONG_TYPE", "NOT_ALLOWED", "OUT_OF_RANGE",
	"NO_MATCHING_SHAPE", "SCHEMA_VIOLATION",
	"SEGMENT_EMPTY", "DUPLICATE_CONDITION", "CONDITION_ALWAYS_TRUE", "CONDITIONS_NOT_ALLOWED",
	"REASON_MISSING", "UNKNOWN_CITY",
	"OUTPUT_TRUNCATED", "NUL_CHARACTER",
	"SMS_EMPTY", "SMS_TOO_LONG", "SUBJECT_EMPTY", "SUBJECT_TOO_LONG", "BODY_EMPTY", "BODY_TOO_LONG",
	"UNKNOWN_VARIABLE", "BROKEN_VARIABLE",
}

// Codes returns every top-level code, sorted.
func Codes() []string {
	out := make([]string, 0, len(statuses))
	for c := range statuses {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}
