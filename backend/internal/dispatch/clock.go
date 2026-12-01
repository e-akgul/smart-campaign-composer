package dispatch

import (
	"sync"
	"time"
)

// dbClock maps the database's clock (clock.app_now, the clock the slots are
// on) to this process's own monotonic clock, so that every worker sends a
// slot at the same moment, however long its reservation's reply took (D2).
//
// Each reservation is a sample: the statement read the database clock at
// some moment between the request leaving (sent) and its reply arriving
// (received); taking the midpoint is wrong by at most half that round trip.
// The mapping uses the sample with the shortest round trip of the last
// clockWindow, so a slow reply (a commit, the network, a busy machine) does
// not move it. A sample that disagrees with the mapping by more than both
// round trips allow means one of the clocks jumped (a test moved the
// database clock, the machine slept): the old samples are dropped.
type dbClock struct {
	mu      sync.Mutex
	samples []clockSample // oldest first
}

type clockSample struct {
	local time.Time     // midpoint of sent and received; carries the monotonic reading
	db    time.Time     // the database clock read by the statement
	rtt   time.Duration // received - sent
}

const (
	clockWindow = 30 * time.Second
	clockSlack  = 20 * time.Millisecond // drift and rounding a disagreement may show without a jump
)

// observe adds the sample of one reservation.
func (c *dbClock) observe(sent, received, db time.Time) {
	s := clockSample{local: sent.Add(received.Sub(sent) / 2), db: db, rtt: received.Sub(sent)}
	c.mu.Lock()
	defer c.mu.Unlock()
	keep := c.samples[:0]
	for _, o := range c.samples {
		if s.local.Sub(o.local) <= clockWindow {
			keep = append(keep, o)
		}
	}
	c.samples = keep
	if best, ok := c.best(); ok {
		diff := offset(s) - offset(best)
		if diff < 0 {
			diff = -diff
		}
		if diff > (s.rtt+best.rtt)/2+clockSlack {
			c.samples = c.samples[:0]
		}
	}
	c.samples = append(c.samples, s)
}

// local is the moment on this process's clock when the database clock
// shows t. Without a sample it is t as it stands (never used before the
// first reservation, which brings one).
func (c *dbClock) local(t time.Time) time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	best, ok := c.best()
	if !ok {
		return t
	}
	return best.local.Add(t.Sub(best.db))
}

func (c *dbClock) best() (clockSample, bool) {
	if len(c.samples) == 0 {
		return clockSample{}, false
	}
	best := c.samples[0]
	for _, s := range c.samples[1:] {
		if s.rtt <= best.rtt {
			best = s
		}
	}
	return best, true
}

// offset is how far the database clock is ahead of the local wall clock in
// a sample (the two clocks' difference, plus the sample's error).
func offset(s clockSample) time.Duration {
	return s.db.Sub(s.local.Round(0))
}
