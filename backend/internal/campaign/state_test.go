package campaign_test

import (
	"testing"

	"scc/internal/campaign"
)

// R34c: every (status, action) pair is decided by the table.
func TestTransitionTable(t *testing.T) {
	want := map[campaign.Action]map[campaign.Status]campaign.Status{
		campaign.Edit:    {campaign.Draft: campaign.Draft, campaign.Approved: campaign.Draft},
		campaign.Approve: {campaign.Draft: campaign.Approved},
		campaign.Send:    {campaign.Approved: campaign.Sending},
		// D28: only an approved campaign is planned; a planned one is not
		// edited or sent at once, only cancelled or started (or returned to
		// approved when nobody is left).
		campaign.Schedule:       {campaign.Approved: campaign.Scheduled},
		campaign.Unschedule:     {campaign.Scheduled: campaign.Approved},
		campaign.StartScheduled: {campaign.Scheduled: campaign.Sending},
		campaign.ScheduleFailed: {campaign.Scheduled: campaign.Approved},
		campaign.FinalizeOK:     {campaign.Sending: campaign.Completed},
		campaign.FinalizeFailed: {campaign.Sending: campaign.CompletedWithFailures},
	}
	for _, a := range campaign.Actions {
		for _, s := range campaign.Statuses {
			to, ok := want[a][s]
			if got := campaign.Allowed(s, a); got != ok {
				t.Errorf("%s in %s: allowed=%v, want %v", a, s, got, ok)
			}
			if ok && campaign.Target(a) != to {
				t.Errorf("%s from %s: target %s, want %s", a, s, campaign.Target(a), to)
			}
		}
	}
	// No way out of the terminal states (S10).
	for _, s := range []campaign.Status{campaign.Completed, campaign.CompletedWithFailures} {
		for _, a := range campaign.Actions {
			if campaign.Allowed(s, a) {
				t.Errorf("%s allows %s", s, a)
			}
		}
	}
}
