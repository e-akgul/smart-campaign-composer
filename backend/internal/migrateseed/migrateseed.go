// Package migrateseed is the one-shot job that prepares the database: roles,
// database grants, migrations, the seed and the seed time shift. It is safe to
// run any number of times, also concurrently.
package migrateseed

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"scc/internal/db"
	"scc/internal/dbadmin"
	"scc/internal/migrations"
	"scc/internal/seed"
)

// Config holds the job's settings.
type Config struct {
	Admin          db.ConnInfo
	AppPassword    string
	MockPassword   string
	SeedUsers      int
	ConnectTimeout time.Duration
}

// Result summarizes one run.
type Result struct {
	MigrationsApplied []string
	SeedLoaded        bool
	Users             int64
	Events            int64
	Shift             string
}

// Run executes the job. Concurrent runs serialize on an advisory lock.
func Run(ctx context.Context, cfg Config, log *slog.Logger) (Result, error) {
	var res Result
	pool, err := db.NewPool(ctx, cfg.Admin, 4)
	if err != nil {
		return res, err
	}
	defer pool.Close()

	timeout := cfg.ConnectTimeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	if err := db.WaitReady(ctx, pool, timeout); err != nil {
		return res, err
	}

	err = dbadmin.WithAdvisoryLock(ctx, pool, dbadmin.MigrateSeedLock, func(ctx context.Context) error {
		if err := dbadmin.EnsureRoles(ctx, pool, dbadmin.AppRoles(cfg.AppPassword, cfg.MockPassword)); err != nil {
			return err
		}
		if err := dbadmin.ApplyDatabaseGrants(ctx, pool, cfg.Admin.Database); err != nil {
			return err
		}
		applied, err := migrations.Apply(ctx, cfg.Admin)
		if err != nil {
			return err
		}
		res.MigrationsApplied = applied

		if res.SeedLoaded, err = seed.EnsureLoaded(ctx, pool, cfg.SeedUsers); err != nil {
			return err
		}
		if res.Shift, err = seed.Shift(ctx, pool); err != nil {
			return err
		}
		if err := pool.QueryRow(ctx, "SELECT (SELECT count(*) FROM users), (SELECT count(*) FROM user_events)").Scan(&res.Users, &res.Events); err != nil {
			return fmt.Errorf("count seed rows: %w", err)
		}
		return nil
	})
	if err != nil {
		return res, err
	}

	log.Info("migrate-seed finished",
		"migrations_applied", len(res.MigrationsApplied),
		"seed_loaded", res.SeedLoaded,
		"users", res.Users,
		"events", res.Events,
		"time_shift", res.Shift)
	return res, nil
}
