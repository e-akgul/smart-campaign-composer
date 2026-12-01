package campaign

import (
	"sync"
	"time"
)

// Backoff remembers the campaigns whose expansion or planned start failed
// (audit, group 1): each waits 1 s after its first failure, twice as long
// after each further one, at most 5 min, and is passed over meanwhile, so
// a campaign that keeps failing neither floods the log every tick nor
// holds back the ones behind it. A success forgets it. Safe for one loop;
// the mutex makes it safe for more.
type Backoff struct {
	mu   sync.Mutex
	wait map[string]backoffEntry
	now  func() time.Time
}

type backoffEntry struct {
	until time.Time
	delay time.Duration
}

const (
	backoffFirst = time.Second
	backoffMax   = 5 * time.Minute
)

// NewBackoff returns an empty Backoff.
func NewBackoff() *Backoff {
	return &Backoff{wait: map[string]backoffEntry{}, now: time.Now} //nolint:forbidigo // D9: a retry pace, not a campaign decision (D31)
}

// waiting is the campaigns to pass over now; never nil (a NULL array in
// "id <> ALL($n)" would match nothing).
func (b *Backoff) waiting() []string {
	if b == nil {
		return []string{}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	out := []string{}
	for id, e := range b.wait {
		if now.Before(e.until) {
			out = append(out, id)
		}
	}
	return out
}

func (b *Backoff) failed(id string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	d := backoffFirst
	if e, ok := b.wait[id]; ok {
		d = min(2*e.delay, backoffMax)
	}
	b.wait[id] = backoffEntry{until: b.now().Add(d), delay: d}
}

func (b *Backoff) succeeded(id string) {
	if b == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.wait, id)
}
