package campaign_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"scc/internal/campaign"
	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

func count(t *testing.T, d *testdb.DB, sql string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Admin.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func perChannel(t *testing.T, d *testdb.DB, id string) (sms, email int) {
	t.Helper()
	return count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms'`, id),
		count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'email'`, id)
}

// R14a, D24: an accepted send has no messages yet; the expansion creates
// them once, as many as the send counted, and a second pass finds nothing
// to do.
func TestExpandCreatesTheMessagesOnce(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	id := testkit.AcceptedSend(t, s, []string{"sms", "email"}, testkit.SampleRule)
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != 0 {
		t.Fatalf("%d messages before the expansion", n)
	}
	done, err := campaign.Expand(ctx, d.App)
	if err != nil || !slices.Equal(done, []string{id}) {
		t.Fatalf("expanded %v: %v", done, err)
	}
	wantSMS, wantEmail := testkit.SampleBriefReach(t, d.App)
	if sms, email := perChannel(t, d, id); sms != wantSMS || email != wantEmail {
		t.Fatalf("messages %d %d, want %d %d", sms, email, wantSMS, wantEmail)
	}
	if n := count(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status = 'sending'
		AND expanded_at IS NOT NULL AND updated_at = expanded_at`, id); n != 1 {
		t.Fatal("the campaign is not marked expanded")
	}
	again, err := campaign.Expand(ctx, d.App)
	if err != nil || len(again) != 0 {
		t.Fatalf("expanded again: %v %v", again, err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); n != wantSMS+wantEmail {
		t.Fatalf("%d messages after a second pass", n)
	}
}

// S3, D3: queuing the frozen audience twice (a repeated expansion) adds no
// row: the unique keys and ON CONFLICT DO NOTHING keep one message per
// recipient and channel.
func TestQueuingTwiceAddsNothing(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	id := testkit.AcceptedSend(t, s, []string{"sms", "email"}, testkit.SampleRule)
	if _, err := campaign.Expand(ctx, d.App); err != nil {
		t.Fatal(err)
	}
	before := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id)
	var contentID string
	if err := d.Admin.QueryRow(ctx, `SELECT approved_content_version_id::text FROM campaigns WHERE id = $1`, id).Scan(&contentID); err != nil {
		t.Fatal(err)
	}
	tx, err := d.App.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, ch := range []string{"sms", "email"} {
		if n, err := dispatch.Enqueue(ctx, tx, id, contentID, ch, time.Now()); err != nil || n != 0 {
			t.Fatalf("%s queued %d again: %v", ch, n, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if after := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, id); after != before {
		t.Fatalf("%d messages after queuing again, %d before", after, before)
	}
}

// Y5, R6c, D24: the audience is frozen when the send is accepted. A restart
// that shifts the seed's event times (seed.Shift) and a consent withdrawn
// before the expansion do not change who is queued; the withdrawn recipient
// is then skipped for lack of consent before anything is sent.
func TestFrozenAudienceIsWhatIsQueued(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	wantSMS, wantEmail := testkit.SampleBriefReach(t, d.App)
	id := testkit.AcceptedSend(t, s, []string{"sms", "email"}, testkit.SampleRule)
	// A restart ten days later: the events move with the clock.
	if _, err := d.Admin.Exec(ctx, `UPDATE user_events SET occurred_at = occurred_at + interval '10 days'`); err != nil {
		t.Fatal(err)
	}
	d.Advance(t, 10*24*time.Hour)
	// Everyone in Istanbul withdraws SMS consent before the expansion.
	if _, err := d.Admin.Exec(ctx, `UPDATE users SET sms_consent = false WHERE city_code = 'istanbul'`); err != nil {
		t.Fatal(err)
	}
	if _, err := campaign.Expand(ctx, d.App); err != nil {
		t.Fatal(err)
	}
	if sms, email := perChannel(t, d, id); sms != wantSMS || email != wantEmail {
		t.Fatalf("messages %d %d, want the frozen audience %d %d", sms, email, wantSMS, wantEmail)
	}
	batch, err := dispatch.Lease(ctx, d.App, "sms", 1000, "00000000-0000-4000-8000-00000000000a", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	rc := dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: testkit.TestUnsubscribeKey}
	ready, _, _, err := dispatch.Prepare(ctx, d.App, "00000000-0000-4000-8000-00000000000a", batch, rc)
	if err != nil || len(ready) != 0 {
		t.Fatalf("%d SMS ready to go after the withdrawal: %v", len(ready), err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1 AND channel = 'sms'
		AND status = 'skipped' AND reason = 'no_consent'`, id); n != wantSMS {
		t.Fatalf("%d of %d withdrawn SMS skipped for no consent", n, wantSMS)
	}
}

// D1, D24: workers expanding at the same time share the work: every
// campaign is expanded by exactly one of them.
func TestExpansionIsShared(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	ids := []string{
		testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule),
		testkit.AcceptedSend(t, s, []string{"email"}, testkit.SampleRule),
		testkit.AcceptedSend(t, s, []string{"sms", "email"}, testkit.SampleRule),
	}
	var (
		wg  sync.WaitGroup
		mu  sync.Mutex
		all []string
	)
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			done, err := campaign.Expand(ctx, d.App)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			all = append(all, done...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	slices.Sort(all)
	want := slices.Clone(ids)
	slices.Sort(want)
	if !slices.Equal(all, want) {
		t.Fatalf("expanded %v, want each of %v once", all, want)
	}
	sms, email := testkit.SampleBriefReach(t, d.App)
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = ANY($1::uuid[])`, ids); n != 2*sms+2*email {
		t.Fatalf("%d messages, want %d", n, 2*sms+2*email)
	}
}

// D1: a campaign another worker is expanding is skipped, not waited for:
// the expansion goes on with the next one.
func TestExpansionSkipsAHeldCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	held := testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule)
	next := testkit.AcceptedSend(t, s, []string{"email"}, testkit.SampleRule)
	tx, err := d.Admin.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM campaigns WHERE id = $1 FOR UPDATE`, held); err != nil {
		t.Fatal(err)
	}
	short, cancel := context.WithTimeout(ctx, 3*time.Second)
	done, err := campaign.Expand(short, d.App)
	cancel()
	if err != nil || !slices.Equal(done, []string{next}) {
		t.Fatalf("with %s held: expanded %v: %v", held, done, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if done, err := campaign.Expand(ctx, d.App); err != nil || !slices.Equal(done, []string{held}) {
		t.Fatalf("after the release: expanded %v: %v", done, err)
	}
}

// S9, D1, D24: an expansion that fails halfway leaves no message behind and
// does not hold up the campaigns after it; once the cause is gone it
// completes.
func TestFailedExpansionIsRolledBackAndSkipped(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	broken := testkit.AcceptedSend(t, s, []string{"sms", "email"}, testkit.SampleRule)
	fine := testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule)
	// The e-mail list loses its addresses: its INSERT fails after the SMS one.
	if _, err := d.Admin.Exec(ctx, `CREATE TABLE kept AS SELECT * FROM send_audiences WHERE campaign_id = $1 AND channel = 'email'`, broken); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE send_audiences SET addresses = array_fill(NULL::text, ARRAY[cardinality(user_ids)])
		WHERE campaign_id = $1 AND channel = 'email'`, broken); err != nil {
		t.Fatal(err)
	}
	done, err := campaign.Expand(ctx, d.App)
	if err == nil || !strings.Contains(err.Error(), broken) || !slices.Equal(done, []string{fine}) {
		t.Fatalf("expanded %v: %v", done, err)
	}
	if n := count(t, d, `SELECT count(*) FROM messages WHERE campaign_id = $1`, broken); n != 0 {
		t.Fatalf("%d messages left by the failed expansion", n)
	}
	if n := count(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND expanded_at IS NULL`, broken); n != 1 {
		t.Fatal("the failed campaign is marked expanded")
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE send_audiences a SET addresses = k.addresses FROM kept k
		WHERE a.campaign_id = k.campaign_id AND a.channel = k.channel`); err != nil {
		t.Fatal(err)
	}
	if done, err := campaign.Expand(ctx, d.App); err != nil || !slices.Equal(done, []string{broken}) {
		t.Fatalf("after the repair: expanded %v: %v", done, err)
	}
	wantSMS, wantEmail := testkit.SampleBriefReach(t, d.App)
	if sms, email := perChannel(t, d, broken); sms != wantSMS || email != wantEmail {
		t.Fatalf("messages %d %d, want %d %d", sms, email, wantSMS, wantEmail)
	}
}

// D8, R20e: a campaign whose messages are not created yet is never
// completed: not by the finalizer, whose condition would otherwise hold for
// a campaign without messages, and not by any other write, which the
// database refuses.
func TestFinalizerWaitsForTheExpansion(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	id := testkit.AcceptedSend(t, s, []string{"sms"}, testkit.SampleRule)
	if done, err := campaign.Finalize(ctx, d.App); err != nil || len(done) != 0 {
		t.Fatalf("finalized before the expansion: %v %v", done, err)
	}
	_, err := d.Admin.Exec(ctx, `UPDATE campaigns SET status = 'completed', completed_at = clock.app_now() WHERE id = $1`, id)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("completing an unexpanded campaign: %v", err)
	}
	if _, err := campaign.Expand(ctx, d.App); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = clock.app_now(), provider_message_id = 'pm'
		WHERE campaign_id = $1`, id); err != nil {
		t.Fatal(err)
	}
	if done, err := campaign.Finalize(ctx, d.App); err != nil || !slices.Equal(done, []string{id}) {
		t.Fatalf("finalized %v: %v", done, err)
	}
}

// D5, D24: the count shown before the send and the audience the send
// freezes come from one condition: they agree for every kind of rule.
func TestFrozenAudienceMatchesTheCount(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	for _, rule := range []string{
		testkit.SampleRule,
		`{"conditions":[{"field":"language","op":"in","values":["tr"]},{"field":"purchase_count","op":"gte","value":1,"window_days":180}]}`,
		`{"conditions":[{"field":"language","op":"in","values":["tr","en"]}]}`,
		`{"conditions":[{"field":"city","op":"in","values":["ankara","izmir"]},{"field":"purchase_count","op":"eq","value":0,"window_days":90}]}`,
	} {
		id := testkit.AcceptedSend(t, s, []string{"sms", "email"}, rule)
		for _, ch := range []string{"sms", "email"} {
			counted := count(t, d, `SELECT (sv.counts -> $2 ->> 'reachable')::int FROM campaigns c
				JOIN segment_versions sv ON sv.id = c.approved_segment_version_id WHERE c.id = $1`, id, ch)
			frozen := count(t, d, `SELECT cardinality(user_ids) FROM send_audiences WHERE campaign_id = $1 AND channel = $2`, id, ch)
			if counted != frozen || counted == 0 {
				t.Errorf("%s %s: counted %d, frozen %d", rule, ch, counted, frozen)
			}
		}
	}
}
