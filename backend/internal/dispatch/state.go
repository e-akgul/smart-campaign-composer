package dispatch

import "strings"

// Status is a message status (D8, D12).
type Status string

// Message statuses.
const (
	Pending  Status = "pending"
	InFlight Status = "in_flight"
	Retry    Status = "retry"
	Sent     Status = "sent"
	Failed   Status = "failed"
	Skipped  Status = "skipped"
)

// Action is a message transition (D8).
type Action string

// Message actions.
const (
	ActLease        Action = "lease"         // pending | retry → in_flight
	ActRelet        Action = "relet"         // in_flight (lease expired) → in_flight, crash_count + 1
	ActReleaseNew   Action = "release_new"   // in_flight → pending (clean release, no attempt yet)
	ActReleaseRetry Action = "release_retry" // in_flight → retry (clean release after attempts)
	ActSkip         Action = "skip"          // in_flight → skipped (consent or contact gone)
	ActFail         Action = "fail"          // in_flight → failed
	ActReschedule   Action = "reschedule"    // in_flight → retry (transient result)
	ActDeliver      Action = "deliver"       // in_flight → sent (provider acceptance)
)

type transition struct {
	from []Status
	to   Status
}

// transitions is the message state machine in one place (R34a, D8). Every
// write of this package is one conditional UPDATE matching a row of it.
var transitions = map[Action]transition{
	ActLease:        {[]Status{Pending, Retry}, InFlight},
	ActRelet:        {[]Status{InFlight}, InFlight},
	ActReleaseNew:   {[]Status{InFlight}, Pending},
	ActReleaseRetry: {[]Status{InFlight}, Retry},
	ActSkip:         {[]Status{InFlight}, Skipped},
	ActFail:         {[]Status{InFlight}, Failed},
	ActReschedule:   {[]Status{InFlight}, Retry},
	ActDeliver:      {[]Status{InFlight}, Sent},
}

// Allowed reports whether a message in status s may take action a.
func Allowed(s Status, a Action) bool {
	t, ok := transitions[a]
	if !ok {
		return false
	}
	for _, f := range t.from {
		if f == s {
			return true
		}
	}
	return false
}

// Target is the status an action leads to.
func Target(a Action) Status { return transitions[a].to }

// sources is an action's source statuses, as a SQL parameter.
func sources(a Action) []string {
	from := transitions[a].from
	out := make([]string, len(from))
	for i, s := range from {
		out[i] = string(s)
	}
	return out
}

// literal is a list of statuses as SQL literals, for the lease statement
// whose partial index needs constants. The statuses come from the table
// above, never from input.
func literal(lists ...[]string) string {
	var q []string
	for _, l := range lists {
		for _, s := range l {
			q = append(q, "'"+s+"'")
		}
	}
	return strings.Join(q, ", ")
}

// resultAction is the action that writes a result status.
var resultAction = map[Status]Action{Sent: ActDeliver, Retry: ActReschedule, Failed: ActFail, Skipped: ActSkip}
