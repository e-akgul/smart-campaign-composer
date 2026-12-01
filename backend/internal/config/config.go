// Package config is the only place that reads environment variables.
//
// Every variable is declared once in the registry below, together with the
// services that read it. Reading an unregistered name, or a name that is not
// registered for the calling service, panics: configuration drift shows up as a
// test failure instead of a silently ignored setting. Policy tests compare the
// registry with compose.yaml and .env.example (R49d).
package config

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Service identifies a process (or the test suite) that reads configuration.
type Service string

// Services that read configuration.
const (
	API          Service = "api"
	Worker       Service = "worker"
	MigrateSeed  Service = "migrate-seed"
	MockProvider Service = "mock-provider"
	MockLLM      Service = "mock-llm"
	Tests        Service = "tests"
)

// GoServices lists the compose services that run Go binaries.
var GoServices = []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}

// Var describes one environment variable.
type Var struct {
	Name        string
	Default     string
	Secret      bool
	Services    []Service // readers; empty for compose-only variables
	ComposeOnly bool      // read by docker compose, not by Go code
	Description string
}

// TestOnly reports whether only the test suite reads the variable.
func (v Var) TestOnly() bool {
	return len(v.Services) == 1 && v.Services[0] == Tests
}

var registry = []Var{
	{Name: "LOG_LEVEL", Default: "info", Services: []Service{API, Worker, MigrateSeed, MockProvider, MockLLM}, Description: "Log level: debug, info, warn or error."},
	{Name: "LLM_PROVIDER", Default: "auto", Services: []Service{API}, Description: "auto (Claude when ANTHROPIC_API_KEY is set, otherwise the mock), mock, or claude."},
	{Name: "ANTHROPIC_API_KEY", Default: "", Secret: true, Services: []Service{API}, Description: "Claude API key; empty means the mock LLM is used."},
	{Name: "LLM_MODEL", Default: "claude-opus-5-5", Services: []Service{API}, Description: "Claude model id (R28c)."},
	{Name: "LLM_EFFORT", Default: "low", Services: []Service{API}, Description: "Effort sent with every LLM request: low, medium, high, xhigh or max."},
	{Name: "LLM_REFUSAL_FALLBACK", Default: "off", Services: []Service{API}, Description: "off: a refusal ends the step; on: a refused request is answered by a fallback model (beta field, never tried against the real API; turn on only with a key and make smoke-live)."},
	{Name: "MOCK_LLM_SCENARIO", Default: "ok", Services: []Service{MockLLM}, Description: "Default mock-llm scenario; a brief can pick another with [mock:<name>]."},
	{Name: "MOCK_LLM_CHUNK_DELAY_MS", Default: "80", Services: []Service{MockLLM}, Description: "Delay between the streamed chunks of mock-llm, in milliseconds."},
	{Name: "SMS_FOOTER", Default: "", Services: []Service{API}, Description: "Fixed SMS footer (e.g. an opt-out text); it counts toward the 160 limit (Y25)."},
	{Name: "PUBLIC_BASE_URL", Default: "http://127.0.0.1:8088", Services: []Service{API, Worker}, Description: "Base URL of the links in messages (the unsubscribe page, D15)."},
	{Name: "UNSUBSCRIBE_HMAC_KEY", Default: "demo-only-unsubscribe-key", Secret: true, Services: []Service{API, Worker}, Description: "Key of the unsubscribe link tokens: HMAC of the message id (D15)."},
	{Name: "SEND_RATE_PER_SECOND", Default: "90", Services: []Service{API, Worker}, Description: "Messages per second per channel the worker sends at most (D2, R15d); 1 to 100."},
	{Name: "LLM_RATE_PER_MINUTE", Default: "10", Services: []Service{API}, Description: "LLM generations (audience or content) one client may start per minute (R36g); 0: no limit."},
	{Name: "MOCK_PROVIDER_5XX_PERCENT", Default: "5", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with 503, in percent (R18f)."},
	{Name: "MOCK_PROVIDER_429_PERCENT", Default: "3", Services: []Service{MockProvider}, Description: "Share of requests the mock provider answers with an injected 429 and Retry-After, in percent (R18f)."},
	{Name: "MOCK_PROVIDER_TIMEOUT_PERCENT", Default: "1", Services: []Service{MockProvider}, Description: "Share of requests the mock provider accepts but answers too late, in percent (R18f)."},
	{Name: "MOCK_PROVIDER_LATENCY_MS", Default: "50-500", Services: []Service{MockProvider}, Description: "Response latency range of the mock provider in milliseconds, min-max (R18f)."},
	{Name: "MOCK_PROVIDER_RATE_LIMIT", Default: "100", Services: []Service{MockProvider}, Description: "The mock provider's own limit per channel in any 1 s window; above it it answers 429 (R18b)."},
	{Name: "MOCK_PROVIDER_SEED", Default: "20261128", Services: []Service{MockProvider}, Description: "Seed of the mock provider's deterministic fault decisions (R18c)."},
	{Name: "APP_DB_PASSWORD", Default: "demo-only-app-password", Secret: true, Services: []Service{API, Worker, MigrateSeed}, Description: "Password of the scc_app database role."},
	{Name: "MOCK_DB_PASSWORD", Default: "demo-only-mock-password", Secret: true, Services: []Service{MockProvider, MigrateSeed}, Description: "Password of the scc_mock database role."},
	{Name: "MIGRATOR_DB_PASSWORD", Default: "demo-only-migrator-password", Secret: true, Services: []Service{MigrateSeed}, Description: "Password of the scc_migrator admin role; Postgres applies it only when the volume is created."},
	{Name: "SEED_USERS", Default: "5000", Services: []Service{MigrateSeed}, Description: "Number of seed users."},
	{Name: "WEB_PORT", Default: "8088", ComposeOnly: true, Description: "Host port of the web UI, bound to 127.0.0.1."},
	{Name: "SCC_TEST_DATABASE_URL", Default: "", Secret: true, Services: []Service{Tests}, Description: "Admin URL of the test Postgres maintenance database."},
	{Name: "SCC_TEST_SANDBOX", Default: "", Services: []Service{Tests}, Description: "Set to 1 inside the offline test sandbox; database tests then fail instead of skipping."},
}

// Registry returns a copy of all registered variables.
func Registry() []Var {
	out := make([]Var, len(registry))
	for i, v := range registry {
		v.Services = slices.Clone(v.Services)
		out[i] = v
	}
	return out
}

// Env reads registered variables on behalf of one service.
type Env struct {
	service Service
	lookup  func(string) (string, bool)
}

// For returns an Env that reads the process environment for service s.
func For(s Service) Env {
	return Env{service: s, lookup: os.LookupEnv}
}

// ForLookup returns an Env backed by a custom lookup function (for tests).
func ForLookup(s Service, lookup func(string) (string, bool)) Env {
	return Env{service: s, lookup: lookup}
}

// String returns the trimmed value of name, or its registered default when the
// variable is unset or blank.
func (e Env) String(name string) string {
	v := e.mustVar(name)
	if val, ok := e.lookup(name); ok {
		if trimmed := strings.TrimSpace(val); trimmed != "" {
			return trimmed
		}
	}
	return v.Default
}

// Int returns the value of name parsed as a decimal integer.
func (e Env) Int(name string) (int, error) {
	raw := e.String(name)
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", name, raw)
	}
	return n, nil
}

func (e Env) mustVar(name string) Var {
	for _, v := range registry {
		if v.Name != name {
			continue
		}
		if !slices.Contains(v.Services, e.service) {
			panic(fmt.Sprintf("config: %s is not registered for service %q", name, e.service))
		}
		return v
	}
	panic(fmt.Sprintf("config: %s is not a registered environment variable", name))
}
