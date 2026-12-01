package dispatch

import (
	"cmp"
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/ids"
	"scc/internal/metrics"
	"scc/internal/provider"
)

// Config tunes the dispatcher; Go-side durations are shortened in tests.
type Config struct {
	Rate            float64       // per channel per second (SEND_RATE_PER_SECOND)
	Batch           int           // messages per lease
	MaxOutstanding  int           // leased and not finished, per channel
	Senders         int           // HTTP requests at once, per channel (D2: 64)
	Lead            time.Duration // lease again when the last slot is this close
	Poll            time.Duration // wait when nothing is due
	LateTolerance   time.Duration // a send later than this takes a new slot
	Lease           time.Duration
	ProviderTimeout time.Duration
	BackoffBase     time.Duration
	BackoffCap      time.Duration
	MaxAttempts     int
	MaxWait         time.Duration // since the first attempt (K1)
	Drain           time.Duration // SIGTERM budget (R35a)
	Render          RenderConfig
}

// DefaultConfig is the configuration of compose (D1, D2, D4).
func DefaultConfig() Config {
	return Config{
		Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
		Drain: 10 * time.Second,
	}
}

// Deps are the dispatcher's dependencies: a small pool for leasing and slots,
// a larger one for result writes (D2).
type Deps struct {
	Log      *slog.Logger
	Control  *pgxpool.Pool
	Results  *pgxpool.Pool
	Provider *provider.Client
	Config   Config
	// Metrics counts committed results (nil: none).
	Metrics *metrics.Send
}

// Dispatcher sends the queued messages of every channel.
type Dispatcher struct {
	d Deps
}

// New returns a dispatcher.
func New(d Deps) *Dispatcher {
	if d.Config.Senders <= 0 {
		d.Config.Senders = 64
	}
	return &Dispatcher{d: d}
}

// Run sends until ctx ends, then drains (R35a): no new leases, the messages
// still waiting for a slot are released as they were, the requests in flight
// finish and write their results within the drain budget.
func (x *Dispatcher) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for _, ch := range []string{"sms", "email"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			x.channel(ctx, ch)
		}()
	}
	wg.Wait()
	return nil
}

// channelRun is the state of one channel's loop.
type channelRun struct {
	x           *Dispatcher
	ch          string
	interval    time.Duration
	outstanding atomic.Int64
	lastSlot    atomic.Int64 // unix nanoseconds of the latest reserved slot
	pace        sync.Mutex
	nextSend    time.Time // this worker's earliest next send on the channel (paced)
	senders     chan struct{}
	wg          sync.WaitGroup
}

func (x *Dispatcher) channel(ctx context.Context, ch string) {
	cfg := x.d.Config
	c := &channelRun{x: x, ch: ch, interval: Interval(cfg.Rate), senders: make(chan struct{}, cfg.Senders)}
	for ctx.Err() == nil {
		// Stay about one batch ahead of the slots: lease again when few
		// messages are outstanding and the last slot is near (D2).
		if c.outstanding.Load() > int64(cfg.MaxOutstanding-cfg.Batch) || time.Until(time.Unix(0, c.lastSlot.Load())) > cfg.Lead {
			sleep(ctx, 5*time.Millisecond)
			continue
		}
		if !c.round(ctx) {
			sleep(ctx, cfg.Poll)
		}
	}
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(cfg.Drain):
		x.d.Log.Warn("drain budget spent; leases will expire", "channel", ch)
	}
}

// round leases, prepares and schedules one batch; false when nothing was due.
func (c *channelRun) round(ctx context.Context) bool {
	x, cfg := c.x, c.x.d.Config
	token := ids.New()
	leasedAt := time.Now()
	// The lease statement runs to its end even when the worker is stopping:
	// one canceled midway may still commit, and its messages would then
	// wait for the lease to expire and count a crash (D1). Taken during a
	// shutdown, they go back at once.
	lctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	batch, err := Lease(lctx, x.d.Control, c.ch, batchFor(cfg, c.interval), token, cfg.Lease)
	cancel()
	if err != nil {
		x.d.Log.Error("lease failed", "channel", c.ch, "error", err.Error())
		return false
	}
	if len(batch) == 0 {
		return false
	}
	reclaimed := 0
	for _, m := range batch {
		if m.Reclaimed {
			reclaimed++
		}
	}
	x.d.Metrics.Reclaimed(c.ch, reclaimed)
	if ctx.Err() != nil {
		c.release(token, idsOf(batch))
		return false
	}
	ready, settle, ended, err := Prepare(ctx, x.d.Control, token, batch, cfg.Render)
	// Skips committed before a later failure are counted too.
	for k, n := range ended {
		x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
	}
	if err != nil {
		x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
		c.release(token, idsOf(batch))
		return true
	}
	for _, s := range settle {
		c.start()
		go c.settle(ctx, token, s)
	}
	if len(ready) == 0 {
		return true
	}
	slots, err := reserve(ctx, x.d.Control, c.ch, len(ready), c.interval)
	if err != nil {
		x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
		ids := make([]string, len(ready))
		for i, m := range ready {
			ids[i] = m.ID
		}
		c.release(token, ids)
		return true
	}
	base := time.Now()
	for k, m := range ready {
		deadline := base.Add(slots.Offset(k))
		if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
			c.release(token, []string{m.ID})
			continue
		}
		c.start()
		go c.send(ctx, token, m, deadline, leasedAt)
	}
	c.lastSlot.Store(base.Add(slots.Offset(len(ready) - 1)).UnixNano())
	return true
}

// paced reports whether this worker may send on the channel now and, if
// so, books the moment: its sends stay one interval apart, within the late
// tolerance, whatever the shared row's slots say (a local GCRA). A
// reservation's deadlines are counted from the moment its reply arrives, so a
// slow reply (a commit or the network on a busy machine) moves a batch later
// than its slots, and the next batch, answered at once, would land on top of
// it: on CI 106 requests left in one second. A send that comes too soon
// takes a new slot, like a late one (D2). This covers one worker's own
// batches only: another worker's batch can still meet a late one (D2).
func (c *channelRun) paced(now time.Time, tolerance time.Duration) bool {
	c.pace.Lock()
	defer c.pace.Unlock()
	if now.Before(c.nextSend.Add(-tolerance)) {
		return false
	}
	c.nextSend = later(c.nextSend, now).Add(c.interval)
	return true
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func (c *channelRun) start() {
	c.outstanding.Add(1)
	c.wg.Add(1)
}

func (c *channelRun) finish() {
	c.outstanding.Add(-1)
	c.wg.Done()
}

// send waits for the message's slot, sends it and records the result. A
// send that would leave later than the tolerance takes a new slot, so no
// burst ever reaches the provider (D2). On shutdown a message still waiting
// is released as it was; one already sent finishes.
func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
	defer c.finish()
	x, cfg := c.x, c.x.d.Config
	for tries := 0; ; tries++ {
		// A new slot can fall after the lease too (S37).
		if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
			c.release(token, []string{m.ID})
			return
		}
		if !wait(ctx, time.Until(deadline)) {
			c.release(token, []string{m.ID})
			return
		}
		select {
		case c.senders <- struct{}{}:
		case <-ctx.Done():
			c.release(token, []string{m.ID})
			return
		}
		if time.Since(deadline) <= cfg.LateTolerance && c.paced(time.Now(), cfg.LateTolerance) {
			break
		}
		<-c.senders
		if tries >= 3 {
			c.release(token, []string{m.ID})
			return
		}
		s, err := reserve(ctx, x.d.Control, c.ch, 1, c.interval)
		if err != nil {
			c.release(token, []string{m.ID})
			return
		}
		x.d.Metrics.SlotMiss(c.ch)
		deadline = time.Now().Add(s.Offset(0))
	}
	// From here the attempt is real: it finishes and is recorded even if
	// the worker is shutting down.
	sctx := context.WithoutCancel(ctx)
	start := time.Now()
	res := x.d.Provider.Send(sctx, c.ch, m.ID, m.Payload)
	<-c.senders
	o := Classify(res)
	since := time.Since(start)
	sinceFirst := since
	if m.SinceFirst != nil {
		sinceFirst = *m.SinceFirst + time.Since(leasedAt)
	}
	st := State{ID: m.ID, Attempts: m.Attempts + 1, Ambiguous: m.Ambiguous, CrashCount: m.CrashCount, SinceFirst: sinceFirst}
	step := Decide(st, o, cfg)
	f := Finish{
		ID: m.ID, CampaignID: m.CampaignID, Token: token, Attempted: true, Ambiguous: o.Class == ClassRetryAmbiguous,
		Started: cmp.Or(res.Sent, start), Latency: res.Latency, HTTPStatus: o.HTTPStatus, ProviderCode: o.Code, LastError: o.Detail,
	}
	switch o.Class {
	case ClassSent:
		f.Outcome = "accepted"
		if o.Replayed {
			f.Outcome = "replayed"
		}
	case ClassRejected:
		f.Outcome = "rejected"
	case ClassPayloadMismatch:
		f.Outcome = "payload_mismatch"
	case ClassRetryAmbiguous:
		f.Outcome = "ambiguous"
	default:
		f.Outcome = "retryable"
	}
	switch step.Kind {
	case StepDone:
		switch o.Class {
		case ClassSent:
			f.Status, f.ProviderID, f.LastError = Sent, o.ProviderID, ""
		case ClassPayloadMismatch:
			f.Status, f.Reason = Failed, "payload_mismatch"
		default:
			f.Status, f.Reason = Failed, "rejected"
		}
	case StepRetry:
		f.Status, f.Delay = Retry, step.Delay
	case StepGiveUp:
		f.Status, f.Reason = Failed, "exhausted"
	case StepResolve:
		f.Status, f.Reason, f.ProviderID = Resolve(sctx, x.d.Provider, m.ID, "")
	}
	c.write(sctx, f, leasedAt.Add(m.LeaseLeft))
}

// settle ends a message without sending it again: it crashed too often
// (S38), or its recipient withdrew after an ambiguous attempt (D4). The
// provider's record of its key decides.
func (c *channelRun) settle(ctx context.Context, token string, s Settle) {
	defer c.finish()
	sctx := context.WithoutCancel(ctx)
	status, reason, id := Resolve(sctx, c.x.d.Provider, s.ID, s.Skip)
	why := "crashed too often"
	if s.Skip != "" {
		why = "withdrawn after an ambiguous attempt"
	}
	c.write(sctx, Finish{ID: s.ID, CampaignID: s.CampaignID, Token: token, Status: status, Reason: reason, ProviderID: id, Ambiguous: true,
		LastError: why}, time.Now().Add(s.LeaseLeft))
}

// fits reports whether a request leaving at slot can finish, be followed by
// a status query when it was the last ambiguous attempt (D4), and have its
// result written while the lease lasts (S37); a slot that does not fit is
// given back for a later batch.
func fits(slot time.Time, timeout time.Duration, leaseEnd time.Time) bool {
	return !slot.Add(2*timeout + time.Second).After(leaseEnd)
}

// batchFor is the number of messages to lease at once: the configured batch,
// but never more than the slots one lease can use (S37, R15d). At a low rate
// a full batch would reserve slots it then has to give back.
func batchFor(cfg Config, interval time.Duration) int {
	room := cfg.Lease - 2*cfg.ProviderTimeout - time.Second - cfg.Lead
	n := 1
	if interval > 0 && room > 0 {
		n = int(room / interval)
	}
	return max(1, min(cfg.Batch, n))
}

// write applies a result, retrying a database failure until the lease ends
// (R35e); after that the lease expires and the message is taken again.
func (c *channelRun) write(ctx context.Context, f Finish, until time.Time) {
	retried := false
	for {
		ok, err := Apply(ctx, c.x.d.Results, f)
		if err == nil {
			// After a failed try the write may have committed with its answer
			// lost: then the row already holds this result.
			if !ok && retried {
				ok = c.alreadyWritten(ctx, f)
			}
			if ok {
				c.x.d.Metrics.Recorded(metrics.Result{
					Channel: c.ch, Attempted: f.Attempted, Outcome: f.Outcome, HTTPStatus: f.HTTPStatus,
					Latency: f.Latency, Status: string(f.Status), Reason: f.Reason,
				})
			} else {
				c.x.d.Log.Warn("result dropped: the lease was lost", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID)
			}
			return
		}
		if time.Now().After(until) {
			c.x.d.Log.Error("result not written", "channel", c.ch, "campaign_id", f.CampaignID, "message_id", f.ID, "error", err.Error())
			return
		}
		retried = true
		t := time.NewTimer(100 * time.Millisecond)
		<-t.C
	}
}

// alreadyWritten reports whether a message holds the result f, written by an
// earlier try whose answer was lost: no lease, f's status and attempt count.
func (c *channelRun) alreadyWritten(ctx context.Context, f Finish) bool {
	var ok bool
	err := c.x.d.Results.QueryRow(ctx, `SELECT lease_token IS NULL AND status = $2
		AND (NOT $3 OR EXISTS (SELECT 1 FROM send_attempts a WHERE a.message_id = m.id AND a.attempt = m.attempts))
		FROM messages m WHERE id = $1::uuid`, f.ID, string(f.Status), f.Attempted).Scan(&ok)
	return err == nil && ok
}

// release gives messages back with a short context of its own: it also runs
// while the worker shuts down.
func (c *channelRun) release(token string, ids []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := Release(ctx, c.x.d.Control, token, ids); err != nil {
		c.x.d.Log.Error("release failed", "channel", c.ch, "error", err.Error())
	}
}

func idsOf(ms []Leased) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}

// wait sleeps for d; false when ctx ended first.
func wait(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func sleep(ctx context.Context, d time.Duration) { wait(ctx, d) }
