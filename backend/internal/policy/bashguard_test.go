package policy_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runHook feeds one PreToolUse input to a hook script and returns its exit
// code and stderr.
func runHook(t *testing.T, script, dir, input string) (int, string) {
	t.Helper()
	cmd := exec.Command("sh", script)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(input)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0, stderr.String()
	case errors.As(err, &exitErr):
		return exitErr.ExitCode(), stderr.String()
	}
	t.Fatalf("hook did not run: %v", err)
	return -1, ""
}

func bashInput(t *testing.T, command string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// D18: .claude/hooks/bash-guard.sh keeps the API key out of the transcript
// and the gitleaks pre-commit scan in place. Each case is a command Claude
// might run; an empty reason means the command must pass.
func TestBashGuard(t *testing.T) {
	root := repoRoot(t)
	script := filepath.Join(root, ".claude", "hooks", "bash-guard.sh")
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	// The project lives under the home directory on a developer machine, so
	// `grep -r KEY ~` reaches it; in the test image the home is /root.
	t.Setenv("HOME", filepath.Dir(root))

	cases := []struct{ command, reason string }{
		// 1. Environment files.
		{"cat .env", "names a .env file"},
		{"head -n 3 ./.env", "names a .env file"},
		{"grep ANTHROPIC .env", "names a .env file"},
		{"source .env && make up", "names a .env file"},
		{"cat < .env", "names a .env file"},
		{`python3 -c "print(open('.env').read())"`, "names a .env file"},
		{`cat "$CLAUDE_PROJECT_DIR/.env"`, "names a .env file"},
		{"cat backend/../.env", "names a .env file"},
		{"cat .env.local", "names a .env file"},
		{"docker compose --env-file .env up", "names a .env file"},
		{"cat .*", "can expand to .env"},
		{"tail .e*", "can expand to .env"},
		{"cat .env.example", ""},
		{"diff .env.example compose.yaml", ""},
		{`grep -n '\.env' CLAUDE.md`, ""},
		{"ls .envrc", ""},
		{"cat '.*'", ""},
		{"ls .github/*", ""},
		// 2. Recursive searches that would read .env.
		{"grep -rn ANTHROPIC .", "also reads .env"},
		{"grep -R KEY ./", "also reads .env"},
		{"grep -rn KEY", "without a path"},
		{"grep -rn 'two words' ..", "also reads .env"},
		{"grep -r KEY ~", "also reads .env"},
		{"rg -uu KEY", "hidden and ignored"},
		{"rg --no-ignore --hidden KEY .", "hidden and ignored"},
		{"grep -rn KEY --include='*.go' .", ""},
		{"grep -rn KEY --exclude=.env .", ""},
		{"grep -rn KEY backend docs", ""},
		{"grep -n KEY compose.yaml", ""},
		{"grep -rn KEY backend 2>/dev/null", ""},
		{"rg KEY", ""},
		{"rg -uu KEY -g '!.env'", ""},
		{"git grep KEY", ""},
		// 3. Commands that print values from .env.
		{"docker compose config", "--no-interpolate"},
		{"docker compose -f compose.yaml config --format json", "--no-interpolate"},
		{"docker compose config --no-interpolate", ""},
		{"docker compose config --services", ""},
		{"docker inspect scc-api-1", "container environment"},
		{`docker inspect -f '{{.Config.Env}}' scc-api-1`, "container environment"},
		{`docker inspect -f '{{json .}}' scc-api-1`, "container environment"},
		{`docker inspect -f '{{.State.Status}}' scc-api-1`, ""},
		{`docker container inspect --format '{{json .HostConfig.PortBindings}}' x`, ""},
		{"docker compose exec web env", "inside a container"},
		{"docker compose exec api sh -c 'printenv'", "printenv"},
		{"env", "env without a command"},
		{"env | sort", "env without a command"},
		{"printenv", "printenv without a name"},
		{"printenv ANTHROPIC_API_KEY", "prints a secret"},
		{"export -p", "export -p"},
		{"cat /proc/1/environ", "environ"},
		{`echo "$ANTHROPIC_API_KEY"`, "ANTHROPIC_API_KEY"},
		{"env GOFLAGS=-mod=mod go test ./...", ""},
		{"printenv HOME", ""},
		{"docker compose ps", ""},
		{"make up", ""},
		// 4. Skipping or switching off the pre-commit scan.
		{`git commit --no-verify -m "x"`, "--no-verify"},
		{"git commit --no-veri -m x", "--no-verify"},
		{"git commit -n -m x", "-n is --no-verify"},
		{"git commit -anm x", "-n is --no-verify"},
		{"git -C backend commit --no-verify -m x", "--no-verify"},
		{"git add . && git commit -n -m x", "-n is --no-verify"},
		{`sh -c "git commit --no-verify -m x"`, "--no-verify"},
		{`x=$(git commit -n -m y)`, "-n is --no-verify"},
		{"git -c core.hooksPath=/dev/null commit -m x", "core.hooksPath"},
		{"git config core.hooksPath /dev/null", "must stay .githooks"},
		{"git config --unset core.hooksPath", "unsets core.hooksPath"},
		{"rm .githooks/pre-commit", "pre-commit hook"},
		{"chmod -x .githooks/pre-commit", "pre-commit hook"},
		{"echo exit 0 > .githooks/pre-commit", "overwrites"},
		{`git commit -m "docs: explain -n and --no-verify"`, ""},
		{"git commit -am x", ""},
		{"git config core.hooksPath .githooks", ""},
		{"git config --get core.hooksPath", ""},
		{"chmod +x .githooks/pre-commit", ""},
		{"git log --grep no-verify", ""},
		{"cat .githooks/pre-commit", ""},
	}
	for _, c := range cases {
		t.Run(c.command, func(t *testing.T) {
			code, stderr := runHook(t, script, root, bashInput(t, c.command))
			switch {
			case c.reason == "" && code != 0:
				t.Fatalf("blocked (exit %d): %s", code, stderr)
			case c.reason != "" && code != 2:
				t.Fatalf("exit %d, want 2 (blocked: %q); stderr: %s", code, c.reason, stderr)
			case c.reason != "" && !strings.Contains(stderr, c.reason):
				t.Fatalf("blocked for another reason: %s(want %q)", stderr, c.reason)
			}
		})
	}

	t.Run("input that is not JSON", func(t *testing.T) {
		if code, _ := runHook(t, script, root, "cat .env"); code != 2 {
			t.Fatalf("exit %d, want 2", code)
		}
		if code, _ := runHook(t, script, root, "ls -la"); code != 0 {
			t.Fatalf("exit %d, want 0", code)
		}
	})
}
