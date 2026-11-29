package logx

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestSecretsAreRedacted(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(&buf, "info", "test")
	if err != nil {
		t.Fatal(err)
	}
	fakeKey := "sk-" + strings.Repeat("x", 24) // built at runtime, never a literal key
	log.Info("event",
		"anthropic_api_key", fakeKey,
		"anthropic_api_key_set", true,
		"db_password", "hunter2hunter2",
		"Authorization", "Bearer abc",
		"lease_token", "t-1",
		"provider", "mock",
	)

	out := buf.String()
	for _, secret := range []string{fakeKey, "hunter2hunter2", "Bearer abc"} {
		if strings.Contains(out, secret) {
			t.Errorf("log leaked %q: %s", secret, out)
		}
	}
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log is not JSON: %v", err)
	}
	if rec["anthropic_api_key_set"] != true {
		t.Errorf("boolean flags must survive redaction, got %v", rec["anthropic_api_key_set"])
	}
	if rec["provider"] != "mock" || rec["service"] != "test" {
		t.Errorf("ordinary attributes changed: %v", rec)
	}
	if rec["anthropic_api_key"] != Redacted || rec["lease_token"] != Redacted {
		t.Errorf("sensitive attributes not redacted: %v", rec)
	}
}

func TestParseLevel(t *testing.T) {
	for _, ok := range []string{"debug", "INFO", "", "warn", "error"} {
		if _, err := ParseLevel(ok); err != nil {
			t.Errorf("ParseLevel(%q): %v", ok, err)
		}
	}
	if _, err := ParseLevel("verbose"); err == nil {
		t.Error("ParseLevel(verbose) must fail")
	}
}
