package dispatch_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R15a, D2: the deadlines of a batch are counted from the moment the slot
// reservation's reply arrives. When that reply is slow (a commit or the
// network on a busy machine), the batch goes out later than its slots; the
// next batch, answered at once, must not land on top of it. On CI this put
// 106 SMS requests into one second (M4 run, our side and the provider's
// alike). Here the first batch reservation's reply is held 200 ms at 50/s:
// neither our side nor the provider may see more than 51 requests in any
// 1 s window.
func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
	var held atomic.Bool
	restore := dispatch.SetReserve(func(ctx context.Context, db dispatch.DB, ch string, n int, interval time.Duration) (dispatch.Slots, error) {
		s, err := dispatch.Reserve(ctx, db, ch, n, interval)
		if n > 1 && held.CompareAndSwap(false, true) {
			time.Sleep(200 * time.Millisecond)
		}
		return s, err
	})
	t.Cleanup(restore) // runs after the stack below has stopped

	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 50 }})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)

	deadline := time.Now().Add(30 * time.Second)
	for {
		var status string
		if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(status, "completed") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("campaign still %s after 30 s", status)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !held.Load() {
		t.Fatal("no batch reservation was held; the test did not test anything")
	}
	for _, c := range testkit.SendCheck(t, d.Admin, id) {
		t.Logf("at 50/s with the first batch reply held 200 ms: peak sent %d, arrived %d", c.SentPeak, c.Peak)
		if c.SentPeak > 51 || c.Peak > 51 || c.RateLimited != 0 || c.Sent != c.Total {
			t.Fatalf("at 50/s: peak sent %d, arrived %d; own 429s %d; sent %d of %d", c.SentPeak, c.Peak, c.RateLimited, c.Sent, c.Total)
		}
	}
}
