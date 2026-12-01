package dispatch

import (
	"testing"
	"time"
)

// D2: the mapping of the database clock follows the sample with the
// shortest round trip; a slow reply does not move it.
func TestClockMappingIgnoresSlowReplies(t *testing.T) {
	var c dbClock
	base := time.Now()
	db := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	// A fast reservation: the database read its clock 1 ms after the
	// request left, the reply came 2 ms after.
	c.observe(base, base.Add(2*time.Millisecond), db)
	// A slow one a second later: read 1 ms in, reply after 400 ms. Mapped by
	// its own midpoint it would put the slots 199 ms late.
	c.observe(base.Add(time.Second), base.Add(time.Second+400*time.Millisecond), db.Add(time.Second))
	if got, want := c.local(db.Add(2*time.Second)), base.Add(time.Millisecond+2*time.Second); !got.Equal(want) {
		t.Fatalf("mapped %v from %v, want %v", got.Sub(base), base, want.Sub(base))
	}
}

// D9, D2: when one of the clocks jumps (a test moves the database clock, the
// machine sleeps), the old samples are dropped and the mapping follows.
func TestClockMappingFollowsAJump(t *testing.T) {
	var c dbClock
	base := time.Now()
	db := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c.observe(base, base.Add(2*time.Millisecond), db)
	// The database clock moves 5 minutes ahead; the next reservation, slower
	// than the first, shows it.
	moved := db.Add(time.Second + 5*time.Minute)
	c.observe(base.Add(time.Second), base.Add(time.Second+10*time.Millisecond), moved)
	if got, want := c.local(moved), base.Add(time.Second+5*time.Millisecond); !got.Equal(want) {
		t.Fatalf("after the jump: mapped %v, want %v", got.Sub(base), want.Sub(base))
	}
}

// D2: a sample older than the window leaves the mapping, even when it was
// the fastest.
func TestClockMappingForgetsOldSamples(t *testing.T) {
	var c dbClock
	base := time.Now()
	db := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	c.observe(base, base.Add(2*time.Millisecond), db)
	later := clockWindow + time.Second
	c.observe(base.Add(later), base.Add(later+8*time.Millisecond), db.Add(later+4*time.Millisecond))
	if n := len(c.samples); n != 1 {
		t.Fatalf("%d samples, want only the recent one", n)
	}
	if got, want := c.local(db.Add(later+4*time.Millisecond)), base.Add(later+4*time.Millisecond); !got.Equal(want) {
		t.Fatalf("mapped %v, want %v", got.Sub(base), want.Sub(base))
	}
}
