package worker_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/mockprovider"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// fast is a dispatcher for scripted tests: a high rate, and a provider
// timeout well above the mock's answer time even on a loaded CI runner
// with the race detector, so that no answer the test scripted turns into an
// ambiguous timeout and an extra attempt.
func fast(c *dispatch.Config) {
	c.Rate = 1000
	c.ProviderTimeout = 2 * time.Second
}

// fastTimeout is fast for the tests whose provider holds its answer on
// purpose (FaultTimeout): the client gives up after 300 ms.
func fastTimeout(c *dispatch.Config) {
	fast(c)
	c.ProviderTimeout = 300 * time.Millisecond
}

// scripted is a provider that follows plan and has no limit of its own: the
// scripted tests send far faster than 100/s on purpose.
func scripted(plan func(string, int) mockprovider.Fault) mockprovider.Config {
	return mockprovider.Config{Plan: plan, RateLimit: 1 << 20}
}

func count(t *testing.T, d *testdb.DB, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// waitDone waits until the campaign leaves sending.
func waitDone(t *testing.T, d *testdb.DB, id string, within time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		var status string
		if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(status, "completed") {
			return status
		}
		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	t.Fatalf("campaign %s still sending after %v", id, within)
	return ""
}

// waitCount waits until a count query with the campaign id gives at least one.
func waitCount(t *testing.T, d *testdb.DB, sql, id string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if count(t, d, sql, id) > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	t.Fatalf("still nothing after 10 s: %s", sql)
}

func check(t *testing.T, d *testdb.DB, id string) []testkit.ChannelCheck {
	t.Helper()
	cs := testkit.SendCheck(t, d.Admin, id)
	for _, c := range cs {
		if c.Sent != c.Accepted || c.DuplicateAddresses != 0 || c.DoubleAccept != 0 || c.RateLimited != 0 || c.Requests != c.Attempts {
			t.Errorf("send-check %+v", c)
		}
		// Our side of the 1 s window is measured wherever anything was
		// sent (the tests run faster than 90/s; the limit itself is checked
		// in TestTwoWorkersShareTheLimit).
		if c.Attempts > 0 && c.SentPeak < 1 {
			t.Errorf("send-check our peak %d: %+v", c.SentPeak, c)
		}
	}
	return cs
}

// S24, R17f: N 5xx failures, then success: sent after N+1 attempts,
// every attempt recorded.
func TestRetryUntilSent(t *testing.T) {
	d := testdb.Seeded(t)
	plan := func(key string, attempt int) mockprovider.Fault {
		if attempt <= 2 {
			return mockprovider.Fault5xx
		}
		return mockprovider.FaultNone
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND (status <> 'sent' OR attempts <> 3)`, id); n != 0 {
		t.Fatalf("%d messages not sent at the third attempt", n)
	}
	cs := check(t, d, id)
	if cs[0].Attempts != 3*cs[0].Total {
		t.Fatalf("%d attempts recorded for %d messages", cs[0].Attempts, cs[0].Total)
	}
}

// R17f, R35f: a provider that always fails: failed(exhausted) at the sixth
// attempt, the campaign completes with failures; nothing loops.
func TestPermanentFailureStopsAtSix(t *testing.T) {
	d := testdb.Seeded(t)
	plan := func(string, int) mockprovider.Fault { return mockprovider.Fault5xx }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast, FastForward: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed_with_failures" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
		AND NOT (status = 'failed' AND reason = 'exhausted' AND attempts = 6)`, id); n != 0 {
		t.Fatalf("%d messages not failed(exhausted) at six", n)
	}
}

// S25, R17b, Y11: after a 429 the next attempt waits at least Retry-After.
func TestRetryAfterIsHonored(t *testing.T) {
	d := testdb.Seeded(t)
	plan := func(key string, attempt int) mockprovider.Fault {
		if attempt == 1 {
			return mockprovider.Fault429
		}
		return mockprovider.FaultNone
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{
		Provider: func() mockprovider.Config { c := scripted(plan); c.RetryAfter = 20 * time.Second; return c }(),
		Dispatch: fast, FastForward: true,
	})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts a JOIN send_attempts b ON b.message_id = a.message_id AND b.attempt = 2
		WHERE a.campaign_id = $1 AND a.attempt = 1 AND b.started_at - a.started_at < interval '20 seconds'`, id); n != 0 {
		t.Fatalf("%d messages retried before Retry-After", n)
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND attempt = 1 AND http_status = 429`, id); n == 0 {
		t.Fatal("no 429 at all")
	}
}

// D4, S23, S28: an answer that never comes after the provider accepted: the
// retries are ambiguous, and when they run out the provider's record decides:
// sent, accepted once.
func TestAmbiguousOutcomeResolution(t *testing.T) {
	d := testdb.Seeded(t)
	plan := func(string, int) mockprovider.Fault { return mockprovider.FaultTimeout }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{
		Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
		Dispatch: fastTimeout, FastForward: true,
	})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
		{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
		AND NOT (status = 'sent' AND attempts = 6 AND ambiguous)`, id); n != 0 {
		t.Fatalf("%d messages not settled as sent after six ambiguous attempts", n)
	}
	check(t, d, id)
}

// D4, S27: a different body under a key the provider already accepted is our
// bug: failed(payload_mismatch), never retried.
func TestPayloadMismatchIsOurError(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	ctx := context.Background()
	if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
		(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
		SELECT id::text, 'sms', sha256('other'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_x', clock.app_now()
		FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 1`, id); err != nil {
		t.Fatal(err)
	}
	s2 := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
	_ = s2
	if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
		AND reason = 'payload_mismatch' AND attempts = 1`, id); n != 1 {
		t.Fatalf("%d payload mismatches", n)
	}
}

// R35a, S19: on shutdown the worker stops leasing, lets the requests in
// flight finish and gives the waiting messages back as they were.
func TestShutdownReleasesWaitingMessages(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 20 }})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	waitCount(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
	s.StopWorker()
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'in_flight'`, id); n != 0 {
		t.Fatalf("%d messages left in flight", n)
	}
	sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent'`, id)
	back := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'pending' AND attempts = 0 AND crash_count = 0`, id)
	total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
	if sent == 0 || sent+back != total {
		t.Fatalf("sent %d, back %d, total %d", sent, back, total)
	}
}

// R15a, R15b, Y10: two workers share one limit per channel: neither our
// side (when the requests left) nor the provider (when they arrived) sees
// more than rate+1 requests in any 1 s window, and the provider never says
// "too fast".
func TestTwoWorkersShareTheLimit(t *testing.T) {
	d := testdb.Seeded(t)
	slow := func(c *dispatch.Config) { c.Rate, c.Batch, c.MaxOutstanding = 20, 4, 8 }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: mockprovider.Config{RateLimit: 22}, Dispatch: slow, Workers: 2})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, `{"conditions":[{"field":"city","op":"in","values":["trabzon"]},
		{"field":"purchase_count","op":"gte","value":1,"window_days":30}]}`)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	for _, c := range check(t, d, id) {
		if c.SentPeak > 21 || c.Peak > 21 || c.Total < 20 {
			t.Fatalf("peak sent %d, arrived %d for %d messages at 20/s", c.SentPeak, c.Peak, c.Total)
		}
	}
}

// D4, R6c, D24: the recipients withdraw while their first attempt is lost
// after the provider accepted it. They are not sent to again, and what the
// provider accepted counts as sent: the dashboard and the provider agree.
func TestWithdrawalAfterAnAmbiguousAttemptKeepsTheProviderRecord(t *testing.T) {
	d := testdb.Seeded(t)
	var once sync.Once
	plan := func(key string, attempt int) mockprovider.Fault {
		once.Do(func() {
			if _, err := d.Admin.Exec(context.Background(), `UPDATE users SET sms_consent = false WHERE city_code = 'istanbul'`); err != nil {
				t.Error(err)
			}
		})
		if attempt == 1 {
			return mockprovider.FaultTimeout
		}
		return mockprovider.FaultNone
	}
	s := testkit.StartFullStack(t, d, testkit.FullOptions{
		Provider: func() mockprovider.Config { c := scripted(plan); c.HoldMax = time.Second; return c }(),
		Dispatch: fastTimeout, FastForward: true,
	})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	check(t, d, id)
	if n := count(t, d, `SELECT count(*) FROM (SELECT key FROM mock_provider.request_log GROUP BY key HAVING count(*) > 1) k`); n != 0 {
		t.Fatalf("%d keys sent again after the recipient withdrew", n)
	}
	sent := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'sent' AND ambiguous AND attempts = 1`, id)
	skipped := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'skipped' AND reason = 'no_consent'`, id)
	if sent == 0 || skipped == 0 || sent+skipped != count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id) {
		t.Fatalf("sent %d, skipped %d", sent, skipped)
	}
}

// D1, D4, S38: a message that crashed five times while in flight is not sent
// again: the provider's record of its key settles it, and no attempt is
// counted.
func TestCrashedTooOftenIsNotSentAgain(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, NoWorker: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	ctx := context.Background()
	var accepted, unknown string
	if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
		FROM messages WHERE campaign_id = $1`, id).Scan(&accepted, &unknown); err != nil {
		t.Fatal(err)
	}
	both := []string{accepted, unknown}
	// Both were in flight four times when a worker died; the provider has
	// the first one.
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'in_flight', lease_token = gen_random_uuid(),
		crash_count = 4, attempts = 1, ambiguous = true, first_attempt_at = clock.app_now(),
		next_attempt_at = clock.app_now() - interval '1 second' WHERE id = ANY($1::uuid[])`, both); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `INSERT INTO mock_provider.reservations
		(key, channel, payload_hash, reservation_token, status, reserved_at, to_address, payload, provider_message_id, accepted_at)
		SELECT id::text, 'sms', sha256('x'::bytea), gen_random_uuid(), 'accepted', clock.app_now(), address_norm, '{}', 'pm_crashed', clock.app_now()
		FROM messages WHERE id = $1`, accepted); err != nil {
		t.Fatal(err)
	}
	_ = testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
	if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
		t.Fatalf("status %s", st)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'sent'
		AND provider_message_id = 'pm_crashed' AND attempts = 1 AND crash_count = 5`, accepted); n != 1 {
		t.Fatal("the accepted message is not settled as sent")
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'failed'
		AND reason = 'exhausted' AND attempts = 1`, unknown); n != 1 {
		t.Fatal("the message the provider does not know is not failed(exhausted)")
	}
	if n := count(t, d, `SELECT count(*) FROM mock_provider.request_log WHERE key = ANY($1)`, both); n != 0 {
		t.Fatalf("%d requests for messages that crashed too often", n)
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE message_id = ANY($1::uuid[])`, both); n != 0 {
		t.Fatalf("%d attempts recorded for them", n)
	}
}

// R17c, D4: a request the provider rejects is not retried: failed(rejected)
// after one attempt, recorded once.
func TestRejectionIsNotRetried(t *testing.T) {
	d := testdb.Seeded(t)
	plan := func(string, int) mockprovider.Fault { return mockprovider.FaultReject }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(plan), Dispatch: fast})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed_with_failures" {
		t.Fatalf("status %s", st)
	}
	total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1
		AND status = 'failed' AND reason = 'rejected' AND attempts = 1`, id); n != total {
		t.Fatalf("%d of %d failed(rejected) at the first attempt", n, total)
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE campaign_id = $1 AND outcome = 'rejected' AND http_status = 422`, id); n != total {
		t.Fatalf("%d rejections recorded for %d messages", n, total)
	}
	check(t, d, id)
}

// D24, D4: a refused connection is an attempt the provider never saw. The
// check compares the provider's requests with the attempts that reached it,
// so a send through a short provider outage still passes.
func TestSendCheckCountsOnlyAttemptsThatReachedTheProvider(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	// A refused attempt as the worker records it: no HTTP status, retryable.
	if _, err := d.Admin.Exec(context.Background(), `INSERT INTO send_attempts
		(message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
		SELECT id, 2, campaign_id, channel, clock.app_now(), 1, NULL, 'retryable'
		FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 1`, id); err != nil {
		t.Fatal(err)
	}
	check(t, d, id)
}

// Y25, R8f, D15: the SMS footer frozen at approval goes out at the end of
// every SMS and counts toward its 160.
func TestTheApprovedFooterGoesOut(t *testing.T) {
	d := testdb.Seeded(t)
	footer := "RET yazip 4545e gonder"
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Options: testkit.Options{SMSFooter: footer}, Provider: scripted(nil), Dispatch: fast})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 30*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	check(t, d, id)
	if n := count(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND approved_sms_footer = $2`, id, footer); n != 1 {
		t.Fatal("the approval did not freeze the footer")
	}
	total := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
	if n := count(t, d, `SELECT count(*) FROM mock_provider.reservations r JOIN messages m ON m.id::text = r.key
		WHERE m.campaign_id = $1 AND r.status = 'accepted'
		AND right(r.payload->>'text', $3) = $2 AND char_length(r.payload->>'text') <= 160`, id, "\n"+footer, len(footer)+1); n != total || total == 0 {
		t.Fatalf("%d of %d SMS end with the footer within 160", n, total)
	}
}

// D28, R15b, Y10: a planned campaign is started by the workers when its
// moment comes, once even with two workers, and goes out like any send:
// every message once, the provider's limit kept.
func TestWorkersStartAScheduledCampaignOnce(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Workers: 2})
	id := testkit.ApprovedCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
	var now time.Time
	if err := d.Admin.QueryRow(context.Background(), `SELECT clock.app_now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	at := now.Add(2 * time.Minute).Format(time.RFC3339)
	if st := testkit.Call(t, s.URL, "POST", "/api/campaigns/"+id+"/schedule", map[string]any{"send_at": at}, 3, nil); st != 200 {
		t.Fatalf("schedule: %d", st)
	}
	// Not before its time: TestScheduleAnApprovedCampaign (api) checks it on
	// the clock without waiting for the workers' tick.
	d.Advance(t, 3*time.Minute)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	var lists int
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id).Scan(&lists); err != nil {
		t.Fatal(err)
	}
	if lists != 2 {
		t.Fatalf("%d frozen lists, want 2", lists)
	}
	for _, c := range check(t, d, id) {
		if c.Sent != c.Total || c.Total == 0 {
			t.Fatalf("send-check %+v", c)
		}
	}
}
