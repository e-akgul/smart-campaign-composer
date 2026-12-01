package llm

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

// R26a with a fake clock: the first byte within 20 s; thinking may be silent
// before the first text; once text flows, any byte within 15 s; the total
// limit is the caller's deadline.
func TestWatchdogPhases(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		w := newWatchdog(20*time.Second, 15*time.Second, cancel)
		defer w.stop()
		time.Sleep(19 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
		w.byteSeen()                 // message_start after 19 s
		if got := w.firstByte(); got != 19*time.Second {
			t.Fatalf("first byte after %v", got)
		}
		time.Sleep(60 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time; silent thinking: no idle limit yet
		synctest.Wait()
		if ctx.Err() != nil {
			t.Fatalf("cut while thinking: %v", context.Cause(ctx))
		}
		w.textSeen()
		w.byteSeen()
		time.Sleep(14 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
		w.byteSeen()                 // a ping keeps it alive
		time.Sleep(14 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
		synctest.Wait()
		if ctx.Err() != nil {
			t.Fatalf("cut within the idle limit: %v", context.Cause(ctx))
		}
		time.Sleep(2 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time; 16 s of silence
		synctest.Wait()
		if !errors.Is(context.Cause(ctx), errIdle) {
			t.Fatalf("cause = %v, want idle", context.Cause(ctx))
		}
	})
}

func TestWatchdogFirstActivity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		w := newWatchdog(20*time.Second, 15*time.Second, cancel)
		defer w.stop()
		time.Sleep(21 * time.Second) //nolint:forbidigo // fake clock: the sleep is the simulated time
		synctest.Wait()
		if !errors.Is(context.Cause(ctx), errFirstActivity) {
			t.Fatalf("cause = %v, want first activity", context.Cause(ctx))
		}
	})
}

func TestWatchdogStopsCleanly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancelCause(context.Background())
		w := newWatchdog(time.Second, time.Second, cancel)
		w.byteSeen()
		w.textSeen()
		w.stop()
		time.Sleep(time.Minute) //nolint:forbidigo // fake clock: the sleep is the simulated time
		synctest.Wait()
		if ctx.Err() != nil {
			t.Fatalf("fired after stop: %v", context.Cause(ctx))
		}
	})
}
