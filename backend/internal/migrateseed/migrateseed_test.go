package migrateseed_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"

	"scc/internal/migrateseed"
	"scc/internal/seed"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

const users = 5000

func config(d *testdb.DB, n int) migrateseed.Config {
	// The test passwords must stay the same: roles are cluster-wide and
	// other tests connect with them.
	return migrateseed.Config{Admin: d.AdminInfo, AppPassword: testdb.AppPassword, MockPassword: testdb.MockPassword, SeedUsers: n}
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func run(t *testing.T, d *testdb.DB, n int) migrateseed.Result {
	t.Helper()
	res, err := migrateseed.Run(context.Background(), config(d, n), quiet())
	if err != nil {
		t.Fatalf("migrate-seed: %v", err)
	}
	return res
}

// S33, R19b: migrate-seed runs on every up; a second run loads nothing and
// changes nothing.
func TestRunIsIdempotent(t *testing.T) {
	d := testdb.New(t)
	first := run(t, d, users)
	if !first.SeedLoaded || first.Users != users || first.Events == 0 {
		t.Fatalf("first run: %+v", first)
	}
	second := run(t, d, users)
	if second.SeedLoaded || second.Users != first.Users || second.Events != first.Events {
		t.Fatalf("second run changed the data: first %+v, second %+v", first, second)
	}
	var metaRows int
	if err := d.Admin.QueryRow(context.Background(), "SELECT count(*) FROM seed_meta").Scan(&metaRows); err != nil || metaRows != 1 {
		t.Fatalf("seed_meta rows = %d, %v", metaRows, err)
	}
}

func TestConcurrentRunsLoadOnce(t *testing.T) {
	d := testdb.New(t)
	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := migrateseed.Run(context.Background(), config(d, users), quiet())
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent run failed: %v", err)
		}
	}
	var n int
	if err := d.Admin.QueryRow(context.Background(), "SELECT count(*) FROM users").Scan(&n); err != nil || n != users {
		t.Fatalf("users = %d, %v; want %d", n, err, users)
	}
}

func TestDifferentSeedSizeIsRejected(t *testing.T) {
	d := testdb.New(t)
	run(t, d, users)
	_, err := migrateseed.Run(context.Background(), config(d, users-1), quiet())
	if !errors.Is(err, seed.ErrMismatch) {
		t.Fatalf("got %v, want seed.ErrMismatch", err)
	}
}

// R19c / D11: on an old volume the timestamps move forward with the clock,
// every row keeps its offset from the anchor, and the sample brief reaches the
// same audience as on the day the seed was loaded.
func TestTimeShiftKeepsTheSampleBriefWorking(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()
	run(t, d, users)

	const offsetsSQL = `SELECT
		(SELECT coalesce(sum(extract(epoch FROM m.anchor_at - e.occurred_at)), 0) FROM user_events e, seed_meta m),
		(SELECT coalesce(sum(extract(epoch FROM m.anchor_at - u.created_at)), 0) FROM users u, seed_meta m)`
	offsets := func() (events, users float64) {
		t.Helper()
		if err := d.Admin.QueryRow(ctx, offsetsSQL).Scan(&events, &users); err != nil {
			t.Fatal(err)
		}
		return events, users
	}
	eventsBefore, usersBefore := offsets()
	smsBefore, emailBefore := testkit.SampleBriefReach(t, d.App)

	// Three weeks pass.
	if _, err := d.Admin.Exec(ctx, "UPDATE clock.app_clock SET skew = interval '21 days'"); err != nil {
		t.Fatal(err)
	}
	// Without the shift the brief sees older data. If the audience did not
	// change here, the checks below would prove nothing.
	if sms, email := testkit.SampleBriefReach(t, d.App); sms == smsBefore && email == emailBefore {
		t.Fatalf("moving the clock did not change the audience (sms=%d email=%d)", sms, email)
	}

	res := run(t, d, users)
	if res.Shift == "" {
		t.Fatal("no shift applied after moving the clock 21 days")
	}
	if eventsAfter, usersAfter := offsets(); eventsAfter != eventsBefore || usersAfter != usersBefore {
		t.Fatalf("offsets changed: events %v -> %v, users %v -> %v", eventsBefore, eventsAfter, usersBefore, usersAfter)
	}
	var drift float64
	if err := d.Admin.QueryRow(ctx, "SELECT abs(extract(epoch FROM clock.app_now() - anchor_at)) FROM seed_meta").Scan(&drift); err != nil {
		t.Fatal(err)
	}
	if drift > 5 {
		t.Fatalf("anchor is %.1fs away from app_now()", drift)
	}
	if sms, email := testkit.SampleBriefReach(t, d.App); sms != smsBefore || email != emailBefore {
		t.Fatalf("audience changed after the shift: sms %d -> %d, email %d -> %d", smsBefore, sms, emailBefore, email)
	}
}

// R19d: the sample brief reaches a realistic audience on every channel.
func TestSampleBriefAudience(t *testing.T) {
	d := testdb.New(t)
	run(t, d, users)
	sms, email := testkit.SampleBriefReach(t, d.App)
	t.Logf("sample brief reachable audience: sms=%d email=%d", sms, email)
	for channel, n := range map[string]int{"sms": sms, "email": email} {
		if n < 150 || n > 400 {
			t.Errorf("%s audience %d outside 150-400", channel, n)
		}
	}
}
