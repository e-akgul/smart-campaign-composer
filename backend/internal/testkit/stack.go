package testkit

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/api"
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
	// OnRequest sees every body that reaches mock-llm.
	OnRequest func(body []byte)
}

// Stack is the api and mock-llm, each on its own httptest server, wired the
// way compose wires them (R44). Later milestones add the worker and the
// mock provider.
type Stack struct {
	URL        string // api
	MockLLMURL string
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
	srv := httptest.NewServer(mockllm.NewHandler(mockllm.Deps{
		Log: Discard(), Scenario: scenario, SlowDelay: o.SlowDelay, OnRequest: o.OnRequest,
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
	return llm.NewRunner(llm.Config{
		Client:      llm.NewClient(llm.ClientConfig{BaseURL: baseURL, APIKey: key}),
		Provider:    string(llmprovider.Mock),
		Model:       "claude-opus-5-5",
		Effort:      "low",
		Fallback:    o.Fallback,
		CallTimeout: call,
		StepTimeout: step,
		Backoff:     func(int) time.Duration { return 10 * time.Millisecond },
	})
}

// StartStack starts mock-llm and the api over pool.
func StartStack(t testing.TB, pool *pgxpool.Pool, o Options) Stack {
	t.Helper()
	llmURL := StartMockLLM(t, o)
	h := api.NewHandler(api.Deps{
		Log:          Discard(),
		DB:           pool,
		LLM:          llmprovider.Resolution{Provider: llmprovider.Mock, Reason: llmprovider.ReasonNoAPIKey},
		Runner:       NewRunner(llmURL, o),
		LiveInterval: 20 * time.Millisecond,
	})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return Stack{URL: srv.URL, MockLLMURL: llmURL}
}
