// Package live produces the campaign status snapshots behind /stats and the
// SSE dashboard (D7, R20, R21). A snapshot comes from one statement, so it is
// one MVCC view: sent + failed + skipped + unfinished = total, always (R20c).
package live

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"scc/internal/apperr"
)

// Counters are message counts by status.
type Counters struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	InFlight int `json:"in_flight"`
	Retry    int `json:"retry"`
	Sent     int `json:"sent"`
	Failed   int `json:"failed"`
	Skipped  int `json:"skipped"`
}

func (c *Counters) add(status string, n int) {
	c.Total += n
	switch status {
	case "pending":
		c.Pending += n
	case "in_flight":
		c.InFlight += n
	case "retry":
		c.Retry += n
	case "sent":
		c.Sent += n
	case "failed":
		c.Failed += n
	case "skipped":
		c.Skipped += n
	}
}

// Channel is one channel's counters and its rates (R20a, D24): sent per
// second, provider requests per second (retries included: what the rate
// limit counts), the attempts and the 429s so far.
type Channel struct {
	Counters
	SentPerSecond     float64 `json:"sent_per_s"`
	RequestsPerSecond float64 `json:"requests_per_s"`
	Attempts          int     `json:"attempts"`
	Throttled         int     `json:"throttled"`
}

// Snapshot is the full campaign status. Seq numbers the distinct snapshots
// of one stream; a reconnect starts with a full snapshot (D7).
type Snapshot struct {
	Seq            int64              `json:"seq"`
	CampaignID     string             `json:"campaign_id"`
	Status         string             `json:"status"`
	Version        int                `json:"version"`
	Expanding      bool               `json:"expanding"` // sending, messages not created yet (R14a)
	Totals         Counters           `json:"totals"`
	Channels       map[string]Channel `json:"channels"`
	FailureReasons map[string]int     `json:"failure_reasons"`
	SkipReasons    map[string]int     `json:"skip_reasons"`
	// Variants are the counters per text set (D30) when a campaign sends
	// more than one: the arms of an A/B test, the languages.
	Variants map[string]Counters `json:"variants,omitempty"`
	Progress float64             `json:"progress"`
	AsOf     time.Time           `json:"as_of"`
	// Stale says the database could not be read: these are the last numbers
	// read, not the numbers of now. The next good read clears it.
	Stale bool `json:"stale,omitempty"`
}

// key identifies the content of a snapshot apart from Seq and AsOf, which
// change on every poll.
func (s Snapshot) key() string {
	s.Seq, s.AsOf = 0, time.Time{}
	b, _ := json.Marshal(s)
	return string(b)
}

// Querier is satisfied by pgxpool.Pool and pgx.Tx.
type Querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// rateWindow is the window of the per-channel rates; requestLag ends the
// request window a second ago, because an attempt is recorded only once its
// answer is in (D24).
const (
	rateWindow = 5
	requestLag = 1
)

// snapshotSQL is one statement, so every number comes from one MVCC snapshot
// and the counters always add up (R20c): the messages by channel, status and
// reason, and the attempts by channel.
const snapshotSQL = `SELECT c.status, c.version, c.status = 'sending' AND c.expanded_at IS NULL, clock.app_now(), g.kind, g.channel, g.status, g.reason, g.n, g.recent, g.throttled, g.variant
FROM campaigns c
LEFT JOIN LATERAL (
    SELECT 'm' AS kind, m.channel, m.status, m.reason, count(*) AS n,
           count(*) FILTER (WHERE m.sent_at > clock.app_now() - make_interval(secs => $2)) AS recent,
           0::bigint AS throttled, m.variant
    FROM messages m WHERE m.campaign_id = c.id GROUP BY m.channel, m.status, m.reason, m.variant
    UNION ALL
    SELECT 'a', a.channel, NULL, NULL, count(*),
           count(*) FILTER (WHERE a.started_at > clock.app_now() - make_interval(secs => $2 + $3)
                              AND a.started_at <= clock.app_now() - make_interval(secs => $3)),
           count(*) FILTER (WHERE a.http_status = 429), NULL
    FROM send_attempts a WHERE a.campaign_id = c.id GROUP BY a.channel
) g ON true
WHERE c.id = $1`

// Read returns the current snapshot of a campaign (Seq 0).
func Read(ctx context.Context, q Querier, campaignID string) (Snapshot, error) {
	rows, err := q.Query(ctx, snapshotSQL, campaignID, float64(rateWindow), float64(requestLag))
	if err != nil {
		return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	defer rows.Close()
	s := Snapshot{
		CampaignID:     campaignID,
		Channels:       map[string]Channel{},
		FailureReasons: map[string]int{},
		SkipReasons:    map[string]int{},
	}
	found := false
	for rows.Next() {
		var (
			kind, channel, mstatus, reason, variant *string
			n, recent, throttled                    *int
		)
		if err := rows.Scan(&s.Status, &s.Version, &s.Expanding, &s.AsOf, &kind, &channel, &mstatus, &reason, &n, &recent, &throttled, &variant); err != nil {
			return Snapshot{}, fmt.Errorf("scan snapshot: %w", err)
		}
		found = true
		if channel == nil {
			continue
		}
		ch := s.Channels[*channel]
		if *kind == "a" {
			ch.Attempts += *n
			ch.RequestsPerSecond += float64(*recent) / rateWindow
			ch.Throttled += *throttled
			s.Channels[*channel] = ch
			continue
		}
		ch.add(*mstatus, *n)
		ch.SentPerSecond += float64(*recent) / rateWindow
		s.Channels[*channel] = ch
		s.Totals.add(*mstatus, *n)
		if variant != nil {
			if s.Variants == nil {
				s.Variants = map[string]Counters{}
			}
			v := s.Variants[*variant]
			v.add(*mstatus, *n)
			s.Variants[*variant] = v
		}
		if reason != nil {
			switch *mstatus {
			case "failed":
				s.FailureReasons[*reason] += *n
			case "skipped":
				s.SkipReasons[*reason] += *n
			}
		}
	}
	if err := rows.Err(); err != nil {
		return Snapshot{}, fmt.Errorf("read snapshot: %w", err)
	}
	if !found {
		return Snapshot{}, apperr.New(apperr.NotFound, "campaign not found")
	}
	if s.Totals.Total > 0 {
		done := s.Totals.Sent + s.Totals.Failed + s.Totals.Skipped
		s.Progress = float64(done) / float64(s.Totals.Total)
	}
	// One set is the campaign's only text: no per-variant counters.
	if len(s.Variants) < 2 {
		s.Variants = nil
	}
	return s, nil
}

// readPolls bounds one read of the hub, in poll intervals (2.5 s at 500 ms).
const readPolls = 5

// Hub runs one poller per watched campaign and fans its snapshots out to the
// subscribers (D7): N viewers cost one query per interval, not N.
type Hub struct {
	db       Querier
	interval time.Duration
	log      *slog.Logger

	mu    sync.Mutex
	feeds map[string]*feed
}

type feed struct {
	subs map[chan Snapshot]struct{}
	last *Snapshot
	key  string
	seq  int64
	stop context.CancelFunc
}

// NewHub returns a hub polling every interval (500 ms in production).
func NewHub(db Querier, interval time.Duration, log *slog.Logger) *Hub {
	return &Hub{db: db, interval: interval, log: log, feeds: map[string]*feed{}}
}

// Subscribe returns a channel that receives the campaign's snapshots: the
// latest one at once (if known), then each change. A slow subscriber only
// ever misses intermediate snapshots, never the latest. Call cancel to stop.
func (h *Hub) Subscribe(campaignID string) (<-chan Snapshot, func()) {
	ch := make(chan Snapshot, 1)
	h.mu.Lock()
	f, ok := h.feeds[campaignID]
	if !ok {
		ctx, stop := context.WithCancel(context.Background())
		f = &feed{subs: map[chan Snapshot]struct{}{}, stop: stop}
		h.feeds[campaignID] = f
		go h.poll(ctx, campaignID, f)
	}
	f.subs[ch] = struct{}{}
	if f.last != nil {
		ch <- *f.last
	}
	h.mu.Unlock()

	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(f.subs, ch)
		if len(f.subs) == 0 && h.feeds[campaignID] == f {
			f.stop()
			delete(h.feeds, campaignID)
		}
	}
}

func (h *Hub) poll(ctx context.Context, campaignID string, f *feed) {
	t := time.NewTicker(h.interval)
	defer t.Stop()
	for {
		h.once(ctx, campaignID, f)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (h *Hub) once(ctx context.Context, campaignID string, f *feed) {
	// A database that does not answer is unreadable too: the read is given
	// up after a few polls (review C #6).
	rctx, cancel := context.WithTimeout(ctx, readPolls*h.interval)
	defer cancel()
	s, err := Read(rctx, h.db, campaignID)
	if err != nil {
		var ae *apperr.Error
		if errors.As(err, &ae) || ctx.Err() != nil {
			return
		}
		h.log.Warn("snapshot poll failed", "campaign_id", campaignID, "error", err.Error())
		// The viewers are told once that the numbers have stopped, with the
		// last ones read, instead of a dashboard that still says "live".
		h.mu.Lock()
		defer h.mu.Unlock()
		if f.last == nil {
			return
		}
		s = *f.last
		s.Stale = true
		h.publish(f, s)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.publish(f, s)
}

// publish sends s to the subscribers when it differs from the last one; the
// caller holds h.mu.
func (h *Hub) publish(f *feed, s Snapshot) {
	if k := s.key(); k != f.key {
		f.seq++
		s.Seq = f.seq
		f.key = k
		f.last = &s
		for sub := range f.subs {
			select { // keep only the latest snapshot in the buffer
			case <-sub:
			default:
			}
			sub <- s
		}
	}
}
