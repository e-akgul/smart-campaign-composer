package dispatch

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
)

// Slots are n consecutive sending slots of a channel (D2): slot k starts
// First + k·Interval after the reservation statement started; ExecDelay is
// how long the statement itself took (a row lock wait included), so a stall
// in the database never shifts a batch late.
type Slots struct {
	Start     time.Time // slot 0 in database time (clock.app_now)
	First     time.Duration
	ExecDelay time.Duration
	Interval  time.Duration
	N         int
}

// Offset is when slot k starts, relative to the end of the reservation.
func (s Slots) Offset(k int) time.Duration {
	return s.First + time.Duration(k)*s.Interval - s.ExecDelay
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
// theoretical arrival time moves on by n intervals from now or from where it
// was, whichever is later. All workers share the row, so the limit holds for
// every campaign and worker together (Y10).
func Reserve(ctx context.Context, db DB, channel string, n int, interval time.Duration) (Slots, error) {
	var (
		start       time.Time
		first, exec float64
	)
	err := db.QueryRow(ctx, `UPDATE rate_limits
		SET tat = greatest(tat, clock.app_now()) + ($2::bigint * $3::bigint) * interval '1 microsecond'
		WHERE channel = $1
		RETURNING tat - ($2::bigint * $3::bigint) * interval '1 microsecond',
		          extract(epoch FROM tat - ($2::bigint * $3::bigint) * interval '1 microsecond' - clock.app_now()),
		          extract(epoch FROM clock_timestamp() - now())`,
		channel, n, interval.Microseconds()).Scan(&start, &first, &exec)
	if errors.Is(err, pgx.ErrNoRows) {
		return Slots{}, errors.New("dispatch: no rate limit row for channel " + channel)
	}
	if err != nil {
		return Slots{}, fmt.Errorf("reserve slots: %w", err)
	}
	return Slots{Start: start, First: seconds(first), ExecDelay: seconds(exec), Interval: interval, N: n}, nil
}

func seconds(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// reserve is Reserve; a test replaces it to slow a reply down
// (SetReserve, export_test.go).
var reserve = Reserve
