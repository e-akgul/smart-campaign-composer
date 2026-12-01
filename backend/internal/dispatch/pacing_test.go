package dispatch_test

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// slowReply holds the reply of the nth batch reservation (n > 1 slots) of
// the SMS channel for hold: the statement has run and its slots are
// taken, but the worker hears of them late, as after a slow commit or a
// busy network. It keeps every SMS reservation to show afterwards that the
// held batch was soon followed in the shared row by another reservation,
// which is when a late batch lands on the next sends (the precondition of
// the tests).
type slowReply struct {
	nth   int32
	hold  time.Duration
	calls atomic.Int32
	mu    sync.Mutex
	got   []dispatch.Slots
	held  dispatch.Slots
}

func (s *slowReply) reserve(ctx context.Context, db dispatch.DB, ch string, n int, interval, lead time.Duration) (dispatch.Slots, error) {
	slots, err := dispatch.Reserve(ctx, db, ch, n, interval, lead)
	if err != nil || ch != "sms" {
		return slots, err
	}
	s.mu.Lock()
	s.got = append(s.got, slots) // single re-slots too: they can be what follows
	s.mu.Unlock()
	if n > 1 && s.calls.Add(1) == s.nth {
		s.mu.Lock()
		s.held = slots
		s.mu.Unlock()
		time.Sleep(s.hold) //nolint:forbidigo // a slot reservation reply held back on purpose
	}
	return slots, nil
}

// overlapped reports whether a reservation after the held batch took slots
// within hold of that batch's end: had the held batch gone out hold late
// (as with the old mapping, deadlines counted from the reply), it would
// have met those sends.
func (s *slowReply) overlapped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	end := s.held.Start.Add(time.Duration(s.held.N) * s.held.Interval)
	for _, g := range s.got {
		if !g.Start.Before(end) && g.Start.Before(end.Add(s.hold)) {
			return true
		}
	}
	return false
}

// The audience of the pacing tests: about 80 SMS (Diyarbakır).
const pacingRule = `{"conditions":[{"field":"city","op":"in","values":["diyarbakir"]}]}`

// pacing sends to pacingRule at 20/s in batches of 8 with the given
// reservation reply held, and returns the send-check line of the SMS
// channel and the slot misses of all workers. At 20/s the slots are 50 ms
// apart: the bound of 21 in any 1 s window leaves about 45 ms for the
// moments a request leaves and arrives to move.
func pacing(t *testing.T, workers int, slow *slowReply) (testkit.ChannelCheck, float64) {
	t.Helper()
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Workers: workers, Dispatch: func(c *dispatch.Config) {
		c.Rate, c.Batch, c.Reserve = 20, 8, slow.reserve
	}})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, pacingRule)

	deadline := time.Now().Add(60 * time.Second)
	for {
		var status string
		if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(status, "completed") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("campaign still %s after 60 s", status)
		}
		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	// Slots right after the held batch were taken: going out late, it would
	// have met their sends.
	if !slow.overlapped() {
		t.Fatalf("no reservation followed the held batch within %v (%d batch reservations); the test tests nothing", slow.hold, slow.calls.Load())
	}
	misses := 0.0
	for i := 0; i < workers; i++ {
		misses += testkit.Scrape(t, s.Worker(i).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms")
	}
	for _, c := range testkit.SendCheck(t, d.Admin, id) {
		if c.Channel == "sms" {
			return c, misses
		}
	}
	t.Fatal("no SMS line in the send-check")
	return testkit.ChannelCheck{}, 0
}

func checkPacing(t *testing.T, name string, c testkit.ChannelCheck, misses float64) {
	t.Helper()
	t.Logf("%s at 20/s: peak sent %d, arrived %d; slot misses %.0f; sent %d of %d", name, c.SentPeak, c.Peak, misses, c.Sent, c.Total)
	if c.SentPeak > 21 || c.Peak > 21 || c.RateLimited != 0 || c.Sent != c.Total {
		t.Errorf("%s: peak sent %d, arrived %d (limit 21); own 429s %d; sent %d of %d", name, c.SentPeak, c.Peak, c.RateLimited, c.Sent, c.Total)
	}
}

// R15a, D2: a batch's slots are times on the database clock. When the
// reply of a reservation comes back late (a commit or the network on a busy
// machine), its batch must still go out at those times, not later, or the
// next batch, answered at once, lands on top of it. On CI 106 SMS requests
// left in one second this way. The first batch reservation's reply is held
// 400 ms.
func TestASlowReservationReplyDoesNotStackBatches(t *testing.T) {
	c, misses := pacing(t, 1, &slowReply{nth: 1, hold: 400 * time.Millisecond})
	checkPacing(t, "one worker", c, misses)
	// The held batch's first slots were already past when its reply
	// arrived: they took new slots instead of going out late.
	if misses == 0 {
		t.Error("one worker: no slot was missed; the held batch went out late instead")
	}
}

// R15a, R15b, R37c, Y10, D2: with two workers the batches alternate in the
// shared row (A1, B1, A2, B2), so a late A2 would meet B2's first sends;
// neither worker's own pacing would see it. The third batch reservation's
// reply is held 400 ms.
func TestASlowReservationReplyKeepsTwoWorkersApart(t *testing.T) {
	c, misses := pacing(t, 2, &slowReply{nth: 3, hold: 400 * time.Millisecond})
	checkPacing(t, "two workers", c, misses)
}
