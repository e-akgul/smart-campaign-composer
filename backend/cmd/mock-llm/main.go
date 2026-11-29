// Command mock-llm runs the Anthropic Messages API imitation.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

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

	if err := httpx.ListenAndServe(ctx, ":8080", mockllm.NewHandler(mockllm.Deps{Log: log}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}
