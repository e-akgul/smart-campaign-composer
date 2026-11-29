// Command mock-provider runs the SMS/e-mail provider imitation.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"scc/internal/config"
	"scc/internal/db"
	"scc/internal/httpx"
	"scc/internal/logx"
	"scc/internal/mockprovider"
)

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	env := config.For(config.MockProvider)
	log, err := logx.New(os.Stdout, env.String("LOG_LEVEL"), "mock-provider")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	pool, err := db.NewPool(ctx, db.Compose(db.RoleMock, env.String("MOCK_DB_PASSWORD")), 10)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer pool.Close()

	if err := httpx.ListenAndServe(ctx, ":8080", mockprovider.NewHandler(mockprovider.Deps{Log: log, DB: pool}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}
