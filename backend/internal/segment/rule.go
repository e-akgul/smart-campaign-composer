// Package segment is the audience rule (segment.v1, D5): a flat, versioned,
// whitelisted JSON DSL that the LLM produces and a human can correct. The
// rule never becomes SQL by itself: only the compiler in this package turns a
// validated rule into SQL, from registry fragments and bound parameters.
package segment

// SchemaVersion is stored with every rule.
const SchemaVersion = "segment.v1"

// Rule statuses. An uninterpretable result is final: it is never repaired and
// never becomes a version (D5, R2d).
const (
	StatusOK              = "ok"
	StatusUninterpretable = "uninterpretable"
)

// Channel hints the model may extract from the brief (Y6). The marketer
// decides; the hint is only a suggestion in the UI.
const (
	HintSMS   = "sms"
	HintEmail = "email"
	HintBoth  = "both"
	HintNone  = "none"
)

// Rule is a validated segment.v1 document.
type Rule struct {
	SchemaVersion string      `json:"schema_version"`
	Status        string      `json:"status"`
	Reason        string      `json:"reason"`
	Conditions    []Condition `json:"conditions"`
	Unmapped      []string    `json:"unmapped"`
	ChannelHint   string      `json:"channel_hint"`
}

// Condition is one AND-ed condition. Set fields (city, language) use Values;
// count fields use Value and WindowDays.
type Condition struct {
	Field      string   `json:"field"`
	Op         string   `json:"op"`
	Values     []string `json:"values,omitempty"`
	Value      *int     `json:"value,omitempty"`
	WindowDays *int     `json:"window_days,omitempty"`
}

// Limits (R3c, D5).
const (
	MaxConditions  = 20
	MaxValues      = 50
	MaxUnmapped    = 10
	MaxUnmappedLen = 200
	MaxReasonLen   = 300
	MinWindowDays  = 1
	MaxWindowDays  = 365
	MaxCount       = 1000
)
