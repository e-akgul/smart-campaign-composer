package testkit

import (
	"cmp"
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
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
	// WorkerLog is the workers' logger (default: discard).
	WorkerLog *slog.Logger
	// ResultsConns is the size of each worker's result pool (default 8).
	ResultsConns int32
	// Proxied puts a cuttable TCP proxy in front of the api's database and
	// in front of each worker's database and provider connections, so tests
	// can simulate outages and kill -9 (D26).
	Proxied bool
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
	// APIDB is the proxy in front of the api's database (Proxied only).
	APIDB      *Proxy
	workers    *[]*Worker
	mu         *sync.Mutex
	stopWorker func()
	start      func(t testing.TB) *Worker
	restartAPI func(t testing.TB) string
}

// RestartAPI stops the api (open streams are cut) and starts a new one over
// the same database, the way `docker compose restart api` does; it returns
// the new base URL (S32).
func (s FullStack) RestartAPI(t testing.TB) string {
	t.Helper()
	return s.restartAPI(t)
}

// Worker is one worker of the stack.
type Worker struct {
	// DB and Provider are the proxies in front of the worker's database and
	// provider connections (Proxied only).
	DB, Provider *Proxy
	// Metrics serves the worker's /metrics.
	Metrics http.Handler
	cancel  context.CancelFunc
	done    chan struct{}
}

// Crash stops the worker the way kill -9 does: its proxies are cut first,
// so nothing it does afterwards reaches the database or the provider, and
// its leases are left to expire (S12–S14, R35b). Requires Proxied.
func (w *Worker) Crash() {
	if w.DB == nil {
		panic("testkit: Crash needs FullOptions.Proxied")
	}
	// Closed, not cut: the crashed worker's goroutines may keep trying until
	// their lease ends, and nothing they do may ever land (kill -9).
	w.DB.Close()
	w.Provider.Close()
	w.cancel()
	<-w.done
}

// Stop shuts the worker down the way SIGTERM does and waits for it.
func (w *Worker) Stop() {
	w.cancel()
	<-w.done
}

// Worker returns the i-th started worker.
func (s FullStack) Worker(i int) *Worker {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (*s.workers)[i]
}

// StopWorker shuts every worker down the way SIGTERM does and waits.
func (s FullStack) StopWorker() { s.stopWorker() }

// StartWorker starts one more worker, e.g. the replacement after a crash.
func (s FullStack) StartWorker(t testing.TB) *Worker {
	t.Helper()
	return s.start(t)
}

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
	apiDB := d.App
	var apiProxy *Proxy
	if o.Proxied {
		apiProxy = NewProxy(t, net.JoinHostPort(d.AppInfo.Host, strconv.Itoa(d.AppInfo.Port)))
		info := d.AppInfo
		info.Host, info.Port = apiProxy.Host(), apiProxy.Port()
		apiDB = d.Connect(t, info, 10)
	}
	alog := o.Log
	if alog == nil {
		alog = Discard()
	}
	newAPI := func() http.Handler {
		return api.NewHandler(api.Deps{
			Log: alog, DB: apiDB,
			LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
			Runner: NewRunner(llmURL, o.Options),
			Messages: campaign.MessageConfig{
				SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
			},
			LiveInterval: 20 * time.Millisecond,
			SendRate:     90,
		})
	}
	srv := httptest.NewServer(newAPI())
	t.Cleanup(srv.Close)
	s := FullStack{Stack: Stack{URL: srv.URL, MockLLMURL: llmURL, DB: d.App}, ProviderURL: mock.URL, APIDB: apiProxy, stopWorker: func() {}}
	s.restartAPI = func(t testing.TB) string {
		srv.CloseClientConnections()
		srv.Close()
		srv = httptest.NewServer(newAPI())
		t.Cleanup(srv.Close)
		return srv.URL
	}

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
	cfg := TestDispatch()
	if o.Dispatch != nil {
		o.Dispatch(&cfg)
	}
	wlog := o.WorkerLog
	if wlog == nil {
		wlog = Discard()
	}
	workers := []*Worker{}
	mu := &sync.Mutex{}
	s.workers, s.mu = &workers, mu
	s.start = func(t testing.TB) *Worker {
		info, purl := d.AppInfo, mock.URL
		w := &Worker{done: make(chan struct{})}
		if o.Proxied {
			w.DB = NewProxy(t, net.JoinHostPort(info.Host, strconv.Itoa(info.Port)))
			info.Host, info.Port = w.DB.Host(), w.DB.Port()
			u, _ := url.Parse(mock.URL)
			w.Provider = NewProxy(t, u.Host)
			purl = "http://" + w.Provider.Addr()
		}
		control := d.Connect(t, info, 2)
		results := d.Connect(t, info, cmp.Or(o.ResultsConns, 8))
		reg, send := worker.NewMetrics(results)
		deps := worker.Deps{
			Log: wlog, DB: control, Results: results,
			Provider: provider.New(purl, cfg.ProviderTimeout), Dispatch: cfg,
			FinalizeEvery: 20 * time.Millisecond, SweepEvery: time.Minute,
			Registry: reg, Send: send,
		}
		w.Metrics = worker.NewHandler(deps)
		wctx, stop := context.WithCancel(ctx)
		w.cancel = stop
		go func() {
			defer close(w.done)
			_ = worker.Run(wctx, deps)
		}()
		// Runs before the pools and proxies above are closed (LIFO).
		t.Cleanup(w.Stop)
		mu.Lock()
		workers = append(workers, w)
		mu.Unlock()
		return w
	}
	if !o.NoWorker {
		for i := 0; i < max(o.Workers, 1); i++ {
			s.start(t)
		}
	}
	var once sync.Once
	s.stopWorker = func() {
		once.Do(func() {
			mu.Lock()
			ws := append([]*Worker(nil), workers...)
			mu.Unlock()
			for _, w := range ws {
				w.Stop()
			}
		})
	}
	t.Cleanup(s.stopWorker)
	t.Cleanup(func() { cancel(); wg.Wait() })
	return s
}
