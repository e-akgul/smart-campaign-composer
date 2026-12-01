package dispatch

import (
	"cmp"
	"context"
	"log/slog"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/ids"
	"scc/internal/logx"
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
	LateTolerance   time.Duration // a send later than its slot, or this much sooner than the worker's pace allows, takes a new slot
	Lease           time.Duration
	ProviderTimeout time.Duration
	BackoffBase     time.Duration
	BackoffCap      time.Duration
	MaxAttempts     int
	MaxWait         time.Duration // since the first attempt (K1)
	Drain           time.Duration // SIGTERM budget (R35a)
	// DBTimeout bounds one database call of a round (prepare, slots, one
	// try of a result write): a database that hangs without answering does
	// not stop the channel (audit, group 1). Zero means 10 s.
	DBTimeout time.Duration
	Render    RenderConfig
	// Reserve replaces Reserve in tests (a reservation reply that comes back
	// late); nil means Reserve.
	Reserve ReserveFunc
}

// DefaultConfig is the configuration of compose (D1, D2, D4).
func DefaultConfig() Config {
	return Config{
		Rate: 90, Batch: 64, MaxOutstanding: 128, Senders: 64, Lead: 250 * time.Millisecond, Poll: 250 * time.Millisecond,
		LateTolerance: 5 * time.Millisecond, Lease: 30 * time.Second, ProviderTimeout: 5 * time.Second,
		BackoffBase: 2 * time.Second, BackoffCap: 60 * time.Second, MaxAttempts: 6, MaxWait: 5 * time.Minute,
		Drain: 10 * time.Second, DBTimeout: 10 * time.Second,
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
	d     Deps
	clock dbClock // the slots' database clock on this process's clock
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
		if !c.safeRound(ctx) {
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

// safeRound is round with a panic logged and treated as an idle round: the
// messages the round still held go back at once (round's own recover), so
// a panic does not count as a crash of each of them (review A #5); the
// channel goes on.
func (c *channelRun) safeRound(ctx context.Context) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			c.x.d.Log.Error("channel round panicked", "channel", c.ch, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
			ok = false
		}
	}()
	return c.round(ctx)
}

// held is the set of leased messages a round has not handed on yet (to a
// send, a settle, or back with a release).
type held map[string]struct{}

func (h held) drop(id string) { delete(h, id) }

func (h held) ids() []string {
	out := make([]string, 0, len(h))
	for id := range h {
		out = append(out, id)
	}
	return out
}

func (c *channelRun) dbTimeout() time.Duration {
	if t := c.x.d.Config.DBTimeout; t > 0 {
		return t
	}
	return 10 * time.Second
}

// round leases, prepares and schedules one batch; false when nothing was due
// or a step failed (the channel then waits its poll before the next round,
// instead of leasing and releasing in a hot loop).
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
	// A panic below gives back what the round still holds, then goes on to
	// safeRound (review A #5).
	h := held{}
	for _, m := range batch {
		h[m.ID] = struct{}{}
	}
	defer func() {
		if r := recover(); r != nil {
			if ids := h.ids(); len(ids) > 0 {
				c.release(token, ids)
			}
			panic(r)
		}
	}()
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
	pctx, pcancel := context.WithTimeout(ctx, c.dbTimeout())
	ready, settle, ended, err := Prepare(pctx, x.d.Control, token, batch, cfg.Render)
	pcancel()
	// Skips committed before a later failure are counted too.
	for k, n := range ended {
		x.d.Metrics.Skipped(c.ch, k[0], k[1], n)
	}
	if err != nil {
		if ctx.Err() == nil { // a shutdown is not a failure (review A #11)
			x.d.Log.Error("prepare failed", "channel", c.ch, "error", err.Error())
		}
		c.release(token, idsOf(batch))
		return false
	}
	for _, m := range batch {
		h.drop(m.ID) // skipped or failed by Prepare: no longer leased
	}
	for _, m := range ready {
		h[m.ID] = struct{}{}
	}
	for _, s := range settle {
		c.start()
		go c.settle(ctx, token, s)
	}
	if len(ready) == 0 {
		return true
	}
	slots, err := c.reserve(ctx, len(ready))
	if err != nil {
		if ctx.Err() == nil {
			x.d.Log.Error("reserve failed", "channel", c.ch, "error", err.Error())
		}
		ids := make([]string, len(ready))
		for i, m := range ready {
			ids[i] = m.ID
		}
		c.release(token, ids)
		return false
	}
	// Each slot goes out at its moment on the database clock, mapped to ours:
	// a reply that came back late does not move the batch (the first slots
	// are then past and take new ones), so one worker's batch cannot land on
	// another's, nor on its own previous one (D2).
	for k, m := range ready {
		deadline := x.clock.local(slots.Start.Add(time.Duration(k) * slots.Interval))
		h.drop(m.ID)
		if !fits(deadline, cfg.ProviderTimeout, leasedAt.Add(m.LeaseLeft)) {
			c.release(token, []string{m.ID})
			continue
		}
		c.start()
		go c.send(ctx, token, m, deadline, leasedAt)
	}
	c.lastSlot.Store(x.clock.local(slots.Start.Add(time.Duration(len(ready)-1) * slots.Interval)).UnixNano())
	return true
}

// reserve takes n slots of the channel and feeds the clock mapping with the
// reservation's timing.
func (c *channelRun) reserve(ctx context.Context, n int) (Slots, error) {
	f := c.x.d.Config.Reserve
	if f == nil {
		f = Reserve
	}
	rctx, cancel := context.WithTimeout(ctx, c.dbTimeout())
	defer cancel()
	s, err := f(rctx, c.x.d.Control, c.ch, n, c.interval, slotLead)
	if err == nil {
		c.x.clock.observe(s.Sent, s.Received, s.At)
	}
	return s, err
}

// paced reports whether this worker may send on the channel now and, if
// so, books the moment (a local GCRA): its theoretical next send moves on by
// one interval with every send, and a send may leave from the late
// tolerance before it, so the tolerance never adds up. It is a second guard
// next to the clock mapping: should the mapping be wrong for a moment (its
// first sample came over a slow reply), this worker's own sends still stay
// apart. A send that comes too soon takes a new slot, like a late one (D2).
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
// send that would leave later than its slot by more than the tolerance, or
// sooner than this worker's pace allows, takes a new slot instead of
// joining the next ones (D2). On shutdown a message still waiting is
// released as it was; one already sent finishes.
func (c *channelRun) send(ctx context.Context, token string, m Ready, deadline, leasedAt time.Time) {
	defer c.finish()
	defer c.recoverMessage(m.ID)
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
		s, err := c.reserve(ctx, 1)
		if err != nil {
			c.release(token, []string{m.ID})
			return
		}
		x.d.Metrics.SlotMiss(c.ch)
		deadline = x.clock.local(s.Start)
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
	defer c.recoverMessage(s.ID)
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
		// One try at a time is bounded: a write that hangs is tried again
		// until the lease ends, not waited for forever.
		actx, cancel := context.WithTimeout(ctx, min(c.dbTimeout(), max(time.Until(until), time.Second)))
		ok, err := Apply(actx, c.x.d.Results, f)
		cancel()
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
// recoverMessage keeps a panic in the work on one message from taking the
// worker down (review A #8). The message keeps its lease: when it expires
// the message is taken again and counts a crash, so a message that panics
// every time ends after five of them (S38) instead of looping; one that was
// sent in the meantime is repeated with the same key (D3).
func (c *channelRun) recoverMessage(id string) {
	if r := recover(); r != nil {
		c.x.d.Log.Error("message work panicked", "channel", c.ch, "message_id", id, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
	}
}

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
