package policy_test

import (
	"strings"
	"testing"

	"scc/internal/config"
)

// R49d: .env.example lists exactly the variables a user can set; they are the
// variables compose interpolates, which are exactly the registry's
// user-facing variables. Each Go service receives exactly the variables
// registered for it (D16: per-service secrets).
func TestEnvParity(t *testing.T) {
	registry := config.Registry()
	example := dotenvKeys(t, ".env.example")
	composeText := readFile(t, "compose.yaml")

	userFacing := set()
	defaults := map[string]string{}
	for _, v := range registry {
		if v.TestOnly() {
			continue
		}
		userFacing[v.Name] = true
		defaults[v.Name] = v.Default
	}

	t.Run(".env.example matches the registry", func(t *testing.T) {
		missing, extra := sameKeys(example, userFacing)
		if len(missing)+len(extra) > 0 {
			t.Errorf("missing %v, unknown %v", missing, extra)
		}
		for k, v := range example {
			if v != "" {
				t.Errorf("%s has a value in .env.example; placeholders only (R28a)", k)
			}
		}
	})

	t.Run("compose interpolates exactly those variables with registry defaults", func(t *testing.T) {
		for _, raw := range anyDollar.FindAllString(composeText, -1) {
			if !interpolation.MatchString(raw) || strings.Contains(raw, ":?") || (!strings.Contains(raw, ":-") && raw != "") {
				t.Errorf("use only the ${NAME:-default} form, found %s", raw)
			}
		}
		seen := map[string]bool{}
		for _, m := range interpolation.FindAllStringSubmatch(composeText, -1) {
			name, def := m[1], m[2]
			seen[name] = true
			if want, ok := defaults[name]; !ok {
				t.Errorf("compose interpolates unregistered %s", name)
			} else if def != want {
				t.Errorf("%s: compose default %q, registry default %q", name, def, want)
			}
		}
		missing, extra := sameKeys(seen, userFacing)
		if len(missing)+len(extra) > 0 {
			t.Errorf("not interpolated %v, unknown %v", missing, extra)
		}
	})

	t.Run("each Go service gets exactly its registered variables", func(t *testing.T) {
		c := loadCompose(t, "compose.yaml")
		for _, svc := range config.GoServices {
			want := set()
			for _, v := range registry {
				for _, s := range v.Services {
					if s == svc {
						want[v.Name] = true
					}
				}
			}
			missing, extra := sameKeys(envKeys(c.Services[string(svc)]), want)
			if len(missing)+len(extra) > 0 {
				t.Errorf("%s: missing %v, unexpected %v", svc, missing, extra)
			}
		}
		allowed := set("POSTGRES_USER", "POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_INITDB_ARGS")
		for k := range envKeys(c.Services["postgres"]) {
			if !allowed[k] {
				t.Errorf("postgres: unexpected variable %s", k)
			}
		}
		if len(envKeys(c.Services["web"])) != 0 {
			t.Error("web must not receive environment variables")
		}
	})

	t.Run("the test project is hermetic", func(t *testing.T) {
		text := readFile(t, "compose.test.yaml")
		if strings.Contains(text, "${") || strings.Contains(text, "ANTHROPIC_API_KEY") {
			t.Error("compose.test.yaml must not interpolate variables or mention ANTHROPIC_API_KEY")
		}
		c := loadCompose(t, "compose.test.yaml")
		env := envKeys(c.Services["backend-test"])
		for _, v := range registry {
			if v.TestOnly() {
				if _, ok := env[v.Name]; !ok {
					t.Errorf("backend-test lacks %s", v.Name)
				}
			}
		}
	})
}
