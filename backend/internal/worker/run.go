package worker

import (
	"context"
	"errors"
	"log/slog"
	"runtime/debug"
	"sync"
	"time"

	"scc/internal/campaign"
	"scc/internal/dispatch"
	"scc/internal/idem"
	"scc/internal/logx"
)

// Run expands, sends, finalizes and sweeps until ctx ends, then drains: the
// dispatcher gives back what waits for a slot and lets the requests in
// flight finish (R35a).
func Run(ctx context.Context, d Deps) error {
	results := d.Results
	if results == nil {
		results = d.DB
	}
	expandEvery, finalizeEvery, sweepEvery := d.ExpandEvery, d.FinalizeEvery, d.SweepEvery
	if expandEvery <= 0 {
		expandEvery = 200 * time.Millisecond
	}
	if finalizeEvery <= 0 {
		finalizeEvery = time.Second
	}
	if sweepEvery <= 0 {
		sweepEvery = time.Minute
	}
	disp := dispatch.New(dispatch.Deps{Log: d.Log, Control: d.DB, Results: results, Provider: d.Provider, Config: d.Dispatch, Metrics: d.Send})
	// A campaign whose expansion or planned start keeps failing waits
	// longer each time instead of being tried every tick (audit, group 1).
	expandBackoff, planBackoff := campaign.NewBackoff(), campaign.NewBackoff()
	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		_ = disp.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		every(ctx, d.Log, "expand", expandEvery, func() {
			done, err := campaign.ExpandWith(ctx, results, expandBackoff)
			if err != nil && ctx.Err() == nil {
				d.Log.Error("expansion failed", "error", err.Error())
				logPanics(d.Log, "expand", err)
			}
			for _, id := range done {
				d.Log.Info("campaign expanded", "campaign_id", id)
			}
		})
	}()
	go func() {
		defer wg.Done()
		every(ctx, d.Log, "finalize", finalizeEvery, func() {
			// D28: a scheduled campaign whose moment has come starts here,
			// also one whose moment passed while nothing ran.
			// One plan that fails does not hold back the others; the error
			// names each campaign that did not start.
			n, err := campaign.StartDueWith(ctx, d.DB, planBackoff)
			if err != nil && ctx.Err() == nil {
				d.Log.Error("starting scheduled campaigns failed", "error", err.Error())
				logPanics(d.Log, "start", err)
			}
			if n > 0 {
				d.Log.Info("scheduled campaigns started", "count", n)
			}
			done, err := campaign.Finalize(ctx, d.DB)
			if err != nil && ctx.Err() == nil {
				d.Log.Error("finalize failed", "error", err.Error())
			}
			for _, id := range done {
				d.Log.Info("campaign completed", "campaign_id", id)
			}
		})
	}()
	go func() {
		defer wg.Done()
		every(ctx, d.Log, "sweep", sweepEvery, func() {
			if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
				d.Log.Error("idempotency sweep failed", "error", err.Error())
			}
		})
	}()
	wg.Wait()
	return nil
}

// every runs f each period until ctx ends. A panic in f is logged and the
// loop goes on: one bad campaign does not take the worker down.
func every(ctx context.Context, log *slog.Logger, name string, period time.Duration, f func()) {
	t := time.NewTicker(period)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			guard(log, name, f)
		}
	}
}

func guard(log *slog.Logger, name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("worker loop panicked", "loop", name, "panic", logx.PanicValue(r), "stack", string(debug.Stack()))
		}
	}()
	f()
}

// logPanics logs the stack of each campaign's panic in err (the error line
// names the campaign; the stack says where).
func logPanics(log *slog.Logger, loop string, err error) {
	errs := []error{err}
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		errs = j.Unwrap()
	}
	for _, e := range errs {
		var p *campaign.PanicError
		if errors.As(e, &p) {
			log.Error("campaign work panicked", "loop", loop, "error", e.Error(), "stack", string(p.Stack))
		}
	}
}
