package config

import (
	"slices"
	"strings"
	"testing"
)

func lookupFrom(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) {
		v, ok := m[k]
		return v, ok
	}
}

func TestRegistryIsWellFormed(t *testing.T) {
	seen := map[string]bool{}
	for _, v := range Registry() {
		if seen[v.Name] {
			t.Errorf("%s registered twice", v.Name)
		}
		seen[v.Name] = true
		if strings.ContainsFunc(v.Name, func(r rune) bool { return r >= 'a' && r <= 'z' }) {
			t.Errorf("%s: names are upper case", v.Name)
		}
		if v.ComposeOnly == (len(v.Services) > 0) {
			t.Errorf("%s: a variable is either compose-only or read by services", v.Name)
		}
		if v.Description == "" {
			t.Errorf("%s: missing description", v.Name)
		}
		if v.Secret && v.Default != "" && !strings.HasPrefix(v.Default, "demo-only-") {
			t.Errorf("%s: secret defaults must be empty or start with demo-only-", v.Name)
		}
		for _, s := range v.Services {
			if s != Tests && !slices.Contains(GoServices, s) {
				t.Errorf("%s: unknown service %q", v.Name, s)
			}
		}
	}
}

func TestStringReturnsTrimmedValueOrDefault(t *testing.T) {
	env := ForLookup(API, lookupFrom(map[string]string{"LOG_LEVEL": "  debug ", "LLM_PROVIDER": "   "}))
	if got := env.String("LOG_LEVEL"); got != "debug" {
		t.Errorf("LOG_LEVEL = %q, want debug", got)
	}
	if got := env.String("LLM_PROVIDER"); got != "auto" {
		t.Errorf("blank LLM_PROVIDER = %q, want the default auto", got)
	}
	if got := env.String("ANTHROPIC_API_KEY"); got != "" {
		t.Errorf("unset key = %q, want empty", got)
	}
}

func TestIntRejectsNonNumbers(t *testing.T) {
	env := ForLookup(MigrateSeed, lookupFrom(map[string]string{"SEED_USERS": "many"}))
	if _, err := env.Int("SEED_USERS"); err == nil {
		t.Fatal("want an error for a non-numeric SEED_USERS")
	}
	env = ForLookup(MigrateSeed, lookupFrom(nil))
	if n, err := env.Int("SEED_USERS"); err != nil || n != 5000 {
		t.Fatalf("default SEED_USERS = %d, %v; want 5000", n, err)
	}
}

func TestUnregisteredOrForeignReadsPanic(t *testing.T) {
	cases := []struct {
		name    string
		service Service
		key     string
	}{
		{"unregistered name", API, "HOME"},
		{"secret of another service", Worker, "ANTHROPIC_API_KEY"},
		{"compose-only variable", API, "WEB_PORT"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("reading %s as %s did not panic", c.key, c.service)
				}
			}()
			ForLookup(c.service, lookupFrom(nil)).String(c.key)
		})
	}
}

// D20 (phase 5 revision): the server-side refusal fallback is a beta field
// that was never tried against the real API; if the API refused it, every
// LLM call would fail. It is off unless someone with a key turns it on.
func TestRefusalFallbackIsOffByDefault(t *testing.T) {
	for _, v := range Registry() {
		if v.Name == "LLM_REFUSAL_FALLBACK" {
			if v.Default != "off" {
				t.Fatalf("LLM_REFUSAL_FALLBACK defaults to %q, want off", v.Default)
			}
			return
		}
	}
	t.Fatal("LLM_REFUSAL_FALLBACK is not registered")
}
