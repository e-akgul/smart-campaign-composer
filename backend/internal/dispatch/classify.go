package dispatch

import (
	"hash/fnv"
	"strconv"
	"time"

	"scc/internal/provider"
	"scc/internal/textx"
)

// Class is the D4 class of a provider result.
type Class int

// Classes of D4.
const (
	ClassSent            Class = iota + 1 // 2xx with an id
	ClassRetry                            // transient, never reached the provider or a clear refusal (5xx, 429, refused dial)
	ClassRetryAmbiguous                   // transient and maybe accepted (timeout or reset after the request was written, 409)
	ClassRejected                         // 400, 422: permanent
	ClassPayloadMismatch                  // 422 payload_mismatch: our bug, never retried
)

// Outcome is a classified provider result.
type Outcome struct {
	Class      Class
	RetryAfter time.Duration
	ProviderID string
	Replayed   bool
	HTTPStatus int
	Code       string
	Detail     string // short error text for last_error
}

// Classify sorts a provider result into a D4 class. A refused dial never
// reached the provider; a failure after the request was written, a 2xx
// without an id and a 409 (the same key is being processed, K2) may have
// been accepted; 5xx and 429 are transient; 400 and 422 are permanent, and a
// payload mismatch is our own bug.
func Classify(r provider.Result) Outcome {
	o := Outcome{HTTPStatus: r.Status, Code: r.Code, RetryAfter: r.RetryAfter, ProviderID: r.ID, Replayed: r.Replayed}
	switch {
	case r.Status == 0:
		o.Class = ClassRetry
		if r.Written {
			o.Class = ClassRetryAmbiguous
		}
		if r.Err != nil {
			o.Detail = textx.Truncate(r.Err.Error(), 200)
		}
		return o
	case r.Status >= 200 && r.Status < 300:
		if r.ID != "" && r.Err == nil {
			o.Class = ClassSent
			return o
		}
		o.Class = ClassRetryAmbiguous
	case r.Status == 409:
		o.Class = ClassRetryAmbiguous
	case r.Status == 408 || r.Status == 429 || r.Status >= 500:
		o.Class = ClassRetry
	case r.Status == 422 && r.Code == "payload_mismatch":
		o.Class = ClassPayloadMismatch
	default:
		o.Class = ClassRejected
	}
	o.Detail = textx.Truncate("HTTP "+strconv.Itoa(r.Status)+" "+r.Code, 200)
	return o
}

// StepKind is what happens after an attempt.
type StepKind int

// Steps after an attempt.
const (
	StepDone    StepKind = iota + 1 // sent or failed for good
	StepRetry                       // try again after Delay
	StepGiveUp                      // attempts or time ran out: failed(exhausted)
	StepResolve                     // ran out with an ambiguous attempt: ask the provider (D4)
)

// Step is the decision after an attempt.
type Step struct {
	Kind  StepKind
	Delay time.Duration
}

// State is what a decision needs to know about the message after this
// attempt.
type State struct {
	ID         string
	Attempts   int           // including this attempt
	Ambiguous  bool          // any earlier attempt was ambiguous
	CrashCount int           // expired leases so far
	SinceFirst time.Duration // from the first attempt to now
}

// Backoff is the D4 delay before attempt n+1: base × 2^(n-1), capped, with a
// ±20 % jitter that depends only on the message and the attempt, so a
// repeated decision gives the same wait.
func Backoff(id string, attempt int, base, cap time.Duration) time.Duration {
	d := base
	for i := 1; i < attempt && d < cap; i++ {
		d *= 2
	}
	d = min(d, cap)
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	_, _ = h.Write([]byte{0, byte(attempt)})
	f := float64(mix(h.Sum64())%40001)/100000 - 0.2
	return time.Duration(float64(d) * (1 + f))
}

// mix is splitmix64's finalizer: it spreads FNV's low bits.
func mix(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// Decide applies D4 to an attempt's outcome. The wait before the next
// attempt is the larger of the backoff and Retry-After (R17b, Y11). At the
// last attempt, or when that wait would pass the time limit since the first
// attempt (K1), the message gives up; if any attempt may have been accepted
// or the message crashed before, the provider is asked instead.
func Decide(st State, o Outcome, cfg Config) Step {
	switch o.Class {
	case ClassSent, ClassRejected, ClassPayloadMismatch:
		return Step{Kind: StepDone}
	}
	delay := max(Backoff(st.ID, st.Attempts, cfg.BackoffBase, cfg.BackoffCap), o.RetryAfter)
	if st.Attempts >= cfg.MaxAttempts || st.SinceFirst+delay > cfg.MaxWait {
		if st.Ambiguous || o.Class == ClassRetryAmbiguous || st.CrashCount > 0 {
			return Step{Kind: StepResolve}
		}
		return Step{Kind: StepGiveUp}
	}
	return Step{Kind: StepRetry, Delay: delay}
}
