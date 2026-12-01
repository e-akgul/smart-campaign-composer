package dispatch_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// Audit, group 1: a failing slot reservation does not spin. The batch goes
// back and the channel waits its poll before leasing again, instead of
// leasing, failing and releasing in a hot loop.
func TestAFailingReservationDoesNotSpin(t *testing.T) {
	d := testdb.Seeded(t)
	var calls atomic.Int32
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
		c.Poll = 100 * time.Millisecond
		c.Reserve = func(context.Context, dispatch.DB, string, int, time.Duration, time.Duration) (dispatch.Slots, error) {
			calls.Add(1)
			return dispatch.Slots{}, errors.New("reservation refused")
		}
	}})
	testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
	time.Sleep(time.Second) //nolint:forbidigo // counts reservations over a fixed 1 s window
	// About one try per poll on the channel; a hot loop makes hundreds.
	if n := calls.Load(); n == 0 || n > 25 {
		t.Fatalf("%d reservations in 1 s", n)
	}
}

// Audit, group 1: a reservation that hangs is given up after the database
// call limit; the channel goes on with the next round.
func TestAHangingReservationIsGivenUp(t *testing.T) {
	d := testdb.Seeded(t)
	var calls atomic.Int32
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
		c.Poll, c.DBTimeout = 50*time.Millisecond, 200*time.Millisecond
		c.Reserve = func(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
			if calls.Add(1) == 1 {
				<-ctx.Done() // the database never answers
				return dispatch.Slots{}, ctx.Err()
			}
			return dispatch.Reserve(ctx, db, ch, n, interval, lead)
		}
	}})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		var st string
		_ = d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st)
		if st == "completed" {
			return
		}
		time.Sleep(200 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	t.Fatalf("the send did not finish after a hanging reservation (%d calls)", calls.Load())
}

// Review A #5: a round that panics after leasing gives its batch back at
// once. Left to expire, every lease would count a crash, and a panic that
// repeats would end innocent messages as failed after five of them (S38).
func TestAPanickingRoundGivesItsBatchBack(t *testing.T) {
	d := testdb.Seeded(t)
	var calls atomic.Int32
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) {
		c.Poll, c.Lease = 50*time.Millisecond, 6*time.Second
		c.Reserve = func(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
			if calls.Add(1) <= 3 {
				panic("reservation bug")
			}
			return dispatch.Reserve(ctx, db, ch, n, interval, lead)
		}
	}})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)
	if st := waitStatus(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s after %d reservations", st, calls.Load())
	}
	var crashed int
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count > 0`, id).Scan(&crashed); err != nil {
		t.Fatal(err)
	}
	if crashed != 0 {
		t.Fatalf("%d messages counted a crash: the batch waited for its lease", crashed)
	}
}

func waitStatus(t *testing.T, d *testdb.DB, id string, within time.Duration) string {
	t.Helper()
	var st string
	for deadline := time.Now().Add(within); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) { //nolint:forbidigo // poll interval of a condition wait with a deadline
		_ = d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st)
		if st == "completed" || st == "completed_with_failures" {
			break
		}
	}
	return st
}
