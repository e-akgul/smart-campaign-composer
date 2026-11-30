package testkit

import (
	"context"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"scc/internal/api"
	"scc/internal/campaign"
	"scc/internal/dispatch"
	"scc/internal/llmprovider"
	"scc/internal/mockprovider"
	"scc/internal/provider"
	"scc/internal/testdb"
	"scc/internal/worker"
)

// FullOptions configure the sending side of StartFullStack.
type FullOptions struct {
	Options
	// Provider is the mock provider's behavior; the zero value injects no
	// faults, answers in 1–5 ms and keeps its own limit of 100/s.
	Provider mockprovider.Config
	// Dispatch adjusts the worker's configuration (rate, timeouts …).
	Dispatch func(*dispatch.Config)
	// FastForward moves the SQL clock to the next retry while nothing is in
	// flight, so backoffs and Retry-After pass without waiting (D9).
	FastForward bool
	// NoWorker starts everything but the worker; Workers starts more than one.
	NoWorker bool
	Workers  int
}

// DefaultFaults is the mock provider's compose behavior (R18f: 5 % 5xx, 3 %
// 429, 1 % timeout after acceptance) with test-sized latency.
func DefaultFaults() mockprovider.Config {
	return mockprovider.Config{Percent5xx: 5, Percent429: 3, PercentTimeout: 1, Seed: 20261128, RateLimit: 100}
}

// FullStack is the api, mock-llm, mock-provider and worker in process (R44).
type FullStack struct {
	Stack
	ProviderURL string
	stopWorker  func()
}

// StopWorker shuts the worker down the way SIGTERM does and waits for it.
func (s FullStack) StopWorker() { s.stopWorker() }

// TestDispatch is the dispatcher configuration of the tests: compose's
// numbers with short Go-side waits.
func TestDispatch() dispatch.Config {
	c := dispatch.DefaultConfig()
	c.Poll = 10 * time.Millisecond
	c.ProviderTimeout = time.Second
	c.Drain = 3 * time.Second
	c.Render = dispatch.RenderConfig{PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey}
	return c
}

// StartFullStack starts the whole sending path over the test database.
func StartFullStack(t testing.TB, d *testdb.DB, o FullOptions) FullStack {
	t.Helper()
	pc := o.Provider
	if pc.LatencyMax == 0 {
		pc.LatencyMin, pc.LatencyMax = time.Millisecond, 5*time.Millisecond
	}
	if pc.RateLimit == 0 {
		pc.RateLimit = 100
	}
	if pc.StaleAfter == 0 {
		pc.StaleAfter = 30 * time.Second
	}
	if pc.HoldMax == 0 {
		pc.HoldMax = 5 * time.Second
	}
	mock := httptest.NewServer(mockprovider.NewHandler(mockprovider.Deps{Log: Discard(), DB: d.Connect(t, d.MockInfo, 16), Config: pc}))
	t.Cleanup(mock.Close)

	llmURL := StartMockLLM(t, o.Options)
	h := api.NewHandler(api.Deps{
		Log: Discard(), DB: d.App,
		LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
		Runner: NewRunner(llmURL, o.Options),
		Messages: campaign.MessageConfig{
			SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
		},
		LiveInterval: 20 * time.Millisecond,
		SendRate:     90,
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	s := FullStack{Stack: Stack{URL: srv.URL, MockLLMURL: llmURL, DB: d.App}, ProviderURL: mock.URL, stopWorker: func() {}}

	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	if o.FastForward {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tick := time.NewTicker(20 * time.Millisecond)
			defer tick.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
					_, _ = d.FastForwardOnce(20 * time.Second)
				}
			}
		}()
	}
	if !o.NoWorker {
		cfg := TestDispatch()
		if o.Dispatch != nil {
			o.Dispatch(&cfg)
		}
		n := max(o.Workers, 1)
		wctx, stop := context.WithCancel(ctx)
		var running sync.WaitGroup
		for i := 0; i < n; i++ {
			deps := worker.Deps{
				Log: Discard(), DB: d.Connect(t, d.AppInfo, 2), Results: d.Connect(t, d.AppInfo, 8),
				Provider: provider.New(mock.URL, cfg.ProviderTimeout), Dispatch: cfg,
				FinalizeEvery: 20 * time.Millisecond, SweepEvery: time.Minute,
			}
			running.Add(1)
			go func() {
				defer running.Done()
				_ = worker.Run(wctx, deps)
			}()
		}
		var once sync.Once
		s.stopWorker = func() { once.Do(func() { stop(); running.Wait() }) }
		t.Cleanup(s.stopWorker)
	}
	t.Cleanup(func() { cancel(); wg.Wait() })
	return s
}
