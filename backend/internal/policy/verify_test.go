package policy_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestVerifyScript runs scripts/verify.sh (the /verify skill) with stub make
// and docker commands, so the step order, the stop at the first failure and
// the NONE result are checked without Docker.
func TestVerifyScript(t *testing.T) {
	script := readFile(t, "scripts/verify.sh")
	healthy := strings.Join([]string{
		"postgres|running|healthy|0", "mock-llm|running|healthy|0", "mock-provider|running|healthy|0",
		"api|running|healthy|0", "worker|running|healthy|0", "web|running|healthy|0", "migrate-seed|exited||0",
	}, "\n") + "\n"
	all := func(lint, test, stack, api, e2e string) map[string]string {
		return map[string]string{"lint": lint, "test": test, "stack": stack, "api-smoke": api, "e2e": e2e}
	}

	cases := []struct {
		name     string
		failMake string // make target the stub fails
		services string // what `docker compose ps` prints
		apiSmoke bool   // scripts/api-smoke.sh exists
		e2e      string // scripts/e2e.sh: "" absent, "pass", "fail"
		exit     int
		results  map[string]string
		ran      string // make targets called, in order
		detail   string // expected in the summary
	}{
		{"all pass, no API smoke test yet", "", healthy, false, "", 0, all("PASS", "PASS", "PASS", "NONE", "NONE"), "lint test up", "6/6 healthy, migrate-seed exit 0, smoke 12/12"},
		{"API smoke test and browser test present", "", healthy, true, "pass", 0, all("PASS", "PASS", "PASS", "PASS", "PASS"), "lint test up", "no scripts"},
		{"API smoke test without the browser test", "", healthy, true, "", 0, all("PASS", "PASS", "PASS", "PASS", "NONE"), "lint test up", "no scripts/e2e.sh yet"},
		{"the browser test fails", "", healthy, true, "fail", 1, all("PASS", "PASS", "PASS", "PASS", "FAIL"), "lint test up", "log: .cache/verify/e2e.log"},
		{"lint fails: nothing else runs", "lint", healthy, false, "", 1, all("FAIL", "SKIPPED", "SKIPPED", "SKIPPED", "SKIPPED"), "lint", "not run: lint failed"},
		{"test fails", "test", healthy, false, "", 1, all("PASS", "FAIL", "SKIPPED", "SKIPPED", "SKIPPED"), "lint test", "not run: test failed"},
		{"an unhealthy service stops the run", "", strings.Replace(healthy, "api|running|healthy", "api|running|unhealthy", 1), false, "", 1, all("PASS", "PASS", "FAIL", "SKIPPED", "SKIPPED"), "lint test up", "not ready: api:running/unhealthy"},
		{"migrate-seed failed", "", strings.Replace(healthy, "migrate-seed|exited||0", "migrate-seed|exited||1", 1), false, "", 1, all("PASS", "PASS", "FAIL", "SKIPPED", "SKIPPED"), "lint test up", "migrate-seed:exited/exit-1"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(rel, content string, mode os.FileMode) {
				t.Helper()
				p := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(content), mode); err != nil {
					t.Fatal(err)
				}
			}
			write("scripts/verify.sh", script, 0o755)
			write("scripts/smoke.sh", "for i in 1 2 3 4 5 6 7 8 9 10 11 12; do echo \"ok   check $i\"; done\n", 0o644)
			if c.apiSmoke {
				write("scripts/api-smoke.sh", "echo 'sample brief: campaign sent'\n", 0o644)
			}
			switch c.e2e {
			case "pass":
				write("scripts/e2e.sh", "echo 'e2e: passed'\n", 0o644)
			case "fail":
				write("scripts/e2e.sh", "echo 'e2e: FAILED'; exit 1\n", 0o644)
			}
			write("services.txt", c.services, 0o644)
			write("bin/make", `#!/bin/sh
echo "$1" >>"$VERIFY_TEST_ROOT/calls.txt"
if [ "$1" = "$VERIFY_TEST_FAIL" ]; then echo "simulated $1 failure: boom"; exit 2; fi
echo "make $1 ok"
`, 0o755)
			write("bin/docker", `#!/bin/sh
case " $* " in
*" ps "*) cat "$VERIFY_TEST_ROOT/services.txt" ;;
*) echo "docker $*" ;;
esac
`, 0o755)
			t.Setenv("PATH", filepath.Join(root, "bin")+":/usr/bin:/bin")
			t.Setenv("VERIFY_TEST_ROOT", root)
			t.Setenv("VERIFY_TEST_FAIL", c.failMake)

			cmd := exec.Command("sh", filepath.Join(root, "scripts", "verify.sh"))
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			code := 0
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				code = exitErr.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != c.exit {
				t.Fatalf("exit %d, want %d:\n%s", code, c.exit, out)
			}

			summary, err := os.ReadFile(filepath.Join(root, ".cache", "verify", "summary.txt"))
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, line := range strings.Split(string(summary), "\n")[1:] {
				if f := strings.Fields(line); len(f) >= 2 {
					got[f[0]] = f[1]
				}
			}
			for step, want := range c.results {
				if got[step] != want {
					t.Errorf("%s = %q, want %q\n%s", step, got[step], want, summary)
				}
			}
			if c.detail != "no scripts" && !strings.Contains(string(summary), c.detail) {
				t.Errorf("summary lacks %q:\n%s", c.detail, summary)
			}
			calls, _ := os.ReadFile(filepath.Join(root, "calls.txt"))
			if ran := strings.Join(strings.Fields(string(calls)), " "); ran != c.ran {
				t.Errorf("make ran %q, want %q", ran, c.ran)
			}
			errText, err := os.ReadFile(filepath.Join(root, ".cache", "verify", "error.txt"))
			switch {
			case c.exit == 0 && err == nil:
				t.Errorf("error.txt written for a passing run")
			case c.failMake != "" && !strings.Contains(string(errText), "simulated "+c.failMake+" failure"):
				t.Errorf("error.txt does not show the failing step's output:\n%s", errText)
			case c.e2e == "fail" && !strings.Contains(string(errText), "e2e: FAILED"):
				t.Errorf("error.txt does not show the browser test's output:\n%s", errText)
			}
		})
	}
}
