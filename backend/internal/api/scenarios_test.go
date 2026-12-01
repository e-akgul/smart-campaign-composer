package api_test

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/testdb"
	"scc/internal/testkit"
)

// S4, D8: the same campaign approved ten times at once (different keys):
// one approval, the others are refused; nothing is approved twice.
func TestConcurrentApprovalsApproveOnce(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	var (
		wg sync.WaitGroup
		mu sync.Mutex
		ok int
	)
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := s.approve(id, `"3"`, `{}`)
			if r.status == 200 {
				mu.Lock()
				ok++
				mu.Unlock()
			} else if r.status != 409 {
				t.Errorf("approve: %d %s", r.status, r.raw)
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("%d approvals succeeded, want 1", ok)
	}
	if n := scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status = 'approved' AND approved_at IS NOT NULL`, id); n != 1 {
		t.Fatal("the campaign is not approved once")
	}
}

// S5, D13: tab A approves; tab B edits and approves again; tab A sends from
// its old page: refused, nothing is sent from what A saw.
func TestSendFromAStaleTabIsRefused(t *testing.T) {
	d := testdb.Seeded(t)
	s := start(t, d)
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 { // tab A
		t.Fatalf("approve A: %d %s", r.status, r.raw)
	}
	if r := s.do("PATCH", "/api/campaigns/"+id, `{"cta_url":"https://shop.example.com/sepet"}`, map[string]string{"If-Match": `"3"`}); r.status != 200 {
		t.Fatalf("edit B: %d %s", r.status, r.raw)
	}
	if r := s.approve(id, `"4"`, `{}`); r.status != 200 { // tab B
		t.Fatalf("approve B: %d %s", r.status, r.raw)
	}
	expectCode(t, s.send(id, `"3"`), 409, "VERSION_CONFLICT")
	if n := scalar(t, d, `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id); n != 0 {
		t.Fatalf("%d audiences frozen by the stale send", n)
	}
	if r := s.send(id, `"4"`); r.status != 202 {
		t.Fatalf("send B: %d %s", r.status, r.raw)
	}
}

// firstEvent reads the first SSE event of url within a few seconds.
func firstEvent(t *testing.T, url string) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("events: %v", err)
	}
	defer func() { _ = res.Body.Close() }()
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), "data: "); ok {
			var m map[string]any
			if err := json.Unmarshal([]byte(data), &m); err != nil {
				t.Fatalf("event data: %v", err)
			}
			return m
		}
	}
	t.Fatalf("no event from %s: %v", url, sc.Err())
	return nil
}

// S10, S32, S35, R14c, R20d: the api restarts in the middle of a send; the
// send goes on (the worker does it), a reconnected live stream answers at
// once with the current numbers, and the finished campaign cannot be sent
// again.
func TestAPIRestartDuringASend(t *testing.T) {
	d := testdb.Seeded(t)
	fs := testkit.StartFullStack(t, d, testkit.FullOptions{Dispatch: func(c *dispatch.Config) { c.Rate = 60 }})
	s := server{t: t, base: fs.URL}
	id := s.ready(sampleBrief, readySMS)
	if r := s.approve(id, `"3"`, `{}`); r.status != 200 {
		t.Fatalf("approve: %d %s", r.status, r.raw)
	}
	if r := s.send(id, `"3"`); r.status != 202 {
		t.Fatalf("send: %d %s", r.status, r.raw)
	}
	before := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
	if before["status"] != "sending" {
		t.Fatalf("first snapshot: %v", before["status"])
	}
	s.base = fs.RestartAPI(t)
	after := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
	if after["status"] != "sending" && !strings.HasPrefix(after["status"].(string), "completed") {
		t.Fatalf("after the restart: %v", after["status"])
	}
	deadline := time.Now().Add(60 * time.Second)
	for scalar(t, d, `SELECT count(*) FROM campaigns WHERE id = $1 AND status LIKE 'completed%'`, id) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the send did not finish after the api restart")
		}
		time.Sleep(50 * time.Millisecond) //nolint:forbidigo // poll interval of a condition wait with a deadline
	}
	done := firstEvent(t, s.base+"/api/campaigns/"+id+"/events")
	if !strings.HasPrefix(done["status"].(string), "completed") {
		t.Fatalf("final snapshot: %v", done["status"])
	}
	r := s.send(id, `"3"`)
	if r.status != 409 {
		t.Fatalf("resend of a finished campaign: %d %s", r.status, r.raw)
	}
	if n := scalar(t, d, `SELECT count(*) FROM send_audiences WHERE campaign_id = $1`, id); n != 2 {
		t.Fatalf("%d frozen audiences after the resend, want the 2 of the first send", n)
	}
}
