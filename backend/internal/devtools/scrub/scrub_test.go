package scrub

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fake secrets and personal data are assembled at runtime, so no
// secret-looking literal lands in the repository (GitHub push protection knows
// these prefixes, and the commit gate scans changed files with these rules).
func fake(prefix string, n int) string { return prefix + strings.Repeat("a1", n) }

var (
	fakeEmail = "some" + "one" + "@" + "gmail" + ".com"
	fakePhone = "+90 " + "532 " + "123 45 67"
	fakePath  = "/Us" + "ers/some" + "one/project"
	fakeSlug  = "/-Us" + "ers-some" + "one-Desktop-project/"
)

func scan(t *testing.T, text string) []Finding {
	t.Helper()
	f, err := ScanReader("x.md", strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestDetects(t *testing.T) {
	cases := []struct{ rule, text string }{
		{"anthropic-api-key", "key: " + fake("sk-"+"ant-", 12)},
		{"aws-access-key", "AKIA" + strings.Repeat("Q", 16)},
		{"private-key", "-----BEGIN " + "RSA PRIVATE KEY-----"},
		{"bearer-token", "Authorization: Bearer " + fake("tok", 12)},
		{"password-literal", `password = "` + fake("p", 4) + `"`},
		{"password-literal", `Parola = "` + fake("p", 4) + `"`},
		{"password-literal", `veritabanı şifresi: '` + fake("p", 4) + `'`},
		{"password-unquoted", "  password: " + fake("p", 4)},
		{"password-unquoted", "Şifrem: " + fake("p", 4)},
		{"password-unquoted", "parola: " + fake("p", 4)},
		{"password-env", "APP_DB_PASSWORD=" + fake("p", 4)},
		{"password-env", "      POSTGRES_PASSWORD: " + fake("p", 4)},
		{"url-password", "postgres://app:" + fake("p", 4) + "@db:5432/scc"},
		{"email", "contact: " + fakeEmail},
		{"phone-tr", "phone: " + fakePhone},
		{"local-path", "cd " + fakePath},
		{"local-path-slug", "~/.claude/projects" + fakeSlug + "memory"},
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			found := scan(t, c.text)
			if len(found) != 1 || found[0].Rule != c.rule {
				t.Fatalf("got %v, want one %s finding", found, c.rule)
			}
			if strings.Contains(found[0].String(), "1a1a1a") {
				t.Fatalf("finding is not masked: %s", found[0])
			}
		})
	}
}

func TestAllowsProjectPlaceholders(t *testing.T) {
	for _, text := range []string{
		"APP_DB_PASSWORD=",
		"APP_DB_PASSWORD: ${APP_DB_PASSWORD:-demo-only-app-password}",
		"POSTGRES_PASSWORD=test-only-migrator-password",
		"      POSTGRES_PASSWORD: test-only-migrator-password",
		"      POSTGRES_PASSWORD: ${MIGRATOR_DB_PASSWORD:-demo-only-migrator-password}",
		"SCC_TEST_DATABASE_URL: postgres://scc_migrator:test-only-migrator-password@postgres:5432/postgres?sslmode=disable",
		`password: "demo-only-app-password"`,
		"password: ${APP_DB_PASSWORD}",
		"şifre: <value>",
		"Parola alanı boş bırakılamaz.",
		"şifreleme anahtarı rotasyonu: yok",
		"RoleSpec{Name: db.RoleApp, Password: cfg.AppPassword}",
		"		Password: cfg.AppPassword,",
		"runner work dir: /tmp/-Users-runner-work-repo/",
		"Co-Authored-By: Claude <noreply@anthropic.com>",
		"seed user: ayse.yilmaz21@example.org",
		"seed phone: +90 500 012 34 56",
		"container path: /home/node/app and /home/nonroot",
		"sha256:4309855421008b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee",
	} {
		if found := scan(t, text); len(found) != 0 {
			t.Errorf("false positive on %q: %v", text, found)
		}
	}
}

func TestScanPathsSkipsHiddenStagingDirectories(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".raw"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".raw", "raw.md"), []byte(fakePath), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "clean.md"), []byte("nothing here"), 0o644); err != nil {
		t.Fatal(err)
	}
	found, err := ScanPaths([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Fatalf("staging directory must be skipped, got %v", found)
	}
}
