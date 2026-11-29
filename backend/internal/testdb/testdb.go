// Package testdb gives each test its own Postgres database (D9).
//
// A template database with roles, grants and migrations is built once per
// test cluster (guarded by an advisory lock, so parallel test packages
// cooperate) and cloned for every test. The template is rebuilt when the
// migrations change.
//
// Database tests need SCC_TEST_DATABASE_URL (the admin URL of the maintenance
// database). Without it they skip, except inside the offline test sandbox
// (SCC_TEST_SANDBOX=1), where a missing database is a failure.
package testdb

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/config"
	"scc/internal/db"
	"scc/internal/dbadmin"
	"scc/internal/migrations"
)

// Fixed test-only passwords of the application roles in the test cluster.
const (
	AppPassword  = "test-only-app-password"
	MockPassword = "test-only-mock-password"
	templateName = "scc_template"
	buildName    = "scc_template_build"
)

// DB is one cloned test database with a pool per role.
type DB struct {
	Name      string
	AdminInfo db.ConnInfo
	AppInfo   db.ConnInfo
	MockInfo  db.ConnInfo
	Admin     *pgxpool.Pool
	App       *pgxpool.Pool
	Mock      *pgxpool.Pool
}

var (
	templateOnce sync.Once
	templateErr  error
)

// Sandbox reports whether the tests run inside the offline test sandbox.
func Sandbox() bool {
	return config.For(config.Tests).String("SCC_TEST_SANDBOX") == "1"
}

// MaintenanceInfo returns the admin connection to the maintenance database,
// skipping (or failing in the sandbox) when it is not configured.
func MaintenanceInfo(t testing.TB) db.ConnInfo {
	t.Helper()
	raw := config.For(config.Tests).String("SCC_TEST_DATABASE_URL")
	if raw == "" {
		if Sandbox() {
			t.Fatal("SCC_TEST_DATABASE_URL is required inside the test sandbox")
		}
		t.Skip("SCC_TEST_DATABASE_URL not set; database tests run with `make test`")
	}
	info, err := parseURL(raw)
	if err != nil {
		t.Fatalf("SCC_TEST_DATABASE_URL: %v", err)
	}
	return info
}

// New returns a fresh database cloned from the migrated template.
func New(t testing.TB) *DB {
	t.Helper()
	maint := MaintenanceInfo(t)
	ctx := context.Background()

	templateOnce.Do(func() { templateErr = ensureTemplate(ctx, maint) })
	if templateErr != nil {
		t.Fatalf("test template: %v", templateErr)
	}

	name := uniqueName()
	admin := connect(t, maint, 2)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE "+templateName); err != nil {
		t.Fatalf("clone template: %v", err)
	}
	t.Cleanup(func() { dropDatabase(t, admin, name) })

	d := &DB{Name: name, AdminInfo: maint.WithDatabase(name)}
	d.AppInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleApp, Password: AppPassword}
	d.MockInfo = db.ConnInfo{Host: maint.Host, Port: maint.Port, Database: name, User: db.RoleMock, Password: MockPassword}
	d.Admin = connect(t, d.AdminInfo, 4)
	if err := dbadmin.ApplyDatabaseGrants(ctx, d.Admin, name); err != nil {
		t.Fatalf("grants on clone: %v", err)
	}
	d.App = connect(t, d.AppInfo, 4)
	d.Mock = connect(t, d.MockInfo, 4)
	return d
}

// Empty returns a fresh database without migrations, for migration tests.
// Roles exist cluster-wide once the template has been built.
func Empty(t testing.TB) *DB {
	t.Helper()
	maint := MaintenanceInfo(t)
	ctx := context.Background()
	templateOnce.Do(func() { templateErr = ensureTemplate(ctx, maint) })
	if templateErr != nil {
		t.Fatalf("test template: %v", templateErr)
	}

	name := uniqueName()
	admin := connect(t, maint, 2)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() { dropDatabase(t, admin, name) })
	d := &DB{Name: name, AdminInfo: maint.WithDatabase(name)}
	d.Admin = connect(t, d.AdminInfo, 4)
	return d
}

func ensureTemplate(ctx context.Context, maint db.ConnInfo) error {
	digest, err := migrations.Digest()
	if err != nil {
		return err
	}
	pool, err := db.NewPool(ctx, maint, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.WaitReady(ctx, pool, 30*time.Second); err != nil {
		return err
	}

	return dbadmin.WithAdvisoryLock(ctx, pool, dbadmin.TestTemplateLock, func(ctx context.Context) error {
		var comment *string
		err := pool.QueryRow(ctx,
			"SELECT shobj_description(oid, 'pg_database') FROM pg_database WHERE datname = $1", templateName).Scan(&comment)
		switch {
		case err == nil && comment != nil && *comment == digest:
			return nil // up to date
		case err == nil:
			if _, err := pool.Exec(ctx, "ALTER DATABASE "+templateName+" WITH IS_TEMPLATE false"); err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, "DROP DATABASE "+templateName+" WITH (FORCE)"); err != nil {
				return err
			}
		case !errors.Is(err, pgx.ErrNoRows):
			return err
		}

		if _, err := pool.Exec(ctx, "DROP DATABASE IF EXISTS "+buildName+" WITH (FORCE)"); err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, "CREATE DATABASE "+buildName); err != nil {
			return err
		}
		if err := dbadmin.EnsureRoles(ctx, pool, dbadmin.AppRoles(AppPassword, MockPassword)); err != nil {
			return err
		}
		build := maint.WithDatabase(buildName)
		if err := migrate(ctx, build); err != nil {
			return err
		}
		for _, stmt := range []string{
			"ALTER DATABASE " + buildName + " RENAME TO " + templateName,
			"ALTER DATABASE " + templateName + " WITH IS_TEMPLATE true ALLOW_CONNECTIONS false",
			"COMMENT ON DATABASE " + templateName + " IS '" + digest + "'",
		} {
			if _, err := pool.Exec(ctx, stmt); err != nil {
				return fmt.Errorf("%s: %w", stmt, err)
			}
		}
		return nil
	})
}

func migrate(ctx context.Context, info db.ConnInfo) error {
	pool, err := db.NewPool(ctx, info, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := dbadmin.ApplyDatabaseGrants(ctx, pool, info.Database); err != nil {
		return err
	}
	_, err = migrations.Apply(ctx, info)
	return err
}

func connect(t testing.TB, info db.ConnInfo, maxConns int32) *pgxpool.Pool {
	t.Helper()
	pool, err := db.NewPool(context.Background(), info, maxConns)
	if err != nil {
		t.Fatalf("connect %s: %v", info, err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func dropDatabase(t testing.TB, admin *pgxpool.Pool, name string) {
	t.Helper()
	if _, err := admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
		t.Errorf("drop %s: %v", name, err)
	}
}

func uniqueName() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "t_" + hex.EncodeToString(b)
}

func parseURL(raw string) (db.ConnInfo, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return db.ConnInfo{}, err
	}
	port := db.DefaultPort
	if p := u.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return db.ConnInfo{}, fmt.Errorf("port: %w", err)
		}
	}
	password, _ := u.User.Password()
	return db.ConnInfo{
		Host:     u.Hostname(),
		Port:     port,
		Database: trimSlash(u.Path),
		User:     u.User.Username(),
		Password: password,
	}, nil
}

func trimSlash(p string) string {
	if len(p) > 0 && p[0] == '/' {
		return p[1:]
	}
	return p
}
