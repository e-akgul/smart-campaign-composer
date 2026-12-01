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
	"slices"
	"strconv"
	"syscall"
	"time"

	"scc/internal/api"
	"scc/internal/campaign"
	"scc/internal/config"
	"scc/internal/db"
	"scc/internal/dispatch"
	"scc/internal/httpx"
	"scc/internal/llm"
	"scc/internal/llmprovider"
	"scc/internal/logx"
	"scc/internal/migrateseed"
	"scc/internal/provider"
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

	res, err := llmprovider.Resolve(env.String("LLM_PROVIDER"), env.String("ANTHROPIC_API_KEY"))
	if err != nil {
		log.Error("invalid LLM configuration", "error", err.Error())
		return 1
	}
	log.Info("llm provider resolved", "llm_provider", string(res.Provider), "reason", res.Reason, "anthropic_api_key_set", res.KeySet)
	runner, err := newRunner(env, res)
	if err != nil {
		log.Error("invalid LLM configuration", "error", err.Error())
		return 1
	}

	pool, err := db.NewPool(ctx, db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD")), 10)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer pool.Close()

	sendRate, err := strconv.ParseFloat(env.String("SEND_RATE_PER_SECOND"), 64)
	if err != nil || sendRate < 1 || sendRate > 100 {
		log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
		return 1
	}
	llmRate, err := strconv.Atoi(env.String("LLM_RATE_PER_MINUTE"))
	if err != nil || llmRate < 0 || llmRate > 1000 {
		log.Error("LLM_RATE_PER_MINUTE must be a number from 0 (no limit) to 1000")
		return 1
	}
	if err := httpx.ListenAndServe(ctx, ":8080", api.NewHandler(api.Deps{Log: log, DB: pool, LLM: res, Runner: runner, Messages: campaign.MessageConfig{
		SMSFooter:      env.String("SMS_FOOTER"),
		PublicBaseURL:  env.String("PUBLIC_BASE_URL"),
		UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
	}, SendRate: sendRate, LLMRatePerMinute: llmRate, TrustProxy: api.ProxyTrust("web")}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}

// newRunner builds the LLM runner for the resolved provider. The mock gets a
// fixed, non-secret key; the real key goes only to the Claude endpoint.
func newRunner(env config.Env, res llmprovider.Resolution) (*llm.Runner, error) {
	effort := env.String("LLM_EFFORT")
	if !slices.Contains([]string{"low", "medium", "high", "xhigh", "max"}, effort) {
		return nil, fmt.Errorf("invalid LLM_EFFORT %q: want low, medium, high, xhigh or max", effort)
	}
	fallback := env.String("LLM_REFUSAL_FALLBACK")
	if fallback != "on" && fallback != "off" {
		return nil, fmt.Errorf("invalid LLM_REFUSAL_FALLBACK %q: want on or off", fallback)
	}
	cfg := llm.ClientConfig{BaseURL: llm.MockBaseURL, APIKey: llm.MockAPIKey}
	if res.Provider == llmprovider.Claude {
		cfg = llm.ClientConfig{BaseURL: llm.ClaudeBaseURL, APIKey: env.String("ANTHROPIC_API_KEY")}
	}
	return llm.NewRunner(llm.Config{
		Client:   llm.NewClient(cfg),
		Provider: string(res.Provider),
		Model:    env.String("LLM_MODEL"),
		Effort:   effort,
		Fallback: fallback == "on",
	}), nil
}

func runWorker(ctx context.Context, stdout, stderr io.Writer) int {
	env := config.For(config.Worker)
	log, ok := newLogger(env, "worker", stdout, stderr)
	if !ok {
		return 1
	}

	rate, err := strconv.ParseFloat(env.String("SEND_RATE_PER_SECOND"), 64)
	if err != nil || rate < 1 || rate > 100 {
		log.Error("SEND_RATE_PER_SECOND must be a number from 1 to 100")
		return 1
	}
	// Two pools (D2): leases, slots and the finalizer never wait behind
	// result writes.
	info := db.Compose(db.RoleApp, env.String("APP_DB_PASSWORD"))
	control, err := db.NewPool(ctx, info, 4)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer control.Close()
	results, err := db.NewPool(ctx, info, 16)
	if err != nil {
		log.Error("database pool", "error", err.Error())
		return 1
	}
	defer results.Close()

	cfg := dispatch.DefaultConfig()
	cfg.Rate = rate
	cfg.Render = dispatch.RenderConfig{
		PublicBaseURL: env.String("PUBLIC_BASE_URL"), UnsubscribeKey: env.String("UNSUBSCRIBE_HMAC_KEY"),
	}
	reg, send := worker.NewMetrics(results)
	deps := worker.Deps{
		Log: log, DB: control, Results: results,
		Provider: provider.New(provider.ComposeBaseURL, cfg.ProviderTimeout), Dispatch: cfg,
		Registry: reg, Send: send,
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = worker.Run(ctx, deps)
	}()
	err = httpx.ListenAndServe(ctx, ":8080", worker.NewHandler(deps), log)
	<-done
	if err != nil {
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
