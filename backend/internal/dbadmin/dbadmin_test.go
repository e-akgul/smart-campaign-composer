package dbadmin_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"scc/internal/testdb"
)

// expectedGrants is the table privilege matrix (D16). Every table in the
// managed schemas must be listed; a new table without an entry fails the test,
// so its grants are decided explicitly (CLAUDE.md: new migration recipe).
var expectedGrants = map[string]map[string][]string{
	"public.cities":           {"scc_app": {"SELECT"}},
	"public.users":            {"scc_app": {"SELECT"}},
	"public.user_events":      {"scc_app": {"SELECT"}},
	"public.seed_meta":        {"scc_app": {"SELECT"}},
	"public.goose_db_version": {},
	"clock.app_clock":         {"scc_app": {"SELECT"}, "scc_mock": {"SELECT"}},
}

var privileges = []string{"SELECT", "INSERT", "UPDATE", "DELETE", "TRUNCATE", "REFERENCES", "TRIGGER"}

func TestGrantsMatrix(t *testing.T) {
	d := testdb.New(t)
	ctx := context.Background()

	rows, err := d.Admin.Query(ctx, `SELECT schemaname || '.' || tablename FROM pg_tables
		WHERE schemaname IN ('public', 'clock', 'mock_provider') ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	for _, table := range tables {
		want, ok := expectedGrants[table]
		if !ok {
			t.Errorf("table %s has no entry in the grants matrix", table)
			continue
		}
		for _, role := range []string{"scc_app", "scc_mock"} {
			for _, priv := range privileges {
				var has bool
				if err := d.Admin.QueryRow(ctx, "SELECT has_table_privilege($1, $2, $3)", role, table, priv).Scan(&has); err != nil {
					t.Fatal(err)
				}
				if expected := slices.Contains(want[role], priv); has != expected {
					t.Errorf("%s %s on %s: got %v, want %v", role, priv, table, has, expected)
				}
			}
		}
	}
	for table := range expectedGrants {
		if !slices.Contains(tables, table) {
			t.Errorf("matrix lists %s, which does not exist", table)
		}
	}
}

func expectDenied(t *testing.T, pool *pgxpool.Pool, role, sql string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), sql)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Errorf("%s: %q: got %v, want SQLSTATE 42501 (insufficient privilege)", role, sql, err)
	}
}

func expectAllowed(t *testing.T, pool *pgxpool.Pool, role, sql string) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql); err != nil {
		t.Errorf("%s: %q: %v", role, sql, err)
	}
}

func TestRoleBoundaries(t *testing.T) {
	d := testdb.New(t)

	for _, sql := range []string{
		"CREATE TABLE public.x (i int)",
		"CREATE TEMP TABLE x (i int)",
		"CREATE SCHEMA x",
		"INSERT INTO users (id, first_name, last_name, language, created_at) VALUES (999999, 'a', 'b', 'tr', now())",
		"UPDATE clock.app_clock SET skew = interval '1 day'",
		"SELECT * FROM goose_db_version",
		"CREATE TABLE mock_provider.x (i int)",
	} {
		expectDenied(t, d.App, "scc_app", sql)
	}
	expectAllowed(t, d.App, "scc_app", "SELECT count(*) FROM users")
	expectAllowed(t, d.App, "scc_app", "SELECT app_now()")

	for _, sql := range []string{
		"SELECT * FROM public.users",
		"CREATE TABLE mock_provider.x (i int)",
		"CREATE TABLE public.x (i int)",
	} {
		expectDenied(t, d.Mock, "scc_mock", sql)
	}
	expectAllowed(t, d.Mock, "scc_mock", "SELECT clock.app_now()")
	expectAllowed(t, d.Mock, "scc_mock", "SELECT app_now()")
}

func TestApplicationRolesHaveNoAdminAttributes(t *testing.T) {
	d := testdb.New(t)
	for _, role := range []string{"scc_app", "scc_mock"} {
		var super, createDB, createRole, login bool
		err := d.Admin.QueryRow(context.Background(),
			"SELECT rolsuper, rolcreatedb, rolcreaterole, rolcanlogin FROM pg_roles WHERE rolname = $1", role).
			Scan(&super, &createDB, &createRole, &login)
		if err != nil {
			t.Fatal(err)
		}
		if super || createDB || createRole || !login {
			t.Errorf("%s: super=%v createdb=%v createrole=%v login=%v", role, super, createDB, createRole, login)
		}
	}
}
