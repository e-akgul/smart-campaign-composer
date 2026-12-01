package worker_test

import (
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/mockprovider"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// crashable is fast with a short lease, so a crashed worker's messages come
// back within seconds (the ratios of compose's 30 s lease and 5 s timeout).
func crashable(c *dispatch.Config) {
	fast(c)
	c.Lease = 4 * time.Second
	c.ProviderTimeout = time.Second
	c.Drain = 500 * time.Millisecond
}

// crashCheck is check after a crash: a request may have reached the provider
// with its result never written, so only requests >= attempts holds; every
// sent message is accepted exactly once and no address got two.
func crashCheck(t *testing.T, d *testdb.DB, id string) []testkit.ChannelCheck {
	t.Helper()
	cs := testkit.SendCheck(t, d.Admin, id)
	for _, c := range cs {
		if c.Sent != c.Total || c.Sent != c.Accepted || c.DuplicateAddresses != 0 || c.DoubleAccept != 0 ||
			c.RateLimited != 0 || c.Requests < c.Attempts {
			t.Errorf("send-check after a crash %+v", c)
		}
	}
	return cs
}

// smallRule selects about twenty SMS recipients.
const smallRule = `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
	{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`

func requests(t *testing.T, d *testdb.DB) int {
	t.Helper()
	return count(t, d, `SELECT count(*) FROM mock_provider.request_log`)
}

func waitFor(t *testing.T, what string, within time.Duration, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(within)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("after %v still not: %s", within, what)
		}
		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
}

// S12, S22, R35b: a worker that leased messages and reserved their slots
// dies before sending them; nothing reached the provider for them and the
// slots are wasted. When the lease expires a new worker takes them again
// (crash_count 1) and sends each exactly once, still within the limit.
func TestWorkerDiesBeforeTheRequest(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	slow := func(c *dispatch.Config) { crashable(c); c.Rate = 5 }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: slow, Proxied: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
	waitFor(t, "a leased message", 5*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight'`, id) > 1
	})
	s.Worker(0).Crash()
	unsent := count(t, d, `SELECT count(*) FROM messages m WHERE campaign_id = $1 AND status = 'in_flight'
		AND NOT EXISTS (SELECT 1 FROM mock_provider.request_log r WHERE r.key = m.id::text)`, id)
	if unsent == 0 {
		t.Fatal("no leased message was left unsent by the crash")
	}
	w := s.StartWorker(t)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	for _, c := range crashCheck(t, d, id) {
		if c.Peak > 6 {
			t.Fatalf("%d requests in one second at 5/s", c.Peak)
		}
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count = 1`, id); n < unsent {
		t.Fatalf("%d messages counted a crash, %d were left unsent", n, unsent)
	}
	if got := testkit.Scrape(t, w.Metrics).Sum("scc_lease_reclaims_total"); int(got) < unsent {
		t.Fatalf("reclaims metric %v, %d left unsent", got, unsent)
	}
}

// S13, S23, R16c: the worker dies after the provider accepted, before the
// answer came. The new worker sends again under the same key and gets the
// first acceptance back: one acceptance per message.
func TestWorkerDiesBeforeTheResponse(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	plan := func(_ string, attempt int) mockprovider.Fault {
		if attempt == 1 {
			return mockprovider.FaultTimeout
		}
		return mockprovider.FaultNone
	}
	prov := scripted(plan)
	prov.HoldMax = 3 * time.Second
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: prov, Dispatch: crashable, Proxied: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	waitFor(t, "accepted requests", 5*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE outcome = 'timeout_after_accept'`) >= 10
	})
	s.Worker(0).Crash()
	held := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight' AND attempts = 0`, id)
	if held == 0 {
		t.Fatal("no message was in flight at the crash")
	}
	s.StartWorker(t)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	crashCheck(t, d, id)
	if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE outcome = 'replayed'`); n == 0 {
		t.Fatal("no message was answered from the first acceptance")
	}
}

// lockedBuffer collects worker logs.
type lockedBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// S14, R38b: the worker gets the answers but cannot write them (its database
// is gone), then dies. Its log names the campaign and the message of every
// result it could not write; the new worker sends again and the provider
// answers from the first acceptance.
func TestWorkerDiesBeforeWritingTheResult(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	logs := &lockedBuffer{}
	slow := func(c *dispatch.Config) { crashable(c); c.Rate = 50 }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{
		Provider: scripted(nil), Dispatch: slow, Proxied: true,
		WorkerLog: slog.New(slog.NewJSONHandler(logs, nil)),
	})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	w := s.Worker(0)
	waitFor(t, "a sent message", 5*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) > 0
	})
	before := requests(t, d)
	w.DB.Cut()
	waitFor(t, "requests while the database is cut", 5*time.Second, func() bool { return requests(t, d) > before })
	waitFor(t, "a result given up", 10*time.Second, func() bool { return strings.Contains(logs.String(), "result not written") })
	w.Crash()

	s.StartWorker(t)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	crashCheck(t, d, id)
	lost := 0
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(line), &m) != nil || m["msg"] != "result not written" {
			continue
		}
		lost++
		if m["campaign_id"] != id || m["message_id"] == "" || m["message_id"] == nil {
			t.Errorf("log line without campaign or message: %v", m)
		}
	}
	if lost == 0 {
		t.Fatal("no unwritten result was logged")
	}
}

// R35c, R16c, S38: in the middle of a 2,000+ message send the worker dies and
// a new one starts: nothing is lost, nothing is sent twice.
func TestCrashAndRestartInTheMiddleOfALargeSend(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: crashable, Proxied: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.EveryoneRule)
	total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
	if total < 2000 {
		t.Fatalf("only %d messages", total)
	}
	waitFor(t, "30 % sent", 20*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) >= total*3/10
	})
	s.Worker(0).Crash()
	s.StartWorker(t)
	if st := waitDone(t, d, id, 90*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	crashCheck(t, d, id)
}

// R35d, R17f, S26: the provider refuses connections for a while (it is
// down); the messages are retried and all sent, each connection error counts
// as an attempt, and nothing is lost.
func TestProviderOutageIsRetried(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	outage := func(c *dispatch.Config) {
		crashable(c)
		c.BackoffBase, c.BackoffCap = 100*time.Millisecond, 2*time.Second
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: outage, Proxied: true})
	w := s.Worker(0)
	w.Provider.Cut()
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	waitFor(t, "every message refused once", 10*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND attempts = 0`, id) == 0
	})
	time.Sleep(time.Second) //nolint:forbidigo // the provider stays down for a fixed time
	w.Provider.Restore(t)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	check(t, d, id)
	// Every attempt but the last was a refused connection: no HTTP status,
	// outcome retryable.
	if n := count(t, d, `SELECT count(*) FROM messages m WHERE campaign_id = $1 AND (attempts < 2 OR attempts - 1 <>
		(SELECT count(*) FROM send_attempts a WHERE a.message_id = m.id AND a.http_status IS NULL AND a.outcome = 'retryable'))`, id); n != 0 {
		t.Fatalf("%d messages whose attempts are not N refusals + 1", n)
	}
}

// R35e, S31: the worker's database is unreachable for a while: results wait,
// the worker recovers by itself, and the send completes without loss.
func TestWorkerSurvivesADatabaseOutage(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	slow := func(c *dispatch.Config) { crashable(c); c.Rate = 100 }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: slow, Proxied: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	w := s.Worker(0)
	waitFor(t, "a sent message", 5*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id) > 0
	})
	w.DB.Cut()
	time.Sleep(1500 * time.Millisecond) //nolint:forbidigo // the database stays cut for a fixed time
	w.DB.Restore(t)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	crashCheck(t, d, id)
}

// R17g: a message that backs off does not hold the others: while it waits
// for its next attempt, every other message is sent.
func TestABackingOffMessageDoesNotBlockTheOthers(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	var (
		mu    sync.Mutex
		first string
	)
	plan := func(key string, attempt int) mockprovider.Fault {
		mu.Lock()
		defer mu.Unlock()
		if first == "" {
			first = key
		}
		if key == first && attempt <= 2 {
			return mockprovider.Fault5xx
		}
		return mockprovider.FaultNone
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	// The default backoff (2 s, then 4 s) keeps the first message waiting.
	waitFor(t, "every other message sent", 4*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status <> 'sent'`, id) == 1
	})
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'retry'`, id); n != 1 {
		t.Fatalf("%d messages waiting to retry, want the one failing", n)
	}
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
}

// S18, D4: the provider holds its answers longer than the lease. The
// worker's request timeout ends every attempt well inside the lease, so no
// request outlives it; the retries under the same key settle every message
// once.
func TestProviderSilentLongerThanTheLease(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	plan := func(_ string, attempt int) mockprovider.Fault {
		if attempt == 1 {
			return mockprovider.FaultTimeout
		}
		return mockprovider.FaultNone
	}
	prov := scripted(plan)
	prov.HoldMax = 6 * time.Second // > the 4 s lease
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: prov, Dispatch: crashable, FastForward: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	crashCheck(t, d, id)
	if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND latency_ms > 1500`, id); n != 0 {
		t.Fatalf("%d attempts outlived the request timeout", n)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND crash_count > 0`, id); n != 0 {
		t.Fatalf("%d leases expired under a silent provider", n)
	}
}

// S34, D9: every timing decision is taken on the database clock. Retries
// planned ten minutes ahead go out as soon as the database clock moves ten
// minutes, whatever the worker's own clock says.
func TestDecisionsFollowTheDatabaseClock(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	plan := func(_ string, attempt int) mockprovider.Fault {
		if attempt == 1 {
			return mockprovider.Fault5xx
		}
		return mockprovider.FaultNone
	}
	far := func(c *dispatch.Config) {
		fast(c)
		c.BackoffBase, c.BackoffCap, c.MaxWait = 10*time.Minute, 10*time.Minute, time.Hour
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: far})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
	waitFor(t, "every message waiting to retry", 10*time.Second, func() bool {
		return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status <> 'retry'`, id) == 0
	})
	time.Sleep(500 * time.Millisecond) //nolint:forbidigo // checks nothing is retried within a fixed time
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND attempts > 1`, id); n != 0 {
		t.Fatalf("%d retries before the database clock moved", n)
	}
	d.Advance(t, 13*time.Minute)
	if st := waitDone(t, d, id, 10*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	check(t, d, id)
}
