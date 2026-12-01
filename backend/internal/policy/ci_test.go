package policy_test

import (
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type workflow struct {
	On          map[string]any `yaml:"on"`
	Permissions map[string]any `yaml:"permissions"`
	Jobs        map[string]struct {
		RunsOn string `yaml:"runs-on"`
		Steps  []struct {
			Uses string            `yaml:"uses"`
			Run  string            `yaml:"run"`
			With map[string]any    `yaml:"with"`
			Env  map[string]string `yaml:"env"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

var pinnedAction = regexp.MustCompile(`^\s*-?\s*uses:\s*[\w.-]+/[\w.-]+@[0-9a-f]{40} # v\d+\.\d+\.\d+\s*$`)

// R55, D18, D26, D27: CI runs lint, make test, the compose smoke test, the
// chaos steps, the browser test and the secret scan on every push and pull request, with pinned actions, a read-only token
// and no secrets.
func TestCIWorkflow(t *testing.T) {
	text := readFile(t, ".github/workflows/ci.yml")
	var w workflow
	if err := yaml.Unmarshal([]byte(text), &w); err != nil {
		t.Fatal(err)
	}

	for _, event := range []string{"push", "pull_request"} {
		if _, ok := w.On[event]; !ok {
			t.Errorf("workflow does not run on %s", event)
		}
	}
	if len(w.Permissions) != 1 || w.Permissions["contents"] != "read" {
		t.Errorf("permissions = %v, want only contents: read", w.Permissions)
	}
	for _, forbidden := range []string{"secrets.", "pull_request_target", "ANTHROPIC_API_KEY"} {
		if strings.Contains(text, forbidden) {
			t.Errorf("workflow mentions %s; CI must run without secrets", forbidden)
		}
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.Contains(line, "uses:") && !pinnedAction.MatchString(line) {
			t.Errorf("action not pinned to a full commit SHA with a version comment: %s", strings.TrimSpace(line))
		}
	}

	want := map[string][]string{
		"lint":    {"make lint"},
		"test":    {"make test"},
		"smoke":   {"make up", "make smoke", "make api-smoke", "make smoke-live"},
		"chaos":   {"make up", "make chaos"},
		"e2e":     {"make up", "make e2e"},
		"images":  {"make image-scan"},
		"secrets": {"make secrets-scan"},
	}
	for name, runs := range want {
		job, ok := w.Jobs[name]
		if !ok {
			t.Errorf("job %s is missing", name)
			continue
		}
		if job.RunsOn == "" || strings.HasSuffix(job.RunsOn, "-latest") {
			t.Errorf("job %s runs on %q; pin a runner version", name, job.RunsOn)
		}
		var commands []string
		for _, s := range job.Steps {
			if s.Uses != "" && strings.HasPrefix(s.Uses, "actions/checkout@") && s.With["persist-credentials"] != false {
				t.Errorf("job %s: checkout must set persist-credentials: false", name)
			}
			if s.Run != "" {
				commands = append(commands, strings.TrimSpace(s.Run))
			}
		}
		// The expected commands appear in this order.
		next := 0
		for _, c := range commands {
			if next < len(runs) && c == runs[next] {
				next++
			}
		}
		if next != len(runs) {
			t.Errorf("job %s runs %v, want %v in this order", name, commands, runs)
		}
	}
	// R28f: smoke-live runs against the mock in CI (no key there).
	dry := false
	for _, st := range w.Jobs["smoke"].Steps {
		if strings.TrimSpace(st.Run) == "make smoke-live" && st.Env["SMOKE_LIVE_DRY_RUN"] == "1" {
			dry = true
		}
	}
	if !dry {
		t.Error("the smoke job does not run make smoke-live with SMOKE_LIVE_DRY_RUN=1")
	}
	// R57, D27: a failed browser run keeps its trace.
	upload := false
	for _, st := range w.Jobs["e2e"].Steps {
		if strings.HasPrefix(st.Uses, "actions/upload-artifact@") && st.With["path"] == "e2e-artifacts" {
			upload = true
		}
	}
	if !upload {
		t.Error("the e2e job does not upload e2e-artifacts")
	}
	if depth := w.Jobs["secrets"].Steps[0].With["fetch-depth"]; depth != 0 {
		t.Errorf("secret scan checks out fetch-depth %v, want 0 (the whole history)", depth)
	}
}
