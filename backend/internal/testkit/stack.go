package testkit

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/api"
	"scc/internal/campaign"
	"scc/internal/httpx"
	"scc/internal/llm"
	"scc/internal/llmprovider"
	"scc/internal/mockllm"
)

// Options configure the in-process stack. Zero values mean: scenario "ok",
// fallback off, the mock key, test-sized timeouts and a 10 ms backoff.
type Options struct {
	Scenario    string
	Fallback    bool
	APIKey      string
	CallTimeout time.Duration
	StepTimeout time.Duration
	SlowDelay   time.Duration
	// ChunkDelay is mock-llm's pause between streamed chunks (default 2 ms).
	ChunkDelay time.Duration
	// Stream bounds streamed calls; zero values mean test-sized timers.
	Stream llm.StreamTimers
	// SMSFooter is the SMS footer of the stack (Y25).
	SMSFooter string
	// OnRequest sees every body that reaches mock-llm.
	OnRequest func(body []byte)
	// Log is the api's logger (default: discard).
	Log *slog.Logger
	// LLMRatePerMinute limits each client's LLM requests (R36g); 0: no limit.
	LLMRatePerMinute int
	// Shutdown, when set, serves the api the way cmd/scc does (httpx.Serve)
	// instead of httptest; cancelling it starts the graceful shutdown.
	Shutdown context.Context
}

// TestUnsubscribeKey is the unsubscribe key of the test stack.
const TestUnsubscribeKey = "test-only-unsubscribe-key"

// Stack is the api and mock-llm, each on its own httptest server, wired the
// way compose wires them (R44). Later milestones add the worker and the
// mock provider.
type Stack struct {
	URL        string // api
	MockLLMURL string
	DB         *pgxpool.Pool
}

// Discard is a logger that drops everything.
func Discard() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

// StartMockLLM starts mock-llm and returns its base URL.
func StartMockLLM(t testing.TB, o Options) string {
	t.Helper()
	scenario := o.Scenario
	if scenario == "" {
		scenario = "ok"
	}
	chunk := o.ChunkDelay
	if chunk == 0 {
		chunk = 2 * time.Millisecond
	}
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
		Log: Discard(), Scenario: scenario, SlowDelay: o.SlowDelay, ChunkDelay: chunk, OnRequest: o.OnRequest,
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// NewRunner returns a runner that talks to the mock at baseURL through the
// real SDK.
func NewRunner(baseURL string, o Options) *llm.Runner {
	key := o.APIKey
	if key == "" {
		key = llm.MockAPIKey
	}
	call, step := o.CallTimeout, o.StepTimeout
	if call == 0 {
		call = 5 * time.Second
	}
	if step == 0 {
		step = 20 * time.Second
	}
	timers := o.Stream
	if timers == (llm.StreamTimers{}) {
		timers = llm.StreamTimers{FirstActivity: 3 * time.Second, Idle: 3 * time.Second, Total: 15 * time.Second}
	}
	return llm.NewRunner(llm.Config{
		Client:      llm.NewClient(llm.ClientConfig{BaseURL: baseURL, APIKey: key}),
		Provider:    string(llmprovider.Mock),
		Model:       "claude-opus-5-5",
		Effort:      "low",
		Fallback:    o.Fallback,
		CallTimeout: call,
		StepTimeout: step,
		Stream:      timers,
		Backoff:     func(int) time.Duration { return 10 * time.Millisecond },
	})
}

// StartStack starts mock-llm and the api over pool.
func StartStack(t testing.TB, pool *pgxpool.Pool, o Options) Stack {
	t.Helper()
	llmURL := StartMockLLM(t, o)
	log := o.Log
	if log == nil {
		log = Discard()
	}
	h := api.NewHandler(api.Deps{
		Log:    log,
		DB:     pool,
		LLM:    llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
		Runner: NewRunner(llmURL, o),
		Messages: campaign.MessageConfig{
			SMSFooter: o.SMSFooter, PublicBaseURL: "http://127.0.0.1:8088", UnsubscribeKey: TestUnsubscribeKey,
		},
		LiveInterval:     20 * time.Millisecond,
		SendRate:         90,
		LLMRatePerMinute: o.LLMRatePerMinute,
		// The test client is the proxy here: its X-Real-IP names the client.
		TrustProxy: func(ip net.IP) bool { return ip.IsLoopback() },
	})
	if o.Shutdown != nil {
		return Stack{URL: serve(t, o.Shutdown, h), MockLLMURL: llmURL, DB: pool}
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return Stack{URL: srv.URL, MockLLMURL: llmURL, DB: pool}
}

// serve runs h under httpx.Serve until shutdown ends (or the test does) and
// returns its base URL.
func serve(t testing.TB, shutdown context.Context, h http.Handler) string {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(shutdown)
	done := make(chan error, 1)
	go func() { done <- httpx.Serve(ctx, httpx.NewServer(h), ln, Discard(), 5*time.Second) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("serve: %v", err)
		}
	})
	return "http://" + ln.Addr().String()
}
