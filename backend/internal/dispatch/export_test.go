package dispatch

import (
	"context"
	"time"
)

// BatchFor exposes batchFor to the tests.
var BatchFor = batchFor

// Fits exposes fits to the tests.
var Fits = fits

// SetReserve replaces the slot reservation for a test (a reply that comes
// back late) and returns the function that puts it back. Set it before the
// workers start and put it back after they stop.
func SetReserve(f func(ctx context.Context, db DB, channel string, n int, interval time.Duration) (Slots, error)) func() {
	old := reserve
	reserve = f
	return func() { reserve = old }
}
