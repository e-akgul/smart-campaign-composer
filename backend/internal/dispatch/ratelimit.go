package dispatch

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// Slots are n consecutive sending slots of a channel (D2): slot k starts at
// Start + k·Interval on the database clock (clock.app_now). At is the
// database clock as the statement read it, Sent and Received the moments
// (on this process's clock) the request left and its reply arrived: the
// dispatcher maps the slots to its own clock with them (dbClock).
type Slots struct {
	Start    time.Time // slot 0, database clock
	At       time.Time // the database clock when the statement ran
	Sent     time.Time // the request left (local, monotonic)
	Received time.Time // its reply arrived (local, monotonic)
	Interval time.Duration
	N        int
}

// Interval is the slot spacing of a rate, rounded up to the microsecond so
// the rate never exceeds the limit (90/s: 11112 µs).
func Interval(rate float64) time.Duration {
	if rate <= 0 {
		return time.Second
	}
	return time.Duration(math.Ceil(1e6/rate)) * time.Microsecond
}

// Reserve takes n slots of a channel's GCRA row in one statement (D2): the
// theoretical arrival time moves on by n intervals from where it was, or
// from lead after now if that is later, so that the first slot of an idle
// channel is not already past when the reply arrives. All workers share the
// row, so the limit holds for every campaign and worker together (Y10).
func Reserve(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error) {
	var start, at time.Time
	sent := time.Now()
	err := db.QueryRow(ctx, `UPDATE rate_limits
		SET tat = greatest(tat, clock.app_now() + $4::bigint * interval '1 microsecond')
		          + ($2::bigint * $3::bigint) * interval '1 microsecond'
		WHERE channel = $1
		RETURNING tat - ($2::bigint * $3::bigint) * interval '1 microsecond',
		          clock.app_now() + (clock_timestamp() - now())`,
		channel, n, interval.Microseconds(), lead.Microseconds()).Scan(&start, &at)
	received := time.Now()
	if errors.Is(err, pgx.ErrNoRows) {
		return Slots{}, errors.New("dispatch: no rate limit row for channel " + channel)
	}
	if err != nil {
		return Slots{}, fmt.Errorf("reserve slots: %w", err)
	}
	return Slots{Start: start, At: at, Sent: sent, Received: received, Interval: interval, N: n}, nil
}

// ReserveFunc is the signature of Reserve; Config.Reserve can replace it in
// a test (a reply that comes back late).
type ReserveFunc func(ctx context.Context, db DB, channel string, n int, interval, lead time.Duration) (Slots, error)

// slotLead is how far ahead of now the first slot of an idle channel lies:
// longer than a usual reservation round trip.
const slotLead = 25 * time.Millisecond

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }
