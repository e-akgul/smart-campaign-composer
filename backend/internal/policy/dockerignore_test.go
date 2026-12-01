package policy_test

import (
	"strings"
	"testing"
)

// R36a / D16: neither image build context carries an environment file. The
// backend context is the repository root and allows only listed paths; the
// web context is web/, where Vite would read VITE_* values into the bundle.
func TestDockerignoresKeepEnvFilesOut(t *testing.T) {
	for file, want := range map[string][]string{
		"backend/Dockerfile.dockerignore": {".env", "**/.env"},
		"web/.dockerignore":               {".env", ".env.*", "**/.env", "**/.env.*"},
		"web/e2e/.dockerignore":           {".env", ".env.*", "**/.env", "**/.env.*"},
	} {
		lines := map[string]bool{}
		for _, l := range strings.Split(readFile(t, file), "\n") {
			lines[strings.TrimSpace(l)] = true
		}
		for _, w := range want {
			if !lines[w] {
				t.Errorf("%s lacks %q", file, w)
			}
		}
		for l := range lines {
			if strings.HasPrefix(l, "!") && strings.Contains(l, ".env") && l != "!.env.example" {
				t.Errorf("%s re-includes an environment file: %q", file, l)
			}
		}
	}
}
