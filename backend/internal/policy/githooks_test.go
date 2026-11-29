package policy_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var imageLine = regexp.MustCompile(`(?m)^image=(\S+)$`)

// D18: the pre-commit hook and the full scan use the same gitleaks image,
// pinned by its multi-arch index digest; actionlint is pinned too.
func TestScannerImagesArePinned(t *testing.T) {
	var images []string
	for _, f := range []string{".githooks/pre-commit", "scripts/secrets-scan.sh"} {
		m := imageLine.FindStringSubmatch(readFile(t, f))
		if m == nil {
			t.Fatalf("%s: no image= line", f)
		}
		if !strings.HasPrefix(m[1], "ghcr.io/gitleaks/gitleaks:v") || !strings.Contains(m[1], "@sha256:") {
			t.Errorf("%s: gitleaks image %s is not pinned by version and digest", f, m[1])
		}
		images = append(images, m[1])
	}
	if images[0] != images[1] {
		t.Errorf("pre-commit uses %s, secrets-scan uses %s", images[0], images[1])
	}
	makeVars := map[string]string{}
	for _, m := range makeVar.FindAllStringSubmatch(readFile(t, "Makefile"), -1) {
		makeVars[m[1]] = m[2]
	}
	if v := makeVars["ACTIONLINT_IMAGE"]; !strings.Contains(v, "@sha256:") {
		t.Errorf("ACTIONLINT_IMAGE %q is not pinned by digest", v)
	}
}

// git skips a hook file that is not executable, without a warning.
func TestPreCommitHookIsExecutable(t *testing.T) {
	info, err := os.Stat(filepath.Join(repoRoot(t), ".githooks", "pre-commit"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o111 == 0 {
		t.Errorf(".githooks/pre-commit has mode %v; git would skip it", info.Mode().Perm())
	}
}

// The hook fails closed: without Docker the scan cannot run, so the commit
// is refused. PATH is limited to the system directories, where no docker
// binary lives (and the test sandbox has none at all).
func TestPreCommitHookFailsClosedWithoutDocker(t *testing.T) {
	hook := filepath.Join(repoRoot(t), ".githooks", "pre-commit")
	repo := t.TempDir()
	t.Setenv("PATH", "/usr/bin:/bin")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	git("init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "notes.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "notes.md")

	cmd := exec.Command("sh", hook)
	cmd.Dir = repo
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("hook passed without Docker: %s", out)
	}
	if !strings.Contains(string(out), "commit refused") {
		t.Fatalf("hook failed without the refusal message: %s", out)
	}
}
