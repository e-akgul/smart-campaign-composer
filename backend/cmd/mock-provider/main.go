// Command mock-provider runs the SMS/e-mail provider imitation.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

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

	cfg, err := providerConfig(env)
	if err != nil {
		log.Error("configuration", "error", err.Error())
		return 1
	}
	if err := httpx.ListenAndServe(ctx, ":8080", mockprovider.NewHandler(mockprovider.Deps{Log: log, DB: pool, Config: cfg}), log); err != nil {
		log.Error("http server", "error", err.Error())
		return 1
	}
	return 0
}

// providerConfig reads the mock provider's behavior (R18b, R18f).
func providerConfig(env config.Env) (mockprovider.Config, error) {
	var c mockprovider.Config
	for name, dst := range map[string]*int{
		"MOCK_PROVIDER_5XX_PERCENT": &c.Percent5xx, "MOCK_PROVIDER_429_PERCENT": &c.Percent429,
		"MOCK_PROVIDER_TIMEOUT_PERCENT": &c.PercentTimeout, "MOCK_PROVIDER_RATE_LIMIT": &c.RateLimit,
	} {
		n, err := env.Int(name)
		if err != nil || n < 0 {
			return c, fmt.Errorf("%s must be a whole number of at least 0", name)
		}
		*dst = n
	}
	if c.Percent5xx+c.Percent429+c.PercentTimeout > 100 {
		return c, errors.New("the fault percentages add up to more than 100")
	}
	lo, hi, ok := strings.Cut(env.String("MOCK_PROVIDER_LATENCY_MS"), "-")
	minMS, err1 := strconv.Atoi(lo)
	maxMS, err2 := strconv.Atoi(hi)
	if !ok || err1 != nil || err2 != nil || minMS < 0 || maxMS < minMS {
		return c, errors.New("MOCK_PROVIDER_LATENCY_MS must look like 50-500")
	}
	c.LatencyMin, c.LatencyMax = time.Duration(minMS)*time.Millisecond, time.Duration(maxMS)*time.Millisecond
	seed, err := strconv.ParseUint(env.String("MOCK_PROVIDER_SEED"), 10, 64)
	if err != nil {
		return c, errors.New("MOCK_PROVIDER_SEED must be a whole number")
	}
	c.Seed = seed
	c.StaleAfter, c.HoldMax = 30*time.Second, 10*time.Second
	return c, nil
}
