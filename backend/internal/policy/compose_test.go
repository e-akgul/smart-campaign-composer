package policy_test

import (
	"slices"
	"strings"
	"testing"
)

// D16 and the Phase 3 conditions, machine-checked on compose.yaml.
func TestComposeRules(t *testing.T) {
	c := loadCompose(t, "compose.yaml")

	for name, svc := range c.Services {
		for _, key := range []string{"platform", "env_file", "privileged"} {
			if _, ok := svc[key]; ok {
				t.Errorf("%s: %s is not allowed", name, key)
			}
		}
		_, built := svc["build"]
		image, hasImage := svc["image"].(string)
		if built && hasImage {
			t.Errorf("%s: built services must not set image (compose names them)", name)
		}
		if hasImage && !strings.Contains(image, "@sha256:") {
			t.Errorf("%s: image %s is not pinned by digest", name, image)
		}

		ports, _ := svc["ports"].([]any)
		if len(ports) > 0 && name != "web" {
			t.Errorf("%s publishes ports; only web may (D16)", name)
		}
		for _, p := range ports {
			if s, _ := p.(string); !strings.HasPrefix(s, "127.0.0.1:") {
				t.Errorf("%s: port %v is not bound to 127.0.0.1", name, p)
			}
		}

		if name == "migrate-seed" {
			if svc["restart"] != "no" {
				t.Error("migrate-seed must have restart: \"no\"")
			}
			continue
		}
		hc, _ := svc["healthcheck"].(map[string]any)
		test, _ := hc["test"].([]any)
		if len(test) == 0 || test[0] != "CMD" {
			t.Errorf("%s: healthcheck must be exec form [\"CMD\", ...], got %v", name, test)
		}
	}

	if _, ok := c.Services["web"]["ports"]; !ok {
		t.Error("web must publish its port")
	}

	for name, svc := range c.Services {
		deps, _ := svc["depends_on"].(map[string]any)
		for dep, v := range deps {
			cond, _ := v.(map[string]any)["condition"].(string)
			want := "service_healthy"
			if dep == "migrate-seed" {
				want = "service_completed_successfully"
			}
			if cond != want {
				t.Errorf("%s depends on %s with %q, want %q", name, dep, cond, want)
			}
		}
	}

	if c.Networks["core"]["internal"] != true {
		t.Error("network core must be internal")
	}
	var onEdge []string
	for name, svc := range c.Services {
		nets, _ := svc["networks"].([]any)
		for _, n := range nets {
			if n == "edge" {
				onEdge = append(onEdge, name)
			}
		}
	}
	slices.Sort(onEdge)
	if !slices.Equal(onEdge, []string{"api", "web"}) {
		t.Errorf("services on edge = %v, want [api web]", onEdge)
	}
}

func TestDockerfileRules(t *testing.T) {
	for file, user := range map[string]string{"backend/Dockerfile": "USER 65532:65532", "web/Dockerfile": "USER 101:101", "web/e2e/Dockerfile": "USER pwuser"} {
		text := readFile(t, file)
		for _, m := range dockerArg.FindAllStringSubmatch(text, -1) {
			if strings.HasSuffix(m[1], "_IMAGE") && !strings.Contains(m[2], "@sha256:") {
				t.Errorf("%s: %s=%s is not pinned by digest", file, m[1], m[2])
			}
		}
		for _, line := range strings.Split(text, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "FROM" {
				ref := fields[1]
				if strings.HasPrefix(ref, "--platform") && len(fields) >= 3 {
					ref = fields[2]
				}
				if !strings.HasPrefix(ref, "${") && !strings.Contains(text, "AS "+ref+"\n") {
					t.Errorf("%s: FROM %s must use a pinned ARG or an earlier stage", file, ref)
				}
			}
			if len(fields) >= 2 && (fields[0] == "ENTRYPOINT" || fields[0] == "CMD") && !strings.HasPrefix(fields[1], "[") {
				t.Errorf("%s: %s must use exec form", file, line)
			}
		}
		if !strings.Contains(text, user) {
			t.Errorf("%s: runtime image must run as %s", file, strings.TrimPrefix(user, "USER "))
		}
	}
}

// The Makefile runs go-tidy and web-lock with the same pinned images.
func TestMakefilePinsMatchDockerfiles(t *testing.T) {
	makeVars := map[string]string{}
	for _, m := range makeVar.FindAllStringSubmatch(readFile(t, "Makefile"), -1) {
		makeVars[m[1]] = m[2]
	}
	for file, name := range map[string]string{"backend/Dockerfile": "GO_IMAGE", "web/Dockerfile": "NODE_IMAGE"} {
		var arg string
		for _, m := range dockerArg.FindAllStringSubmatch(readFile(t, file), -1) {
			if m[1] == name {
				arg = m[2]
			}
		}
		if arg == "" || makeVars[name] != arg {
			t.Errorf("%s: Makefile %q != Dockerfile %q", name, makeVars[name], arg)
		}
	}
}
