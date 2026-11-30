package live_test

import (
	"context"
	"testing"

	"scc/internal/live"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// R20a, D24: the dashboard's two rates per channel. Requests per second
// count every provider request, retries included, over a 5 s window that
// ends 1 s ago (an attempt is recorded only once its answer is in); sent per
// second counts acceptances; the attempts and the 429s so far come along.
func TestSnapshotCountsAttempts(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartStack(t, d.App, testkit.Options{})
	id := testkit.SendingCampaign(t, s.URL, []string{"sms"}, testkit.SampleRule)
	ctx := context.Background()
	for _, sql := range []string{
		// 50 requests 3 s ago, 10 of them answered 429.
		`INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
		 SELECT id, 1, campaign_id, channel, clock.app_now() - interval '3 seconds', 100,
		        CASE WHEN rn <= 10 THEN 429 ELSE 200 END, CASE WHEN rn <= 10 THEN 'retryable' ELSE 'accepted' END
		 FROM (SELECT id, campaign_id, channel, row_number() OVER (ORDER BY id) AS rn FROM messages WHERE campaign_id = $1) m
		 WHERE rn <= 50`,
		// 7 requests half a second ago: not in the window yet.
		`INSERT INTO send_attempts (message_id, attempt, campaign_id, channel, started_at, latency_ms, http_status, outcome)
		 SELECT id, 1, campaign_id, channel, clock.app_now() - interval '500 milliseconds', 100, 200, 'accepted'
		 FROM (SELECT id, campaign_id, channel, row_number() OVER (ORDER BY id) AS rn FROM messages WHERE campaign_id = $1) m
		 WHERE rn BETWEEN 51 AND 57`,
		// 20 messages sent 2 s ago.
		`UPDATE messages SET status = 'sent', sent_at = clock.app_now() - interval '2 seconds', provider_message_id = 'pm'
		 WHERE id IN (SELECT id FROM messages WHERE campaign_id = $1 ORDER BY id LIMIT 20)`,
	} {
		if _, err := d.Admin.Exec(ctx, sql, id); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := live.Read(ctx, d.App, id)
	if err != nil {
		t.Fatal(err)
	}
	ch := snap.Channels["sms"]
	if ch.RequestsPerSecond != 10 || ch.SentPerSecond != 4 || ch.Attempts != 57 || ch.Throttled != 10 {
		t.Fatalf("sms: requests/s %v, sent/s %v, attempts %d, 429s %d", ch.RequestsPerSecond, ch.SentPerSecond, ch.Attempts, ch.Throttled)
	}
	if ch.Sent != 20 || snap.Totals.Total != ch.Total {
		t.Fatalf("counters %+v", ch.Counters)
	}
}
