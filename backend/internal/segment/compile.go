package segment

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// Builder collects bound parameters. SQL text only ever contains constant
// fragments from this file and "$n" placeholders; no value from the LLM or a
// person is written into SQL (D5, R3b, R36c).
type Builder struct {
	args []any
}

// Arg binds v and returns its placeholder.
func (b *Builder) Arg(v any) string {
	b.args = append(b.args, v)
	return "$" + strconv.Itoa(len(b.args))
}

// Args returns the bound parameters in placeholder order.
func (b *Builder) Args() []any { return b.args }

// Where returns the SQL condition over the users table aliased u that
// selects the audience of r at asOf. asOf is a parameter, so tests can pin the
// time; callers pass clock.app_now() (D9). Counting and enqueueing call this
// same function, so the number shown is the number sent (R4c).
func Where(b *Builder, r Rule, asOf time.Time) string {
	// asOf is bound once, on first use: an unused parameter has no type
	// Postgres could infer.
	at := ""
	clock := func() string {
		if at == "" {
			at = b.Arg(asOf) + "::timestamptz"
		}
		return at
	}
	parts := make([]string, 0, len(r.Conditions))
	for _, c := range r.Conditions {
		parts = append(parts, "("+fragment(b, c, clock)+")")
	}
	return strings.Join(parts, " AND ")
}

// fragment is the registry's SQL for one condition. Field and operator names
// were validated against the registry; only their constant fragments appear.
//
// A stored rule is trusted to have been validated, but the registry can
// change after it was stored (a field renamed or removed) and a row can be
// edited by hand: a condition that does not fit is FALSE, nobody, rather
// than a panic in the worker or a wider audience (audit, group 1).
func fragment(b *Builder, c Condition, clock func() string) string {
	f, ok := fieldByName(c.Field)
	if !ok || !slices.Contains(f.Ops, c.Op) {
		return "FALSE"
	}
	switch f.Name {
	case "city", "language":
		if len(c.Values) == 0 {
			return "FALSE"
		}
	default:
		if c.Value == nil || c.WindowDays == nil {
			return "FALSE"
		}
	}
	switch f.Name {
	case "city":
		codes := b.Arg(c.Values) + "::text[]"
		if c.Op == OpNotIn {
			return "u.city_code IS NOT NULL AND NOT (u.city_code = ANY(" + codes + "))"
		}
		return "u.city_code = ANY(" + codes + ")"
	case "language":
		return "u.language = ANY(" + b.Arg(c.Values) + "::text[])"
	}

	// Count fields: events of the registry's type within the last
	// window_days × 24 hours (Y23), counted per user.
	at := clock()
	events := "FROM user_events e WHERE e.user_id = u.id AND e.type = " + b.Arg(f.EventType) +
		" AND e.occurred_at >= " + at + " - make_interval(hours => " + b.Arg(*c.WindowDays*24) + "::int)"
	n := *c.Value
	switch {
	case c.Op == OpGTE && n == 1:
		return "EXISTS (SELECT 1 " + events + ")"
	case (c.Op == OpEQ || c.Op == OpLTE) && n == 0:
		return "NOT EXISTS (SELECT 1 " + events + ")"
	}
	cmp := ">="
	switch c.Op {
	case OpLTE:
		cmp = "<="
	case OpEQ:
		cmp = "="
	}
	return "(SELECT count(*) " + events + ") " + cmp + " " + b.Arg(n)
}

// Channel describes how a channel reaches a user: the consent column and the
// normalized address column (whitelisted constants, never input).
type Channel struct {
	Name    string
	Consent string
	Address string
}

// Channels in canonical order.
var Channels = []Channel{
	{Name: "sms", Consent: "u.sms_consent", Address: "u.phone_e164"},
	{Name: "email", Consent: "u.email_consent", Address: "u.email_norm"},
}

// ChannelByName returns the whitelisted channel.
func ChannelByName(name string) (Channel, bool) {
	for _, c := range Channels {
		if c.Name == name {
			return c, true
		}
	}
	return Channel{}, false
}

// Reachable is the per-channel filter every count and the frozen audience of
// a send add to Where: consent must be TRUE (NULL means no, R6e) and the normalized
// address must exist (R6a). It is not part of the rule, so a rule can never
// lift it (R6b, R30c).
func (c Channel) Reachable() string {
	return c.Consent + " IS TRUE AND " + c.Address + " IS NOT NULL"
}
