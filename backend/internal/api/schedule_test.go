package api_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/campaign"
	"scc/internal/testdb"
)

// Scheduled send (D28): an approved campaign can be planned for a later
// moment instead of being sent at once, and cancelled until that moment.

func (s server) schedule(id, ifMatch string, at time.Time) response {
	s.t.Helper()
	return s.do("POST", "/api/campaigns/"+id+"/schedule", fmt.Sprintf(`{"send_at":%q}`, at.Format(time.RFC3339)), map[string]string{"If-Match": ifMatch})
}

// unschedule cancels the plan the person saw: its send_at goes along.
func (s server) unschedule(id, ifMatch string, seen time.Time) response {
	s.t.Helper()
	return s.do("DELETE", "/api/campaigns/"+id+"/schedule", fmt.Sprintf(`{"send_at":%q}`, seen.Format(time.RFC3339)), map[string]string{"If-Match": ifMatch})
}

// plannedAt is the send_at of the campaign's plan as the server keeps it.
func plannedAt(t *testing.T, d *testdb.DB, id string) time.Time {
	t.Helper()
	var at time.Time
	if err := d.Admin.QueryRow(context.Background(), `SELECT send_at FROM campaigns WHERE id = $1`, id).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}

// approved gives a new campaign the sample audience, a content and the
// approval: version 3, status approved.
func (s server) approved() string {
	s.t.Helper()
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		s.t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	return id
}

// dbNow is the database clock (clock.app_now), the clock the plan is on.
func dbNow(t *testing.T, d *testdb.DB) time.Time {
	t.Helper()
	var now time.Time
	if err := d.Admin.QueryRow(context.Background(), `SELECT clock.app_now()`).Scan(&now); err != nil {
		t.Fatal(err)
	}
	return now
}

func startDue(t *testing.T, d *testdb.DB) int {
	t.Helper()
	n, err := campaign.StartDue(context.Background(), d.App)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func statusOf(t *testing.T, d *testdb.DB, id string) string {
	t.Helper()
	var st string
	if err := d.Admin.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id = $1`, id).Scan(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

// audience is the frozen list of a channel: its people, or nil.
func audience(t *testing.T, d *testdb.DB, id, ch string) []int64 {
	t.Helper()
	var ids []int64
	err := d.Admin.QueryRow(context.Background(), `SELECT coalesce((SELECT user_ids FROM send_audiences WHERE campaign_id = $1 AND channel = $2), '{}')`, id, ch).Scan(&ids)
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// D28, R14a: planning keeps the approval, shows the estimated reach of now
// and the planned moment; the list shows it too.
func TestScheduleAnApprovedCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	at := dbNow(t, d).Add(time.Hour).Truncate(time.Second)
	r := s.schedule(id, `"3"`, at)
	if r.status != 200 || r.body["status"] != "scheduled" {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	sc, _ := r.body["schedule"].(map[string]any)
	if got, _ := time.Parse(time.RFC3339, fmt.Sprint(sc["send_at"])); !got.Equal(at) {
		t.Fatalf("send_at %v, want %v", sc["send_at"], at)
	}
	if est, _ := sc["estimate"].(map[string]any); est["sms"] != float64(192) || est["email"] != float64(215) {
		t.Fatalf("estimate %v, want sms 192, email 215", sc["estimate"])
	}
	if r.body["approval"] == nil {
		t.Fatal("planning dropped the approval")
	}
	l := s.do("GET", "/api/campaigns", "", nil)
	items, _ := l.body["items"].([]any)
	first, _ := items[0].(map[string]any)
	if first["status"] != "scheduled" || first["send_at"] == nil {
		t.Fatalf("list: %v", first)
	}
	if startDue(t, d) != 0 || statusOf(t, d, id) != "scheduled" {
		t.Fatal("started before its time")
	}
}

// D28: a moment in the past (or under a minute away) or more than 30 days
// ahead is refused; only an approved campaign can be planned.
func TestScheduleRefusesThePastAndTheFarFuture(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	now := dbNow(t, d)
	expectCode(t, s.schedule(id, `"3"`, now.Add(-time.Minute)), 422, "SEND_AT_IN_PAST")
	expectCode(t, s.schedule(id, `"3"`, now.Add(30*time.Second)), 422, "SEND_AT_IN_PAST")
	expectCode(t, s.schedule(id, `"3"`, now.Add(31*24*time.Hour)), 422, "SEND_AT_TOO_FAR")
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"yarın"}`, map[string]string{"If-Match": `"3"`}), 422, "VALIDATION_FAILED")
	draft := s.ready(sampleBrief, readySMS)
	expectCode(t, s.schedule(draft, `"3"`, now.Add(time.Hour)), 409, "INVALID_TRANSITION")
	expectCode(t, s.schedule(id, `"2"`, now.Add(time.Hour)), 409, "VERSION_CONFLICT")
}

// D28, D13: a planned campaign is not edited or sent at once; the plan is
// cancelled first. Cancelling returns it to approved, and then an edit drops
// the approval as before.
func TestAScheduledCampaignCannotBeEdited(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	expectCode(t, s.do("PATCH", "/api/campaigns/"+id, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.do("PUT", "/api/campaigns/"+id+"/content", `{"sms_text":"x {{first_name}}","email_subject":"a","email_body":"b"}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.send(id, `"3"`), 409, "CAMPAIGN_SCHEDULED")
	// Every other change too (review #7): the audience, its generation,
	// the content generation and the approval.
	expectCode(t, s.do("PUT", "/api/campaigns/"+id+"/segment", `{"conditions":[{"field":"city","op":"in","values":["ankara"]}],"unmapped":[],"channel_hint":"none"}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/segment", `{}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/content", `{}`, map[string]string{"If-Match": `"3"`}), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.approve(id, `"3"`, `{}`), 409, "CAMPAIGN_SCHEDULED")
	// A new moment needs the plan cancelled first; the state wins over a
	// moment in the past (review #11).
	expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Hour)), 409, "CAMPAIGN_SCHEDULED")
	expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(-time.Hour)), 409, "CAMPAIGN_SCHEDULED")

	r := s.unschedule(id, `"3"`, plannedAt(t, d, id))
	if r.status != 200 || r.body["status"] != "approved" || r.body["schedule"] != nil {
		t.Fatalf("cancel: %d %s", r.status, r.raw)
	}
	expectCode(t, s.unschedule(id, `"3"`, time.Now()), 409, "INVALID_TRANSITION")
	if p := s.do("PATCH", "/api/campaigns/"+id, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}); p.status != 200 || p.body["status"] != "draft" {
		t.Fatalf("edit after cancel: %d %s", p.status, p.raw)
	}
}

// D28, Y5, R6c: the audience is decided when the send starts, not when it
// was planned: someone who bought in between ("son 30 günde satın alma
// yok") gets no reminder.
func TestTheAudienceIsDecidedWhenTheSendStarts(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	// Who the sample audience holds now: a campaign sent at once.
	now := s.approved()
	if r := s.send(now, `"3"`); r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	before := audience(t, d, now, "sms")
	buyer := before[0]

	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	if _, err := d.Admin.Exec(context.Background(),
		`INSERT INTO user_events (id, user_id, type, occurred_at) SELECT max(id) + 1, $1, 'purchase', clock.app_now() + interval '10 minutes' FROM user_events`, buyer); err != nil {
		t.Fatal(err)
	}
	d.Advance(t, time.Hour+time.Minute)
	if n := startDue(t, d); n != 1 {
		t.Fatalf("started %d, want 1", n)
	}
	after := audience(t, d, id, "sms")
	if len(after) != len(before)-1 {
		t.Fatalf("frozen SMS audience %d, want %d (one bought in between)", len(after), len(before)-1)
	}
	for _, u := range after {
		if u == buyer {
			t.Fatal("the buyer is in the audience")
		}
	}
}

// D28, D9: the plan is in the database. A moment that passed while nothing
// ran is started when the worker is back, and the delay is visible:
// send_started_at against send_at.
func TestAPlanThatPassedStartsLateAndSaysSo(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	at := dbNow(t, d).Add(2 * time.Minute)
	if r := s.schedule(id, `"3"`, at); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	d.Advance(t, 40*time.Minute) // nothing ran meanwhile
	if n := startDue(t, d); n != 1 {
		t.Fatalf("started %d, want 1", n)
	}
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	started, _ := time.Parse(time.RFC3339Nano, fmt.Sprint(g.body["send_started_at"]))
	sc, _ := g.body["schedule"].(map[string]any)
	planned, _ := time.Parse(time.RFC3339Nano, fmt.Sprint(sc["send_at"]))
	if g.body["status"] != "sending" || started.Sub(planned) < 35*time.Minute {
		t.Fatalf("status %v, planned %v, started %v", g.body["status"], planned, started)
	}
}

// D28, R15b, Y10: with several workers the plan starts once.
func TestAScheduledCampaignStartsOnce(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	d.Advance(t, 3*time.Minute)
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		started int
	)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := campaign.StartDue(context.Background(), d.App)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			started += n
			mu.Unlock()
		}()
	}
	wg.Wait()
	var lists int
	if err := d.Admin.QueryRow(context.Background(), `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id).Scan(&lists); err != nil {
		t.Fatal(err)
	}
	if started != 1 || lists != 2 || statusOf(t, d, id) != "sending" {
		t.Fatalf("started %d times, %d frozen lists, status %s", started, lists, statusOf(t, d, id))
	}
}

// D28, D8: a cancel and the start at the same moment: exactly one of them
// happens, never both, never neither.
func TestCancelAndStartAtTheSameMomentHaveOneWinner(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	for i := range 6 {
		id := s.approved()
		if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
			t.Fatalf("schedule: %d %s", r.status, r.raw)
		}
		d.Advance(t, 3*time.Minute)
		var (
			wg      sync.WaitGroup
			cancel  response
			started int
		)
		wg.Add(2)
		seen := plannedAt(t, d, id)
		go func() { defer wg.Done(); cancel = s.unschedule(id, `"3"`, seen) }()
		go func() {
			defer wg.Done()
			n, err := campaign.StartDue(context.Background(), d.App)
			if err != nil {
				t.Error(err)
			}
			started = n
		}()
		wg.Wait()
		st := statusOf(t, d, id)
		lists := len(audience(t, d, id, "sms")) > 0
		switch {
		case cancel.status == 200 && started == 0 && st == "approved" && !lists:
		case cancel.status == 409 && cancel.code() == "INVALID_TRANSITION" && started == 1 && st == "sending" && lists:
		default:
			t.Fatalf("round %d: cancel %d %s, started %d, status %s, frozen %v", i, cancel.status, cancel.code(), started, st, lists)
		}
	}
}

// D28, R4e: when nobody can be reached any more at the planned moment the
// send does not start; the campaign returns to approved and says why.
func TestAPlanWithNobodyLeftDoesNotStart(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	revokeAll(t, d)
	d.Advance(t, 3*time.Minute)
	if n := startDue(t, d); n != 0 {
		t.Fatalf("started %d, want 0", n)
	}
	g := s.do("GET", "/api/campaigns/"+id, "", nil)
	sc, _ := g.body["schedule"].(map[string]any)
	if g.body["status"] != "approved" || sc["failure"] != "audience_empty" {
		t.Fatalf("status %v, schedule %v", g.body["status"], sc)
	}
	if startDue(t, d) != 0 {
		t.Fatal("tried again")
	}
	// Nothing was frozen (review #13).
	if len(audience(t, d, id, "sms")) != 0 || len(audience(t, d, id, "email")) != 0 {
		t.Fatal("a plan that did not start left a frozen audience")
	}
}

// D28, review #1: a plan that did not start leaves no trace on a later send
// at once or an edit: no false delay on the dashboard, no old failure note.
func TestAFailedPlanDoesNotFollowTheCampaign(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	revokeAll(t, d)
	d.Advance(t, 3*time.Minute)
	startDue(t, d)
	if _, err := d.Admin.Exec(context.Background(), `UPDATE users SET sms_consent = true WHERE city_code = 'istanbul'`); err != nil {
		t.Fatal(err)
	}
	r := s.send(id, `"3"`)
	if r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	if g := s.do("GET", "/api/campaigns/"+id, "", nil); g.body["schedule"] != nil {
		t.Fatalf("a send at once still carries the old plan: %v", g.body["schedule"])
	}

	other := s.approved()
	if r := s.schedule(other, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	if r := s.unschedule(other, `"3"`, plannedAt(t, d, other)); r.status != 200 {
		t.Fatalf("cancel: %d %s", r.status, r.raw)
	}
	if p := s.do("PATCH", "/api/campaigns/"+other, `{"brief":"Başka bir brief yazıldı, yeterince uzun."}`, map[string]string{"If-Match": `"3"`}); p.status != 200 || p.body["schedule"] != nil {
		t.Fatalf("edit: %d %s", p.status, p.raw)
	}
}

// D28, D13, review #2: a cancel from a stale tab does not cancel a plan made
// since in another tab: the cancel names the plan it saw.
func TestAStaleCancelDoesNotCancelANewerPlan(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if r := s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	seenByA := plannedAt(t, d, id)
	// Tab B moves the plan to later.
	if r := s.unschedule(id, `"3"`, seenByA); r.status != 200 {
		t.Fatalf("cancel B: %d %s", r.status, r.raw)
	}
	later := dbNow(t, d).Add(5 * time.Hour).Truncate(time.Second)
	if r := s.schedule(id, `"3"`, later); r.status != 200 {
		t.Fatalf("schedule B: %d %s", r.status, r.raw)
	}
	// Tab A cancels the plan it saw.
	expectCode(t, s.unschedule(id, `"3"`, seenByA), 409, "VERSION_CONFLICT")
	if st := statusOf(t, d, id); st != "scheduled" || !plannedAt(t, d, id).Equal(later) {
		t.Fatalf("status %s, send_at %v; B's plan is gone", st, plannedAt(t, d, id))
	}
}

// D28, R33d, review #4: a plan is not made while a generation holds the
// campaign: its result would be refused afterwards.
func TestNoPlanWhileGenerating(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	if _, err := d.Admin.Exec(context.Background(),
		`UPDATE campaigns SET gen_lease_token = gen_random_uuid(), gen_lease_until = clock.app_now() + interval '1 minute' WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	expectCode(t, s.schedule(id, `"3"`, dbNow(t, d).Add(time.Hour)), 409, "GENERATION_IN_PROGRESS")
}

// D28, review #5: a plan that fails to start does not hold back the plans
// after it; its error names the campaign.
func TestABrokenPlanDoesNotStopTheOthers(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	broken, fine := s.approved(), s.approved()
	if r := s.schedule(broken, `"3"`, dbNow(t, d).Add(2*time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	if r := s.schedule(fine, `"3"`, dbNow(t, d).Add(3*time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	// The broken plan cannot freeze its audience: a frozen list is already
	// there (a state no path makes; it stands for any error of one plan).
	if _, err := d.Admin.Exec(context.Background(),
		`INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, broken); err != nil {
		t.Fatal(err)
	}
	d.Advance(t, 4*time.Minute)
	n, err := campaign.StartDue(context.Background(), d.App)
	if n != 1 || statusOf(t, d, fine) != "sending" {
		t.Fatalf("started %d, the fine plan is %s", n, statusOf(t, d, fine))
	}
	if err == nil || !strings.Contains(err.Error(), broken) {
		t.Fatalf("error %v does not name the broken campaign", err)
	}
}

// D13, R33a: planning is idempotent like approval: the same key and body
// get the same answer, the same key with another body is refused.
func TestScheduleReplaysTheSameRequest(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.approved()
	at := dbNow(t, d).Add(time.Hour).Format(time.RFC3339)
	h := map[string]string{"If-Match": `"3"`, "Idempotency-Key": newKey()}
	first := s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+at+`"}`, h)
	again := s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+at+`"}`, h)
	if first.status != 200 || again.status != 200 || first.raw != again.raw {
		t.Fatalf("first %d, again %d", first.status, again.status)
	}
	// Audit, group 3: the repeat says it is one, so a client that lost the
	// first answer reads the campaign as it is now instead of the stored
	// detail (the plan may have started or been cancelled since).
	if first.header.Get("Idempotent-Replayed") != "" || again.header.Get("Idempotent-Replayed") != "true" {
		t.Fatalf("replay header: first %q, again %q", first.header.Get("Idempotent-Replayed"), again.header.Get("Idempotent-Replayed"))
	}
	expectCode(t, s.do("POST", "/api/campaigns/"+id+"/schedule", `{"send_at":"`+dbNow(t, d).Add(2*time.Hour).Format(time.RFC3339)+`"}`, h), 422, "IDEMPOTENCY_KEY_REUSED")
}

// Audit, group 1: plans that keep failing do not hold back the ones behind
// them, even more than one batch of them: a failing plan waits before it
// is tried again (campaign.Backoff), and the others get their turn.
func TestFailingPlansDoNotStarveTheOthers(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	ctx := context.Background()
	at := dbNow(t, d).Add(2 * time.Minute)
	for range 21 {
		id := s.approved()
		if r := s.schedule(id, `"3"`, at); r.status != 200 {
			t.Fatalf("schedule: %d %s", r.status, r.raw)
		}
		if _, err := d.Admin.Exec(ctx, `INSERT INTO send_audiences (campaign_id, channel, user_ids, addresses) VALUES ($1, 'sms', '{}', '{}')`, id); err != nil {
			t.Fatal(err)
		}
	}
	fine := s.approved()
	if r := s.schedule(fine, `"3"`, at.Add(time.Minute)); r.status != 200 {
		t.Fatalf("schedule: %d %s", r.status, r.raw)
	}
	d.Advance(t, 5*time.Minute)
	b := campaign.NewBackoff()
	for range 3 {
		_, _ = campaign.StartDueWith(ctx, d.App, b)
	}
	if st := statusOf(t, d, fine); st != "sending" {
		t.Fatalf("the plan behind the failing ones is %s", st)
	}
}
