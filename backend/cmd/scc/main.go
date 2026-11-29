// Command scc is the application binary: `scc api`, `scc worker` and
// `scc migrate-seed` run the compose services of the same name.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"scc/internal/api"
	"scc/internal/config"
	"scc/internal/db"
	"scc/internal/httpx"
	"scc/internal/llmprovider"
	"scc/internal/logx"
	"scc/internal/migrateseed"
	"scc/internal/worker"
)

const usage = "usage: scc api | worker | migrate-seed"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	switch args[0] {
	case "api":
		return runAPI(ctx, stdout, stderr)
	case "worker":
		return runWorker(ctx, stdout, stderr)
	case "migrate-seed":
		return runMigrateSeed(ctx, stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

func newLogger(env config.Env, service string, stdout, stderr io.Writer) (*slog.Logger, bool) {
	log, err := logx.New(stdout, env.String("LOG_LEVEL"), service)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return nil, false
	}
	return log, true
}

func runAPI(ctx context.Context, stdout, stderr io.Writer) int {
	env := config.For(config.API)
	log, ok := newLogger(env, "api", stdout, stderr)
	if !ok {
		return 1
	}

	llm, err := llmprovider.Resolve(env.String("LLM_PROVIDER"), env.String("ANTHROPIC_API_KEY"))
	if err != nil {
		log.Error("invalid LLM configuration", "error", err.Error())
		return 1
	}
	log.Info("llm provider resolved", "llm_provider", string(llm.Provider), "reason", llm.Reason, "anthropic_api_key_set", llm.KeySet)

	pool, err := db.NewPool(ctx, db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD")), 10)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer pool.Close()

	if err := httpx.ListenAndServe(ctx, ":8080", api.NewHandler(api.Deps{Log: log, DB: pool, LLM: llm}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}

func runWorker(ctx context.Context, stdout, stderr io.Writer) int {
	env := config.For(config.Worker)
	log, ok := newLogger(env, "worker", stdout, stderr)
	if !ok {
		return 1
	}

	pool, err := db.NewPool(ctx, db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD")), 10)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer pool.Close()

	if err := httpx.ListenAndServe(ctx, ":8080", worker.NewHandler(worker.Deps{Log: log, DB: pool}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}

func runMigrateSeed(ctx context.Context, stdout, stderr io.Writer) int {
	env := config.For(config.MigrateSeed)
	log, ok := newLogger(env, "migrate-seed", stdout, stderr)
	if !ok {
		return 1
	}
	users, err := env.Int("SEED_USERS")
	if err != nil {
		log.Error("invalid configuration", "error", err.Error())
		return 1
	}

	cfg := migrateseed.Config{
		Admin:          db.Compose(db.RoleMigrator, env.String("MIGRATOR_DB_PASSWORD")),
		AppPassword:    env.String("APP_DB_PASSWORD"),
		MockPassword:   env.String("MOCK_DB_PASSWORD"),
		SeedUsers:      users,
		ConnectTimeout: 30 * time.Second,
	}
	if _, err := migrateseed.Run(ctx, cfg, log); err != nil {
		log.Error("migrate-seed failed", "error", err.Error())
		return 1
	}
	return 0
}
