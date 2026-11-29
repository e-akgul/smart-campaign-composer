package policy_test

import (
	"strings"
	"testing"
)

// R28a / R51b: real environment files stay out of git; only .env.example is
// committed. The test image has no .git, so the rules are read from .gitignore.
func TestGitignoreKeepsEnvFilesOut(t *testing.T) {
	lines := map[string]bool{}
	for _, l := range strings.Split(readFile(t, ".gitignore"), "\n") {
		lines[strings.TrimSpace(l)] = true
	}
	for _, want := range []string{".env", ".env.*", "!.env.example", "ai-sessions/.raw/", ".claude/settings.local.json"} {
		if !lines[want] {
			t.Errorf(".gitignore lacks %q", want)
		}
	}
	for l := range lines {
		if strings.HasPrefix(l, "!") && l != "!.env.example" && strings.Contains(l, ".env") {
			t.Errorf(".gitignore re-includes an environment file: %q", l)
		}
	}
}
