package policy_test

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// repoRoot walks up from the package directory to the directory holding
// compose.yaml (the repository root on a host, /src in the test image).
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "compose.yaml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("compose.yaml not found above the test directory")
		}
		dir = parent
	}
}

func readFile(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type composeFile struct {
	Services map[string]map[string]any `yaml:"services"`
	Networks map[string]map[string]any `yaml:"networks"`
}

func loadCompose(t *testing.T, rel string) composeFile {
	t.Helper()
	var c composeFile
	if err := yaml.Unmarshal([]byte(readFile(t, rel)), &c); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	return c
}

// envKeys returns the keys of a service's environment mapping.
func envKeys(svc map[string]any) map[string]string {
	out := map[string]string{}
	env, _ := svc["environment"].(map[string]any)
	for k, v := range env {
		s, _ := v.(string)
		out[k] = s
	}
	return out
}

// dotenvKeys parses KEY=VALUE lines, ignoring comments and blank lines.
func dotenvKeys(t *testing.T, rel string) map[string]string {
	t.Helper()
	out := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(readFile(t, rel)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("%s: malformed line %q", rel, line)
		}
		if _, dup := out[key]; dup {
			t.Fatalf("%s: %s appears twice", rel, key)
		}
		out[key] = value
	}
	return out
}

var (
	interpolation = regexp.MustCompile(`\$\{([A-Z0-9_]+)(?::-([^}]*))?\}`)
	anyDollar     = regexp.MustCompile(`\$\{[^}]*\}`)
	makeVar       = regexp.MustCompile(`(?m)^([A-Z_]+)\s*:=\s*(\S+)`)
	dockerArg     = regexp.MustCompile(`(?m)^ARG ([A-Z_]+)=(\S+)`)
)

func set(keys ...string) map[string]bool {
	m := map[string]bool{}
	for _, k := range keys {
		m[k] = true
	}
	return m
}

func sameKeys[V any](a map[string]V, b map[string]bool) (missing, extra []string) {
	for k := range b {
		if _, ok := a[k]; !ok {
			missing = append(missing, k)
		}
	}
	for k := range a {
		if !b[k] {
			extra = append(extra, k)
		}
	}
	return missing, extra
}
