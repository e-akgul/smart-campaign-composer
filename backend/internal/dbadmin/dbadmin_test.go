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
	"public.campaigns":        {"scc_app": {"SELECT", "INSERT", "UPDATE"}},
	"public.messages":         {"scc_app": {"SELECT", "INSERT", "UPDATE"}},
	// Versions and LLM records are append-only for the application (D16).
	"public.segment_versions":    {"scc_app": {"SELECT", "INSERT"}},
	"public.content_versions":    {"scc_app": {"SELECT", "INSERT"}},
	"public.llm_calls":           {"scc_app": {"SELECT", "INSERT"}},
	"public.send_attempts":       {"scc_app": {"SELECT", "INSERT"}},
	"public.send_audiences":      {"scc_app": {"SELECT", "INSERT"}},
	"public.rate_limits":         {"scc_app": {"SELECT", "UPDATE"}},
	"public.idempotency_keys":    {"scc_app": {"SELECT", "INSERT", "UPDATE", "DELETE"}},
	"mock_provider.reservations": {"scc_mock": {"SELECT", "INSERT", "UPDATE"}},
	"mock_provider.request_log":  {"scc_mock": {"SELECT", "INSERT"}},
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
		// Immutable versions and LLM records (D16).
		"UPDATE segment_versions SET seq = seq",
		"DELETE FROM segment_versions",
		"UPDATE content_versions SET seq = seq",
		"DELETE FROM content_versions",
		"UPDATE llm_calls SET attempt = attempt",
		"DELETE FROM llm_calls",
		"DELETE FROM messages",
		"DELETE FROM campaigns",
		"UPDATE send_attempts SET latency_ms = 0",
		"DELETE FROM send_attempts",
		"UPDATE send_audiences SET user_ids = '{}'",
		"DELETE FROM send_audiences",
		"INSERT INTO rate_limits (channel) VALUES ('sms')",
		"SELECT * FROM mock_provider.reservations",
	} {
		expectDenied(t, d.App, "scc_app", sql)
	}
	expectAllowed(t, d.App, "scc_app", "SELECT count(*) FROM users")
	expectAllowed(t, d.App, "scc_app", "SELECT app_now()")
	expectAllowed(t, d.App, "scc_app", "SELECT message_id('00000000-0000-0000-0000-000000000001', 'sms', 1)")

	for _, sql := range []string{
		"SELECT * FROM public.users",
		"SELECT * FROM public.messages",
		"SELECT * FROM public.campaigns",
		"SELECT * FROM public.send_attempts",
		"SELECT * FROM public.send_audiences",
		"CREATE TABLE mock_provider.x (i int)",
		"CREATE TABLE public.x (i int)",
		"DELETE FROM mock_provider.reservations",
	} {
		expectDenied(t, d.Mock, "scc_mock", sql)
	}
	expectAllowed(t, d.Mock, "scc_mock", "SELECT clock.app_now()")
	expectAllowed(t, d.Mock, "scc_mock", "SELECT app_now()")
	expectAllowed(t, d.Mock, "scc_mock",
		"INSERT INTO mock_provider.request_log (key, channel, attempt, outcome) VALUES ('k', 'sms', 1, 'accepted')")
}

// S39, D3: the message id is deterministic over (campaign, channel, recipient), so
// a re-created row keeps its provider Idempotency-Key (S39).
func TestMessageIDIsDeterministic(t *testing.T) {
	d := testdb.New(t)
	const q = "SELECT message_id($1, $2, $3)::text"
	campaign := "4b0f7a1e-2c3d-4e5f-8a9b-0c1d2e3f4a5b"
	var a, b, other string
	ctx := context.Background()
	if err := d.App.QueryRow(ctx, q, campaign, "sms", int64(42)).Scan(&a); err != nil {
		t.Fatal(err)
	}
	if err := d.App.QueryRow(ctx, q, campaign, "sms", int64(42)).Scan(&b); err != nil {
		t.Fatal(err)
	}
	if err := d.App.QueryRow(ctx, q, campaign, "email", int64(42)).Scan(&other); err != nil {
		t.Fatal(err)
	}
	if a != b || a == other || a[14] != '5' {
		t.Fatalf("message_id: %s, %s, %s (want equal, different per channel, version 5)", a, b, other)
	}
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
