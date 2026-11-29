package policy_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// R48b: the commit gate (.claude/hooks/commit-gate.sh) is fed sample
// PreToolUse inputs. These cases cover the decisions taken before the slow
// steps; scrub, docs-check and `make lint test` have their own tests. The
// project directory is an empty temporary directory, so a command that passes
// the early checks is stopped by docs-check there.
func TestCommitGate(t *testing.T) {
	script := filepath.Join(repoRoot(t), ".claude", "hooks", "commit-gate.sh")
	project := t.TempDir()
	t.Setenv("CLAUDE_PROJECT_DIR", project)
	if err := os.WriteFile(filepath.Join(project, "msg.txt"), []byte("Açıklama\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bash := func(command string) string {
		b, err := json.Marshal(map[string]any{"tool_name": "Bash", "tool_input": map[string]string{"command": command}})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	cases := []struct {
		name    string
		input   string
		blocked bool
		reason  string // substring of the block message
	}{
		{"plain command", bash("ls -la"), false, ""},
		{"git log mentioning commit", bash("git log --grep commit"), false, ""},
		{"commit-tree is not a commit", bash("git commit-tree HEAD^{tree} -m x"), false, ""},
		{"Turkish inline message", bash(`git commit --dry-run -m "Türkçe mesaj"`), true, "non-ASCII"},
		{"git -C before commit", bash(`git -C sub commit -m "düzeltme"`), true, "non-ASCII"},
		{"global option before commit", bash(`git --no-pager commit -m "şablon"`), true, "non-ASCII"},
		{"commit inside sh -c", bash(`sh -c "git commit -m 'düzeltme'"`), true, "non-ASCII"},
		{"Turkish heredoc after git add", bash("git add . && git commit -F - <<'EOF'\nAçıklama\nEOF"), true, "non-ASCII"},
		{"Turkish message file", bash("git commit -F msg.txt"), true, "msg.txt"},
		{".env in the command", bash(`git add -f .env && git commit -m "add env"`), true, "names a .env file"},
		{".env.local in the command", bash(`git add .env.local && git commit -m "add env"`), true, "names a .env file"},
		{"--no-verify stops before the slow checks", bash(`git commit --no-verify -m "skip"`), true, "--no-verify skips"},
		{".env.example passes the .env check", bash(`git commit -m "docs: update .env.example"`), true, "docs-check"},
		{"input that is not JSON, with commit", "git commit -m x", true, "cannot read the hook input"},
		{"input that is not JSON, without commit", "ls -la", false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command("sh", script)
			cmd.Dir = project
			cmd.Stdin = strings.NewReader(c.input)
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			err := cmd.Run()
			var exitErr *exec.ExitError
			switch {
			case err == nil:
				if c.blocked {
					t.Fatalf("not blocked; want a block mentioning %q", c.reason)
				}
			case errors.As(err, &exitErr) && exitErr.ExitCode() == 2:
				if !c.blocked {
					t.Fatalf("blocked: %s", stderr.String())
				}
				if !strings.Contains(stderr.String(), c.reason) {
					t.Fatalf("blocked for another reason: %s(want %q)", stderr.String(), c.reason)
				}
			default:
				t.Fatalf("hook failed: %v: %s", err, stderr.String())
			}
		})
	}
}
