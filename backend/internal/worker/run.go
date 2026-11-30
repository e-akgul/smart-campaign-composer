package worker

import (
	"context"
	"sync"
	"time"

	"scc/internal/campaign"
	"scc/internal/dispatch"
	"scc/internal/idem"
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
	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		_ = disp.Run(ctx)
	}()
	go func() {
		defer wg.Done()
		every(ctx, expandEvery, func() {
			done, err := campaign.Expand(ctx, results)
			if err != nil && ctx.Err() == nil {
				d.Log.Error("expansion failed", "error", err.Error())
			}
			for _, id := range done {
				d.Log.Info("campaign expanded", "campaign_id", id)
			}
		})
	}()
	go func() {
		defer wg.Done()
		every(ctx, finalizeEvery, func() {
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
		every(ctx, sweepEvery, func() {
			if _, err := idem.Sweep(ctx, d.DB, 24*time.Hour); err != nil && ctx.Err() == nil {
				d.Log.Error("idempotency sweep failed", "error", err.Error())
			}
		})
	}()
	wg.Wait()
	return nil
}

func every(ctx context.Context, period time.Duration, f func()) {
	t := time.NewTicker(period)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			f()
		}
	}
}
