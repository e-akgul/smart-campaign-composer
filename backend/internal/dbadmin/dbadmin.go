// Package dbadmin holds the admin-side database operations of migrate-seed
// and the test template builder: advisory locks, login roles and
// database-level grants (D16).
package dbadmin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/db"
)

// Advisory lock keys. Constants instead of hashtext(), whose output is not
// guaranteed to stay stable across Postgres versions.
const (
	MigrateSeedLock  int64 = 0x5343_4353_4545_4401 // "SCCSEED" + 1
	TestTemplateLock int64 = 0x5343_4354_4D50_4C01 // "SCCTMPL" + 1
)

// Querier is satisfied by *pgxpool.Pool, *pgx.Conn and pgx.Tx.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// RoleSpec describes a login role managed by migrate-seed.
type RoleSpec struct {
	Name       string
	Password   string
	SearchPath []string
}

// AppRoles returns the application and mock roles with their search paths.
func AppRoles(appPassword, mockPassword string) []RoleSpec {
	return []RoleSpec{
		{Name: db.RoleApp, Password: appPassword, SearchPath: []string{"public", "clock"}},
		{Name: db.RoleMock, Password: mockPassword, SearchPath: []string{"mock_provider", "clock"}},
	}
}

// WithAdvisoryLock runs fn while holding a session-level advisory lock on a
// dedicated connection. A crashed holder releases the lock with its session.
func WithAdvisoryLock(ctx context.Context, pool *pgxpool.Pool, key int64, fn func(context.Context) error) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("acquire lock connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", key); err != nil {
		return fmt.Errorf("advisory lock: %w", err)
	}
	defer func() {
		_, _ = conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock($1)", key)
	}()
	return fn(ctx)
}

// EnsureRoles creates missing login roles and re-applies their attributes,
// passwords and search paths on every run, so passwords can rotate. The
// statements are built server-side with format(%I, %L); the password never
// appears in logs because only error codes are reported.
//
// Roles are cluster-wide while advisory locks are per database, so two jobs
// working on different databases of one cluster (parallel test packages) can
// race on the same role. Such conflicts are retried.
func EnsureRoles(ctx context.Context, q Querier, roles []RoleSpec) error {
	var err error
	for attempt := range 5 {
		if err = ensureRoles(ctx, q, roles); err == nil || !isCatalogConflict(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(50*(attempt+1)) * time.Millisecond):
		}
	}
	return err
}

// isCatalogConflict matches concurrent role changes: "tuple concurrently
// updated" (XX000) and duplicate creation (42710, 23505).
func isCatalogConflict(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	switch pgErr.Code {
	case "42710", "23505":
		return true
	case "XX000":
		return strings.Contains(pgErr.Message, "concurrently")
	}
	return false
}

func ensureRoles(ctx context.Context, q Querier, roles []RoleSpec) error {
	for _, r := range roles {
		var exists bool
		if err := q.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = $1)", r.Name).Scan(&exists); err != nil {
			return fmt.Errorf("look up role %s: %w", r.Name, err)
		}
		if !exists {
			if err := execFormatted(ctx, q, "SELECT format('CREATE ROLE %I', $1::text)", r.Name); err != nil {
				return fmt.Errorf("create role %s: %w", r.Name, err)
			}
		}
		const alter = "SELECT format('ALTER ROLE %I WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', $1::text, $2::text)"
		if err := execFormatted(ctx, q, alter, r.Name, r.Password); err != nil {
			return fmt.Errorf("configure role %s: %w", r.Name, err)
		}
		if len(r.SearchPath) > 0 {
			const path = "SELECT format('ALTER ROLE %I SET search_path TO %s', $1::text, " +
				"(SELECT string_agg(quote_ident(s), ', ' ORDER BY i) FROM unnest($2::text[]) WITH ORDINALITY AS t(s, i)))"
			if err := execFormatted(ctx, q, path, r.Name, r.SearchPath); err != nil {
				return fmt.Errorf("search path of role %s: %w", r.Name, err)
			}
		}
	}
	return nil
}

// ApplyDatabaseGrants lets only the application roles connect to the database
// and removes the default PUBLIC privileges (including TEMP). It runs on every
// migrate-seed run and after every test clone, because CREATE DATABASE ...
// TEMPLATE does not copy database-level privileges.
func ApplyDatabaseGrants(ctx context.Context, q Querier, database string) error {
	stmts := []string{
		"SELECT format('REVOKE ALL ON DATABASE %I FROM PUBLIC', $1::text)",
		"SELECT format('GRANT CONNECT ON DATABASE %I TO scc_app, scc_mock', $1::text)",
	}
	for _, s := range stmts {
		if err := execFormatted(ctx, q, s, database); err != nil {
			return fmt.Errorf("database grants on %s: %w", database, err)
		}
	}
	return nil
}

func execFormatted(ctx context.Context, q Querier, formatSQL string, args ...any) error {
	var stmt string
	if err := q.QueryRow(ctx, formatSQL, args...).Scan(&stmt); err != nil {
		return err
	}
	_, err := q.Exec(ctx, stmt)
	return err
}
