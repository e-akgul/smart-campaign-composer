// Command mock-llm runs the Anthropic Messages API imitation.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"scc/internal/config"
	"scc/internal/httpx"
	"scc/internal/logx"
	"scc/internal/mockllm"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	env := config.For(config.MockLLM)
	log, err := logx.New(os.Stdout, env.String("LOG_LEVEL"), "mock-llm")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	scenario := env.String("MOCK_LLM_SCENARIO")
	if !slices.Contains(mockllm.Scenarios, scenario) {
		log.Error("invalid configuration", "error", "unknown MOCK_LLM_SCENARIO", "scenario", scenario)
		return 1
	}
	delay, err := env.Int("MOCK_LLM_CHUNK_DELAY_MS")
	if err != nil || delay < 0 {
		log.Error("invalid configuration", "error", "MOCK_LLM_CHUNK_DELAY_MS must be a non-negative integer")
		return 1
	}
	log.Info("mock-llm scenario", "scenario", scenario, "chunk_delay_ms", delay)

	h := mockllm.NewHandler(mockllm.Deps{Log: log, Scenario: scenario, ChunkDelay: time.Duration(delay) * time.Millisecond})
	if err := httpx.ListenAndServe(ctx, ":8080", h, log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}
