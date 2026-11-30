package dispatch_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"scc/internal/dispatch"
	"scc/internal/provider"
)

// R34a, R34c, D8: every (status, action) pair of the message state machine;
// finished messages have no way out.
func TestMessageTransitionTable(t *testing.T) {
	all := []dispatch.Status{dispatch.Pending, dispatch.InFlight, dispatch.Retry, dispatch.Sent, dispatch.Failed, dispatch.Skipped}
	want := map[dispatch.Action]struct {
		from []dispatch.Status
		to   dispatch.Status
	}{
		dispatch.ActLease:        {[]dispatch.Status{dispatch.Pending, dispatch.Retry}, dispatch.InFlight},
		dispatch.ActRelet:        {[]dispatch.Status{dispatch.InFlight}, dispatch.InFlight},
		dispatch.ActReleaseNew:   {[]dispatch.Status{dispatch.InFlight}, dispatch.Pending},
		dispatch.ActReleaseRetry: {[]dispatch.Status{dispatch.InFlight}, dispatch.Retry},
		dispatch.ActSkip:         {[]dispatch.Status{dispatch.InFlight}, dispatch.Skipped},
		dispatch.ActFail:         {[]dispatch.Status{dispatch.InFlight}, dispatch.Failed},
		dispatch.ActReschedule:   {[]dispatch.Status{dispatch.InFlight}, dispatch.Retry},
		dispatch.ActDeliver:      {[]dispatch.Status{dispatch.InFlight}, dispatch.Sent},
	}
	for a, w := range want {
		if got := dispatch.Target(a); got != w.to {
			t.Errorf("%s leads to %s, want %s", a, got, w.to)
		}
		for _, s := range all {
			allowed := false
			for _, f := range w.from {
				allowed = allowed || f == s
			}
			if got := dispatch.Allowed(s, a); got != allowed {
				t.Errorf("Allowed(%s, %s) = %v, want %v", s, a, got, allowed)
			}
		}
	}
}

// D4: each provider result has one class.
func TestClassifyFollowsD4(t *testing.T) {
	for _, c := range []struct {
		name string
		r    provider.Result
		want dispatch.Class
	}{
		{"accepted", provider.Result{Status: 200, Written: true, ID: "pm_1"}, dispatch.ClassSent},
		{"replayed", provider.Result{Status: 200, Written: true, ID: "pm_1", Replayed: true}, dispatch.ClassSent},
		{"2xx without an id", provider.Result{Status: 200, Written: true}, dispatch.ClassRetryAmbiguous},
		{"refused dial, never written", provider.Result{Err: errors.New("connection refused")}, dispatch.ClassRetry},
		{"timeout after the write", provider.Result{Err: context.DeadlineExceeded, Written: true}, dispatch.ClassRetryAmbiguous},
		{"503", provider.Result{Status: 503, Written: true}, dispatch.ClassRetry},
		{"500", provider.Result{Status: 500, Written: true}, dispatch.ClassRetry},
		{"429", provider.Result{Status: 429, Written: true, RetryAfter: 2 * time.Second}, dispatch.ClassRetry},
		{"408 request timeout", provider.Result{Status: 408, Written: true}, dispatch.ClassRetry},
		{"409 in progress", provider.Result{Status: 409, Written: true, Code: "in_progress"}, dispatch.ClassRetryAmbiguous},
		{"400", provider.Result{Status: 400, Written: true, Code: "bad_request"}, dispatch.ClassRejected},
		{"422 recipient", provider.Result{Status: 422, Written: true, Code: "invalid_recipient"}, dispatch.ClassRejected},
		{"422 payload mismatch", provider.Result{Status: 422, Written: true, Code: "payload_mismatch"}, dispatch.ClassPayloadMismatch},
	} {
		if got := dispatch.Classify(c.r); got.Class != c.want {
			t.Errorf("%s: class %d, want %d", c.name, got.Class, c.want)
		}
	}
	if o := dispatch.Classify(provider.Result{Status: 429, Written: true, RetryAfter: 2 * time.Second}); o.RetryAfter != 2*time.Second {
		t.Errorf("429 keeps Retry-After: %v", o.RetryAfter)
	}
}

// R17a, D4: 2, 4, 8, 16, 32 s, then the 60 s cap, each ±20 %; the jitter
// depends only on the message and the attempt.
func TestBackoffIsDeterministicAndBounded(t *testing.T) {
	base, cap := 2*time.Second, 60*time.Second
	want := []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 16 * time.Second, 32 * time.Second, 60 * time.Second}
	jittered := false
	for _, id := range []string{"a", "b", "c", "d"} {
		var total time.Duration
		for n, w := range want {
			got := dispatch.Backoff(id, n+1, base, cap)
			if got < w*8/10 || got > w*12/10 {
				t.Fatalf("Backoff(%s, %d) = %v, want %v ±20%%", id, n+1, got, w)
			}
			if got != dispatch.Backoff(id, n+1, base, cap) {
				t.Fatal("not deterministic")
			}
			jittered = jittered || got != w
			if n < 5 {
				total += got
			}
		}
		// From the first failure to the sixth attempt (R17a: ≈ 50–75 s).
		if total < 49*time.Second || total > 75*time.Second {
			t.Errorf("%s: horizon %v", id, total)
		}
	}
	if !jittered {
		t.Error("no jitter at all")
	}
}

// D4, K1, S28: give up at the sixth attempt or when the next wait would pass
// five minutes since the first attempt; an ambiguous message asks the
// provider instead.
func TestDecideGivesUp(t *testing.T) {
	cfg := dispatch.DefaultConfig()
	retry := dispatch.Outcome{Class: dispatch.ClassRetry}
	for _, c := range []struct {
		name string
		st   dispatch.State
		o    dispatch.Outcome
		want dispatch.StepKind
	}{
		{"sent", dispatch.State{ID: "m", Attempts: 1}, dispatch.Outcome{Class: dispatch.ClassSent}, dispatch.StepDone},
		{"rejected", dispatch.State{ID: "m", Attempts: 1}, dispatch.Outcome{Class: dispatch.ClassRejected}, dispatch.StepDone},
		{"first failure", dispatch.State{ID: "m", Attempts: 1}, retry, dispatch.StepRetry},
		{"sixth failure", dispatch.State{ID: "m", Attempts: 6}, retry, dispatch.StepGiveUp},
		{"sixth failure, ambiguous before", dispatch.State{ID: "m", Attempts: 6, Ambiguous: true}, retry, dispatch.StepResolve},
		{"sixth failure, ambiguous now", dispatch.State{ID: "m", Attempts: 6}, dispatch.Outcome{Class: dispatch.ClassRetryAmbiguous}, dispatch.StepResolve},
		{"sixth failure after a crash", dispatch.State{ID: "m", Attempts: 6, CrashCount: 1}, retry, dispatch.StepResolve},
		{"five minutes would pass", dispatch.State{ID: "m", Attempts: 2, SinceFirst: 4*time.Minute + 50*time.Second},
			dispatch.Outcome{Class: dispatch.ClassRetry, RetryAfter: 30 * time.Second}, dispatch.StepGiveUp},
	} {
		if got := dispatch.Decide(c.st, c.o, cfg); got.Kind != c.want {
			t.Errorf("%s: step %d, want %d", c.name, got.Kind, c.want)
		}
	}
	// The wait is the larger of the backoff and Retry-After (R17b, Y11).
	st := dispatch.State{ID: "m", Attempts: 1}
	if got := dispatch.Decide(st, dispatch.Outcome{Class: dispatch.ClassRetry, RetryAfter: 10 * time.Second}, cfg); got.Delay != 10*time.Second {
		t.Errorf("Retry-After 10 s gives %v", got.Delay)
	}
	if got := dispatch.Decide(st, retry, cfg); got.Delay != dispatch.Backoff("m", 1, cfg.BackoffBase, cfg.BackoffCap) {
		t.Errorf("no Retry-After gives %v", got.Delay)
	}
}

// D2: the slot interval is rounded up, so the rate never exceeds the limit.
func TestIntervalRoundsUp(t *testing.T) {
	if got := dispatch.Interval(90); got != 11112*time.Microsecond {
		t.Errorf("Interval(90) = %v", got)
	}
	if got := dispatch.Interval(100); got != 10*time.Millisecond {
		t.Errorf("Interval(100) = %v", got)
	}
	s := dispatch.Slots{First: 30 * time.Millisecond, ExecDelay: 5 * time.Millisecond, Interval: 10 * time.Millisecond, N: 3}
	if s.Offset(0) != 25*time.Millisecond || s.Offset(2) != 45*time.Millisecond {
		t.Errorf("offsets %v %v", s.Offset(0), s.Offset(2))
	}
}

// D2, S37, R15d: a batch is never larger than the slots one lease can use:
// at a low rate a full batch would reserve slots it then gives back. Every
// slot leaves room for the request and, when it is the last ambiguous
// attempt, the status query after it (D4): two timeouts.
func TestBatchFitsTheLease(t *testing.T) {
	cfg := dispatch.DefaultConfig()
	for rate, want := range map[float64]int{100: 64, 90: 64, 3: 56, 2: 37, 1: 18} {
		cfg.Rate = rate
		if got := dispatch.BatchFor(cfg, dispatch.Interval(rate)); got != want {
			t.Errorf("rate %v: batch %d, want %d", rate, got, want)
		}
	}
	cfg.Rate, cfg.Lease = 1, 5*time.Second
	if got := dispatch.BatchFor(cfg, dispatch.Interval(1)); got != 1 {
		t.Errorf("a lease too short for one slot still leases one: %d", got)
	}
}

// S37, D4, closing review of phase 4: a slot fits only when the request and
// a status query after it (one timeout each) end inside the lease, with a
// second to write the result.
func TestASlotLeavesRoomForTheStatusQuery(t *testing.T) {
	now := time.Now()
	lease := now.Add(30 * time.Second)
	if !dispatch.Fits(now.Add(18*time.Second), 5*time.Second, lease) {
		t.Error("a slot 12 s before the lease end does not fit")
	}
	if dispatch.Fits(now.Add(22*time.Second), 5*time.Second, lease) {
		t.Error("a slot 8 s before the lease end fits: no room for the status query")
	}
}
