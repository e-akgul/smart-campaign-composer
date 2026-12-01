// Package campaign owns the campaign lifecycle: the state machine, the
// repository and the service behind the API. Campaign status changes only
// here, through the transition table and one conditional (CAS) UPDATE per
// transition (D8, CLAUDE.md invariants).
package campaign

import "slices"

// Status is a campaign state (D8).
type Status string

// Statuses.
const (
	Draft                 Status = "draft"
	Approved              Status = "approved"
	Scheduled             Status = "scheduled"
	Sending               Status = "sending"
	Completed             Status = "completed"
	CompletedWithFailures Status = "completed_with_failures"
)

// Action is a transition trigger.
type Action string

// Actions. An edit covers brief, channel set, segment and content changes,
// including LLM generations; on an approved campaign it drops the approval.
const (
	Edit           Action = "edit"
	Approve        Action = "approve"
	Send           Action = "send"
	Schedule       Action = "schedule"        // plan an approved campaign (D28)
	Unschedule     Action = "unschedule"      // cancel the plan
	StartScheduled Action = "start_scheduled" // the worker starts a due plan
	ScheduleFailed Action = "schedule_failed" // a due plan with nobody reachable
	FinalizeOK     Action = "finalize_ok"
	FinalizeFailed Action = "finalize_failed"
)

type transition struct {
	from []Status
	to   Status
}

// transitions is the single transition table (architecture §5). Every status
// write uses it: the CAS condition is "status IN from", the new value is to.
var transitions = map[Action]transition{
	Edit:           {from: []Status{Draft, Approved}, to: Draft},
	Approve:        {from: []Status{Draft}, to: Approved},
	Send:           {from: []Status{Approved}, to: Sending},
	Schedule:       {from: []Status{Approved}, to: Scheduled},
	Unschedule:     {from: []Status{Scheduled}, to: Approved},
	StartScheduled: {from: []Status{Scheduled}, to: Sending},
	ScheduleFailed: {from: []Status{Scheduled}, to: Approved},
	FinalizeOK:     {from: []Status{Sending}, to: Completed},
	FinalizeFailed: {from: []Status{Sending}, to: CompletedWithFailures},
}

// Statuses lists every status.
var Statuses = []Status{Draft, Approved, Scheduled, Sending, Completed, CompletedWithFailures}

// Actions lists every action.
var Actions = []Action{Edit, Approve, Send, Schedule, Unschedule, StartScheduled, ScheduleFailed, FinalizeOK, FinalizeFailed}

// Allowed reports whether action a is allowed in status s.
func Allowed(s Status, a Action) bool {
	t, ok := transitions[a]
	return ok && slices.Contains(t.from, s)
}

// Target returns the status after action a.
func Target(a Action) Status { return transitions[a].to }

// fromStates returns the CAS condition values of a.
func fromStates(a Action) []string {
	t := transitions[a]
	out := make([]string, len(t.from))
	for i, s := range t.from {
		out[i] = string(s)
	}
	return out
}
