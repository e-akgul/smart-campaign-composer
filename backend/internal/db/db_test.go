package db

import "testing"

// Settings that pgx would take from PG* variables must not reach the
// connection: only the config registry decides how the services connect.
func TestConfigIgnoresPGEnvironment(t *testing.T) {
	t.Setenv("PGOPTIONS", "-c statement_timeout=1")
	t.Setenv("PGTZ", "Asia/Tokyo")
	t.Setenv("PGTARGETSESSIONATTRS", "standby")
	t.Setenv("PGAPPNAME", "intruder")
	t.Setenv("PGHOST", "intruder.invalid")
	t.Setenv("PGPORT", "6543")

	info := Compose(RoleApp, "test-only-app-password")
	pool, err := poolConfig(info, 4)
	if err != nil {
		t.Fatal(err)
	}
	single, err := ConnConfig(info)
	if err != nil {
		t.Fatal(err)
	}
	for name, cc := range map[string]map[string]string{"pool": pool.ConnConfig.RuntimeParams, "single": single.RuntimeParams} {
		if len(cc) != 1 || cc["application_name"] != applicationName {
			t.Errorf("%s: runtime params = %v, want only application_name=%s", name, cc, applicationName)
		}
	}
	if pool.ConnConfig.ValidateConnect != nil || single.ValidateConnect != nil {
		t.Error("target_session_attrs from the environment set a connect validator")
	}
	if c := pool.ConnConfig; c.Host != DefaultHost || c.Port != DefaultPort || c.Database != DefaultName || c.User != RoleApp {
		t.Errorf("connection = %s:%d/%s as %s", c.Host, c.Port, c.Database, c.User)
	}
	if pool.MaxConns != 4 {
		t.Errorf("MaxConns = %d, want 4", pool.MaxConns)
	}
}
