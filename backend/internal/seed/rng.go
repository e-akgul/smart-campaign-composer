package seed

// rng is splitmix64. It is implemented here, instead of using math/rand, so the
// seed data cannot change when the standard library changes its algorithms.
//
// The generator uses integer arithmetic only. Floating point could round
// differently on arm64 and amd64 (the compiler may fuse a multiply and an add
// on one architecture and not on the other), and the dataset must be
// identical on both.
type rng struct{ state uint64 }

func newRNG(seed uint64) *rng { return &rng{state: seed} }

func (r *rng) next() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// intn returns a value in [0, n). The modulo bias is irrelevant for test data.
func (r *rng) intn(n int) int { return int(r.next() % uint64(n)) }

// percent returns a value in [0, 100).
func (r *rng) percent() int { return r.intn(100) }

// chance returns true with probability pct/100.
func (r *rng) chance(pct int) bool { return r.percent() < pct }

// userRNG derives an independent stream per user, so a user's data does not
// depend on how many users are generated.
func userRNG(seed uint64, userID int64) *rng {
	mix := newRNG(uint64(userID))
	return newRNG(seed ^ mix.next())
}
