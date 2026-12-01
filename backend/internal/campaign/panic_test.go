package campaign_test

import (
	"context"
	"testing"
	"time"

	"scc/internal/campaign"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// noPanic runs f and fails the test if a panic escapes it.
func noPanic(t *testing.T, what string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: a panic escaped: %v", what, r)
		}
	}()
	f()
}

// Review A #1: a campaign whose expansion panics is that campaign's error:
// it is held back like a failing one, and the campaigns behind it are
// expanded in the same pass.
func TestAPanickingExpansionHoldsBackOnlyItsCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	bad := testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule)
	fine := testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule)
	campaign.SetHook(func(stage, id string) {
		if stage == "expand" && id == bad {
			panic("index out of range for " + id)
		}
	})
	t.Cleanup(func() { campaign.SetHook(nil) })
	b := campaign.NewBackoff()
	var done []string
	var err error
	noPanic(t, "expand", func() { done, err = campaign.ExpandWith(ctx, d.App, b) })
	if err == nil || len(done) != 1 || done[0] != fine {
		t.Fatalf("expanded %v: %v", done, err)
	}
	// Held back: the next pass does not pick it again at once.
	noPanic(t, "expand again", func() { done, err = campaign.ExpandWith(ctx, d.App, b) })
	if err != nil || len(done) != 0 {
		t.Fatalf("second pass %v: %v", done, err)
	}
}

// Review A #1: a plan whose start panics is held back; the others start.
func TestAPanickingPlanHoldsBackOnlyItself(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	var now time.Time
	if err := d.Admin.QueryRow(ctx, `SELECT clock.app_now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	plan := func() string {
		id := testkit.ApprovedCampaign(t, s, []string{"sms"}, testkit.SampleRule)
		if st := testkit.Call(t, s.URL, "POST", "/api/campaigns/"+id+"/schedule",
			map[string]any{"send_at": now.Add(2 * time.Minute).Format(time.RFC3339)}, 3, nil); st != 200 {
			t.Fatalf("schedule: %d", st)
		}
		return id
	}
	bad, fine := plan(), plan()
	d.Advance(t, 5*time.Minute)
	campaign.SetHook(func(stage, id string) {
		if stage == "start" && id == bad {
			panic("nil map")
		}
	})
	t.Cleanup(func() { campaign.SetHook(nil) })
	b := campaign.NewBackoff()
	var n int
	var err error
	noPanic(t, "start", func() { n, err = campaign.StartDueWith(ctx, d.App, b) })
	if err == nil || n != 1 {
		t.Fatalf("started %d: %v", n, err)
	}
	var st string
	if err := d.Admin.QueryRow(ctx, `SELECT status FROM campaigns WHERE id = $1`, fine).Scan(&st); err != nil || st != "sending" {
		t.Fatalf("the fine plan is %s (%v)", st, err)
	}
	noPanic(t, "start again", func() { n, err = campaign.StartDueWith(ctx, d.App, b) })
	if err != nil || n != 0 {
		t.Fatalf("second tick %d: %v", n, err)
	}
}
