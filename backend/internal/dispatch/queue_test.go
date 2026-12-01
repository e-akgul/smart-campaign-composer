package dispatch_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"scc/internal/dispatch"
	"scc/internal/provider"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// smsCampaign queues the sample audience on SMS (no worker runs).
func smsCampaign(t *testing.T) (*testdb.DB, string) {
	t.Helper()
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	return d, testkit.SendingCampaign(t, s, []string{"sms"}, testkit.SampleRule)
}

func count(t *testing.T, d *testdb.DB, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func ids(ms []dispatch.Leased) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}

const (
	tokenA = "00000000-0000-4000-8000-00000000000a"
	tokenB = "00000000-0000-4000-8000-00000000000b"
	tokenC = "00000000-0000-4000-8000-00000000000c"
)

// D1, S17, S38: two workers lease disjoint messages; a lease that expired is
// taken again and counted as a crash, capped at 5 without stopping the lease.
func TestLeaseIsExclusiveAndCountsCrashes(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	total := count(t, d, `SELECT count(*) FROM messages`)
	var (
		wg   sync.WaitGroup
		a, b []dispatch.Leased
		ea   error
		eb   error
	)
	wg.Add(2)
	go func() { defer wg.Done(); a, ea = dispatch.Lease(ctx, d.App, "sms", 100, tokenA, 30*time.Second) }()
	go func() { defer wg.Done(); b, eb = dispatch.Lease(ctx, d.App, "sms", 100, tokenB, 30*time.Second) }()
	wg.Wait()
	if ea != nil || eb != nil {
		t.Fatal(ea, eb)
	}
	all := append(ids(a), ids(b)...)
	slices.Sort(all)
	if len(all) != total || len(slices.Compact(all)) != total {
		t.Fatalf("leased %d (%d distinct) of %d", len(a)+len(b), len(slices.Compact(all)), total)
	}
	if m := a[0]; m.Attempts != 0 || m.CrashCount != 0 || m.LeaseLeft < 29*time.Second || m.SinceFirst != nil || m.Address == "" {
		t.Fatalf("leased message %+v", m)
	}
	if again, _ := dispatch.Lease(ctx, d.App, "sms", 100, tokenC, 30*time.Second); len(again) != 0 {
		t.Fatalf("%d leased twice", len(again))
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET crash_count = 5 WHERE id = $1`, a[0].ID); err != nil {
		t.Fatal(err)
	}
	d.Advance(t, 31*time.Second)
	relet, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenC, 30*time.Second)
	if err != nil || len(relet) != total {
		t.Fatalf("relet %d of %d: %v", len(relet), total, err)
	}
	for _, m := range relet {
		want := 1
		if m.ID == a[0].ID {
			want = 5
		}
		if m.CrashCount != want || !m.Ambiguous {
			t.Fatalf("relet %s: crash %d ambiguous %v, want %d", m.ID, m.CrashCount, m.Ambiguous, want)
		}
	}
}

// D1, S20: a clean release gives the message back as it was; the counters do
// not move.
func TestCleanReleaseRestoresState(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	got, err := dispatch.Lease(ctx, d.App, "sms", 10, tokenA, 30*time.Second)
	if err != nil || len(got) != 10 {
		t.Fatalf("lease: %d %v", len(got), err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET attempts = 2, first_attempt_at = clock.app_now() WHERE id = $1`, got[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := dispatch.Release(ctx, d.App, tokenA, ids(got)); err != nil {
		t.Fatal(err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = ANY($1::uuid[]) AND lease_token IS NULL
		AND status = CASE WHEN attempts = 0 THEN 'pending' ELSE 'retry' END AND crash_count = 0`, ids(got)); n != 10 {
		t.Fatalf("%d of 10 released cleanly", n)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'retry' AND attempts = 2`, got[0].ID); n != 1 {
		t.Fatal("a message with attempts did not go back to retry")
	}
}

// S15, R17d: only the lease's token writes a result, together with the
// attempt's record.
func TestStaleTokenCannotWrite(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	got, err := dispatch.Lease(ctx, d.App, "sms", 1, tokenA, 30*time.Second)
	if err != nil || len(got) != 1 {
		t.Fatalf("lease: %v", err)
	}
	f := dispatch.Finish{ID: got[0].ID, Token: tokenB, Status: dispatch.Sent, Attempted: true, ProviderID: "pm_1",
		Started: time.Now().Add(-300 * time.Millisecond), Latency: 280 * time.Millisecond, HTTPStatus: 200, Outcome: "accepted"}
	if ok, err := dispatch.Apply(ctx, d.App, f); ok || err != nil {
		t.Fatalf("stale token wrote: %v %v", ok, err)
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts`); n != 0 {
		t.Fatalf("%d attempts recorded for a stale token", n)
	}
	f.Token = tokenA
	if ok, err := dispatch.Apply(ctx, d.App, f); !ok || err != nil {
		t.Fatalf("the lease could not write: %v %v", ok, err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'sent' AND attempts = 1
		AND provider_message_id = 'pm_1' AND sent_at IS NOT NULL AND first_attempt_at IS NOT NULL AND lease_token IS NULL`, got[0].ID); n != 1 {
		t.Fatal("the result is not written")
	}
	if n := count(t, d, `SELECT count(*) FROM send_attempts WHERE message_id = $1 AND attempt = 1 AND outcome = 'accepted'
		AND http_status = 200 AND latency_ms = 280 AND started_at < created_at`, got[0].ID); n != 1 {
		t.Fatal("the attempt is not recorded")
	}
}

// D2: slots of a channel never come closer than the interval, whichever
// worker took them.
func TestSlotsAreSpaced(t *testing.T) {
	d := testdb.Seeded(t)
	ctx := context.Background()
	interval := 4 * time.Millisecond
	var (
		mu    sync.Mutex
		times []time.Time
		wg    sync.WaitGroup
	)
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 10; i++ {
				s, err := dispatch.Reserve(ctx, d.App, "sms", 5, interval, 0)
				if err != nil || s.N != 5 || s.Interval != interval {
					t.Errorf("reserve: %+v %v", s, err)
					return
				}
				mu.Lock()
				for k := 0; k < s.N; k++ {
					times = append(times, s.Start.Add(time.Duration(k)*interval))
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	slices.SortFunc(times, func(a, b time.Time) int { return a.Compare(b) })
	if len(times) != 100 {
		t.Fatalf("%d slots", len(times))
	}
	for i := 1; i < len(times); i++ {
		if gap := times[i].Sub(times[i-1]); gap < interval {
			t.Fatalf("slots %d and %d are %v apart", i-1, i, gap)
		}
	}
}

// R6c, S36, D3, S21: preparing re-checks consent and contact, renders a
// message once and sends the same bytes on every attempt.
func TestPrepareSkipsAndRendersOnce(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
	batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
	if err != nil || len(batch) < 3 {
		t.Fatalf("lease: %d %v", len(batch), err)
	}
	revoked, noPhone := batch[0].UserID, batch[1].UserID
	if _, err := d.Admin.Exec(ctx, `UPDATE users SET sms_consent = false WHERE id = $1`, revoked); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE users SET phone_e164 = NULL WHERE id = $1`, noPhone); err != nil {
		t.Fatal(err)
	}
	ready, poison, ended, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
	if err != nil || len(poison) != 0 || len(ready) != len(batch)-2 {
		t.Fatalf("prepare: %d ready, %d poison, %v", len(ready), len(poison), err)
	}
	// What Prepare finished is reported for the metrics (D25).
	if len(ended) != 2 || ended[[2]string{"skipped", "no_consent"}] != 1 || ended[[2]string{"skipped", "invalid_contact"}] != 1 {
		t.Fatalf("ended %v", ended)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE (user_id = $1 AND status = 'skipped' AND reason = 'no_consent')
		OR (user_id = $2 AND status = 'skipped' AND reason = 'invalid_contact')`, revoked, noPhone); n != 2 {
		t.Fatal("the withdrawn recipients are not skipped")
	}
	first := map[string]string{}
	for _, r := range ready {
		var p struct{ To, Text string }
		if err := json.Unmarshal(r.Payload, &p); err != nil || p.To != r.Address || p.Text == "" || strings.Contains(p.Text, "{{") {
			t.Fatalf("payload %s: %v", r.Payload, err)
		}
		first[r.ID] = string(r.Payload)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = ANY($1::uuid[]) AND rendered ? 'text'`, ids(batch[2:])); n != len(ready) {
		t.Fatalf("%d of %d rendered and stored", n, len(ready))
	}
	// A name changed after the first render does not change what goes out.
	if _, err := d.Admin.Exec(ctx, `UPDATE users SET first_name = 'Başka'`); err != nil {
		t.Fatal(err)
	}
	if err := dispatch.Release(ctx, d.App, tokenA, ids(batch)); err != nil {
		t.Fatal(err)
	}
	again, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenB, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ready, _, _, err = dispatch.Prepare(ctx, d.App, tokenB, again, rc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ready {
		if first[r.ID] != string(r.Payload) {
			t.Fatalf("%s: other bytes on the next attempt:\n%s\n%s", r.ID, first[r.ID], r.Payload)
		}
	}
}

// D4, S28: a message that ran out after an ambiguous attempt is settled by
// the provider's record of its key. A withdrawn recipient's message with no
// record is a skip, not a failure. Only the provider's own "not_found"
// means no record: any other 404 is an unknown outcome.
func TestResolveMapsTheProviderRecord(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimPrefix(r.URL.Path, "/v1/messages/") {
		case "accepted":
			_, _ = w.Write([]byte(`{"status":"accepted","id":"pm_7"}`))
		case "processing":
			_, _ = w.Write([]byte(`{"status":"processing"}`))
		case "broken":
			w.WriteHeader(http.StatusInternalServerError)
		case "lost":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<html>not here</html>`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"status":"not_found"}`))
		}
	}))
	defer srv.Close()
	p := provider.New(srv.URL, time.Second)
	for _, c := range []struct {
		key, skip string
		want      [3]string
	}{
		{"accepted", "", [3]string{string(dispatch.Sent), "", "pm_7"}},
		{"missing", "", [3]string{string(dispatch.Failed), "exhausted", ""}},
		{"processing", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
		{"broken", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
		{"lost", "", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
		{"accepted", "no_consent", [3]string{string(dispatch.Sent), "", "pm_7"}},
		{"missing", "no_consent", [3]string{string(dispatch.Skipped), "no_consent", ""}},
		{"missing", "invalid_contact", [3]string{string(dispatch.Skipped), "invalid_contact", ""}},
		{"processing", "no_consent", [3]string{string(dispatch.Failed), "outcome_unknown", ""}},
	} {
		s, reason, id := dispatch.Resolve(context.Background(), p, c.key, c.skip)
		if string(s) != c.want[0] || reason != c.want[1] || id != c.want[2] {
			t.Errorf("%s (skip %q): %s %s %s, want %v", c.key, c.skip, s, reason, id, c.want)
		}
	}
}

// D4, R6c, D24: a recipient who withdraws after an attempt that may have
// been accepted is not sent to again, but the message does not end as a skip
// on its own: it is settled by the provider's record of its key. Without an
// earlier ambiguous attempt it is a plain skip.
func TestPrepareSettlesAWithdrawalAfterAnAmbiguousAttempt(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
	var ambiguous, plain string
	if err := d.Admin.QueryRow(ctx, `SELECT (array_agg(id::text ORDER BY id))[1], (array_agg(id::text ORDER BY id))[2]
		FROM messages`).Scan(&ambiguous, &plain); err != nil {
		t.Fatal(err)
	}
	// The first had an attempt whose answer never came.
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'retry', attempts = 1, ambiguous = true,
		first_attempt_at = clock.app_now(), next_attempt_at = clock.app_now() WHERE id = $1`, ambiguous); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE users SET sms_consent = false
		WHERE id IN (SELECT user_id FROM messages WHERE id = ANY($1::uuid[]))`, []string{ambiguous, plain}); err != nil {
		t.Fatal(err)
	}
	batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ready, settle, _, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ready {
		if r.ID == ambiguous || r.ID == plain {
			t.Fatalf("%s is sent although its recipient withdrew", r.ID)
		}
	}
	if len(settle) != 1 || settle[0].ID != ambiguous || settle[0].Skip != "no_consent" {
		t.Fatalf("settle %+v, want the ambiguous message with skip no_consent", settle)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'in_flight' AND lease_token = $2::uuid`,
		ambiguous, tokenA); n != 1 {
		t.Fatal("the ambiguous message was ended without asking the provider")
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'skipped' AND reason = 'no_consent'`, plain); n != 1 {
		t.Fatal("the plain withdrawal is not skipped")
	}
}

// Y4: a text that does not fit even with the fallback value fails as
// render_limit and is never sent; the rest goes out within 160.
func TestPrepareFailsWhatCannotFit(t *testing.T) {
	d, id := smsCampaign(t)
	ctx := context.Background()
	rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
	// 150 code points before the name: a name longer than 10 does not fit,
	// nor does the fallback (18).
	if _, err := d.Admin.Exec(ctx, `UPDATE content_versions SET sms_text = repeat('ş', 150) || '{{first_name}}'
		WHERE id = (SELECT content_version_id FROM messages WHERE campaign_id = $1 LIMIT 1)`, id); err != nil {
		t.Fatal(err)
	}
	batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenA, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	ready, _, ended, err := dispatch.Prepare(ctx, d.App, tokenA, batch, rc)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range ready {
		var p struct{ Text string }
		if err := json.Unmarshal(r.Payload, &p); err != nil || utf8.RuneCountInString(p.Text) > 160 {
			t.Fatalf("%s: %d code points: %v", r.ID, utf8.RuneCountInString(p.Text), err)
		}
	}
	failed := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND status = 'failed'
		AND reason = 'render_limit' AND rendered IS NULL AND lease_token IS NULL AND attempts = 0`, id)
	if failed == 0 || len(ready) == 0 || len(ready)+failed != len(batch) {
		t.Fatalf("%d render_limit and %d ready of %d", failed, len(ready), len(batch))
	}
	if len(ended) != 1 || ended[[2]string{"failed", "render_limit"}] != failed {
		t.Fatalf("ended %v, %d failed", ended, failed)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND char_length(vars->>'first_name') > 10
		AND status <> 'failed'`, id); n != 0 {
		t.Fatalf("%d messages with a name longer than 10 were not failed", n)
	}
}

// D8, R34a, R34c: every write of a message follows the transition table. A
// result can only take a leased message to sent, retry, failed or skipped;
// a lease takes pending and retry messages and expired leases only; nothing
// moves a finished message.
func TestMessageWritesFollowTheTable(t *testing.T) {
	d, _ := smsCampaign(t)
	ctx := context.Background()
	batch, err := dispatch.Lease(ctx, d.App, "sms", 6, tokenA, 30*time.Second)
	if err != nil || len(batch) != 6 {
		t.Fatalf("lease: %d %v", len(batch), err)
	}
	for _, s := range []dispatch.Status{dispatch.Pending, dispatch.InFlight, "bogus"} {
		if ok, err := dispatch.Apply(ctx, d.App, dispatch.Finish{ID: batch[0].ID, Token: tokenA, Status: s, Reason: "rejected", Attempted: true}); ok || err == nil {
			t.Fatalf("a result wrote %s (%v, %v)", s, ok, err)
		}
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'in_flight' AND attempts = 0`, batch[0].ID); n != 1 {
		t.Fatal("a refused result changed the message")
	}
	results := []dispatch.Finish{
		{Status: dispatch.Sent, ProviderID: "pm_1", Attempted: true, Outcome: "accepted"},
		{Status: dispatch.Retry, Delay: time.Second, Attempted: true, Outcome: "retryable"},
		{Status: dispatch.Failed, Reason: "rejected", Attempted: true, Outcome: "rejected"},
		{Status: dispatch.Skipped, Reason: "no_consent"},
	}
	for i, f := range results {
		f.ID, f.Token = batch[i].ID, tokenA
		if ok, err := dispatch.Apply(ctx, d.App, f); !ok || err != nil {
			t.Fatalf("%s: %v %v", f.Status, ok, err)
		}
		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = $2 AND lease_token IS NULL`, f.ID, string(f.Status)); n != 1 {
			t.Fatalf("%s not written", f.Status)
		}
		if ok, _ := dispatch.Apply(ctx, d.App, f); ok {
			t.Fatalf("%s written twice", f.Status)
		}
	}
	if err := dispatch.Release(ctx, d.App, tokenA, []string{batch[0].ID, batch[1].ID, batch[2].ID, batch[3].ID, batch[4].ID}); err != nil {
		t.Fatal(err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = 'pending'`, batch[4].ID); n != 1 {
		t.Fatal("a clean release did not give the message back")
	}
	for i, want := range []string{"sent", "retry", "failed", "skipped"} {
		if n := count(t, d, `SELECT count(*) FROM messages WHERE id = $1 AND status = $2`, batch[i].ID, want); n != 1 {
			t.Fatalf("a release moved a %s message", want)
		}
	}
	// After the lease expired: the retry, the pending and the expired lease
	// are leased again; sent, failed and skipped never.
	d.Advance(t, 31*time.Second)
	again, err := dispatch.Lease(ctx, d.App, "sms", 1000, tokenB, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range again {
		got[m.ID] = true
	}
	for i, want := range []bool{false, true, false, false, true, true} {
		if got[batch[i].ID] != want {
			t.Fatalf("message %d leased again: %v, want %v", i, got[batch[i].ID], want)
		}
	}
}
