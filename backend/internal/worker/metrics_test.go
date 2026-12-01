package worker_test

import (
	"context"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

type group struct {
	labels []string
	n      int
}

// groups runs a GROUP BY query whose last column is the count.
func groups(t *testing.T, d *testdb.DB, sql string, args ...any) []group {
	t.Helper()
	rows, err := d.Admin.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []group
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			t.Fatal(err)
		}
		g := group{n: int(vals[len(vals)-1].(int64))}
		for _, v := range vals[:len(vals)-1] {
			g.labels = append(g.labels, v.(string))
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// R22c, Y20, D25: after a campaign sent under the default fault injection,
// the worker's counters equal what the database recorded: attempts by
// outcome and provider status, retries, final statuses with their reasons,
// and the queue gauges.
func TestWorkerMetricsMatchTheDatabase(t *testing.T) {
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: testkit.DefaultFaults(), Dispatch: fast, FastForward: true})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
	waitDone(t, d, id, 60*time.Second)
	// A counter moves right after its write commits; the campaign can
	// complete in between, so wait for the last one.
	messages := count(t, d, `SELECT count(*) FROM messages`)
	var m testkit.Metrics
	waitFor(t, "every final status counted", 2*time.Second, func() bool {
		m = testkit.Scrape(t, s.Worker(0).Metrics)
		return int(m.Sum("scc_messages_finished_total")) == messages
	})

	total := 0
	for _, g := range groups(t, d, `SELECT channel, outcome, count(*) FROM send_attempts GROUP BY 1, 2`) {
		total += g.n
		if got := m.Sum("scc_send_attempts_total", "channel", g.labels[0], "outcome", g.labels[1]); int(got) != g.n {
			t.Errorf("attempts %v: metric %v, database %d", g.labels, got, g.n)
		}
	}
	if total == 0 || int(m.Sum("scc_send_attempts_total")) != total {
		t.Errorf("attempts: metric %v, database %d", m.Sum("scc_send_attempts_total"), total)
	}
	for _, g := range groups(t, d, `SELECT channel, coalesce(http_status::text, 'none'), count(*) FROM send_attempts GROUP BY 1, 2`) {
		if got := m.Sum("scc_provider_responses_total", "channel", g.labels[0], "code", g.labels[1]); int(got) != g.n {
			t.Errorf("provider responses %v: metric %v, database %d", g.labels, got, g.n)
		}
	}
	if int(m.Sum("scc_provider_responses_total")) != total {
		t.Errorf("provider responses: metric %v, attempts %d", m.Sum("scc_provider_responses_total"), total)
	}
	if int(m.Sum("scc_send_attempt_duration_seconds")) != total {
		t.Errorf("duration observations %v, attempts %d", m.Sum("scc_send_attempt_duration_seconds"), total)
	}
	for _, g := range groups(t, d, `SELECT channel, status, coalesce(reason, ''), count(*) FROM messages GROUP BY 1, 2, 3`) {
		if got := m.Sum("scc_messages_finished_total", "channel", g.labels[0], "status", g.labels[1], "reason", g.labels[2]); int(got) != g.n {
			t.Errorf("finished %v: metric %v, database %d", g.labels, got, g.n)
		}
	}
	for _, g := range groups(t, d, `SELECT channel, status, count(*) FROM messages GROUP BY 1, 2`) {
		if got := m.Sum("scc_messages", "channel", g.labels[0], "status", g.labels[1]); int(got) != g.n {
			t.Errorf("gauge %v: %v, database %d", g.labels, got, g.n)
		}
	}
	if int(m.Sum("scc_messages")) != messages {
		t.Errorf("gauge total %v, messages %d", m.Sum("scc_messages"), messages)
	}
	// Every attempt but the one that ended a message scheduled a retry.
	for _, g := range groups(t, d, `SELECT channel, sum(attempts - 1)::bigint FROM messages WHERE attempts > 0 GROUP BY 1`) {
		if got := m.Sum("scc_send_retries_total", "channel", g.labels[0]); int(got) != g.n {
			t.Errorf("retries %s: metric %v, database %d", g.labels[0], got, g.n)
		}
	}
	if q := m.Sum("scc_queue_depth"); q != 0 {
		t.Errorf("queue depth %v after completion", q)
	}
	if m.Sum("scc_queue_scrape_ok") != 1 {
		t.Error("queue gauges could not be read")
	}
}

// D2, D25: a send that wakes too late for its slot takes a new one, and the
// worker counts it once the new slot is taken.
func TestSlotMissesAreCounted(t *testing.T) {
	d := testdb.Seeded(t)
	late := func(c *dispatch.Config) { fast(c); c.LateTolerance = -time.Hour }
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: late})
	testkit.SendingCampaign(t, s.Stack, []string{"sms"}, smallRule)
	waitFor(t, "a counted slot miss", 5*time.Second, func() bool {
		return testkit.Scrape(t, s.Worker(0).Metrics).Sum("scc_send_slot_misses_total", "channel", "sms") > 0
	})
}

// R15a, D24 (phase 5 decision): an attempt's start is the moment its request
// left, also when the result then waits for a database connection: it
// matches the provider's arrival within a few milliseconds. The old stamp
// (the write's start minus a duration measured before that wait) drifted by
// the wait and made busy seconds look busier than they were.
func TestAttemptStartIsTheMomentTheRequestLeft(t *testing.T) {
	t.Parallel()
	d := testdb.Seeded(t)
	s := testkit.StartFullStack(t, d, testkit.FullOptions{Provider: scripted(nil), Dispatch: fast, ResultsConns: 1})
	id := testkit.SendingCampaign(t, s.Stack, []string{"sms", "email"}, testkit.SampleRule)
	if st := waitDone(t, d, id, 60*time.Second); st != "completed" {
		t.Fatalf("status %s", st)
	}
	var n, off int
	var worst float64
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*),
			count(*) FILTER (WHERE abs(extract(epoch FROM a.started_at - r.received_at)) > 0.05),
			coalesce(max(abs(extract(epoch FROM a.started_at - r.received_at))), 0)
		FROM send_attempts a JOIN mock_provider.request_log r ON r.key = a.message_id::text AND r.attempt = a.attempt
		WHERE a.campaign_id = $1`, id).Scan(&n, &off, &worst); err != nil {
		t.Fatal(err)
	}
	if n == 0 || off != 0 {
		t.Fatalf("%d of %d attempt starts are more than 50 ms off the provider's arrival (worst %.3f s)", off, n, worst)
	}
}
