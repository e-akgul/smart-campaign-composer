package campaign_test

import (
	"context"
	"sync"
	"testing"

	"scc/internal/campaign"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// D8, R20e: a sending campaign completes when no message is unfinished;
// completed_with_failures when a message failed; skipped messages do not
// count as failures; two finalizers make one transition.
func TestFinalizerCompletesOnce(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	ctx := context.Background()
	failing := testkit.SendingCampaign(t, s.URL, []string{"sms"}, testkit.SampleRule)
	clean := testkit.SendingCampaign(t, s.URL, []string{"email"}, testkit.SampleRule)
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'sent', sent_at = clock.app_now(), provider_message_id = 'pm'
		WHERE campaign_id = ANY($1::uuid[])`, []string{failing, clean}); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'pending', sent_at = NULL, provider_message_id = NULL
		WHERE id = (SELECT id FROM messages WHERE campaign_id = $1 LIMIT 1)`, failing); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'skipped', reason = 'no_consent', sent_at = NULL, provider_message_id = NULL
		WHERE id = (SELECT id FROM messages WHERE campaign_id = $1 LIMIT 1)`, clean); err != nil {
		t.Fatal(err)
	}
	done, err := campaign.Finalize(ctx, d.App)
	if err != nil || len(done) != 1 || done[0] != clean {
		t.Fatalf("first pass: %v %v", done, err)
	}
	if _, err := d.Admin.Exec(ctx, `UPDATE messages SET status = 'failed', reason = 'rejected' WHERE campaign_id = $1 AND status = 'pending'`, failing); err != nil {
		t.Fatal(err)
	}
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		total int
	)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, err := campaign.Finalize(ctx, d.App)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			total += len(got)
			mu.Unlock()
		}()
	}
	wg.Wait()
	if total != 1 {
		t.Fatalf("%d transitions", total)
	}
	var n int
	if err := d.Admin.QueryRow(ctx, `SELECT count(*) FROM campaigns WHERE completed_at IS NOT NULL AND
		((id = $1 AND status = 'completed_with_failures') OR (id = $2 AND status = 'completed'))`, failing, clean).Scan(&n); err != nil || n != 2 {
		t.Fatalf("statuses (%v)", err)
	}
}
