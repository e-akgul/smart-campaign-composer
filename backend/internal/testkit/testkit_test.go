package testkit_test

import (
	"context"
	"testing"
	"time"

	"scc/internal/testdb"
	"scc/internal/testkit"
)

// The seeded template holds the compose-default seed, so the documented
// reachable audience of the sample brief (SMS 192, e-mail 215; DECISIONS.md
// D17) is the number every later test and the stack see (R19d).
func TestSeededDatabaseHasTheSampleAudience(t *testing.T) {
	d := testdb.Seeded(t)
	sms, email := testkit.SampleBriefReach(t, d.App)
	if sms != 192 || email != 215 {
		t.Fatalf("sample brief reach sms=%d email=%d, want 192 and 215", sms, email)
	}
}

func TestAdvanceMovesTheSharedClock(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	var before, after time.Time
	if err := d.App.QueryRow(ctx, "SELECT clock.app_now()").Scan(&before); err != nil {
		t.Fatal(err)
	}
	d.Advance(t, 90*time.Minute)
	if err := d.App.QueryRow(ctx, "SELECT clock.app_now()").Scan(&after); err != nil {
		t.Fatal(err)
	}
	if moved := after.Sub(before); moved < 90*time.Minute || moved > 91*time.Minute {
		t.Fatalf("clock moved %v, want about 90m", moved)
	}
}
