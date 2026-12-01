package logx

import (
	"bytes"
	"encoding/json"
	"log/slog"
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

// R36e: phone numbers and e-mail addresses are masked by key, also inside a
// group, and credential keys are redacted; other keys stay readable.
func TestPersonalDataIsMasked(t *testing.T) {
	var buf bytes.Buffer
	log, err := New(&buf, "info", "test")
	if err != nil {
		t.Fatal(err)
	}
	// Seed-style fictional values (+90 500 0xx, example.com).
	log.Info("send",
		"recipient", "+905000123456",
		"email", "ayse.yilmaz@example.com",
		"user_phone_e164", "+905000654321",
		slog.Group("recipient_contact", "address", "deniz.kaya@example.org"),
		slog.Group("request", "path", "/api/campaigns"),
		"campaign_id", "c-1",
		"idempotency_key", "idem-1",
		"hmac_key", "unsubscribe-signing-value",
	)

	out := buf.String()
	for _, raw := range []string{"+905000123456", "ayse.yilmaz", "+905000654321", "deniz.kaya", "unsubscribe-signing-value"} {
		if strings.Contains(out, raw) {
			t.Errorf("log leaked %q: %s", raw, out)
		}
	}
	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("log is not JSON: %v", err)
	}
	contact, _ := rec["recipient_contact"].(map[string]any)
	request, _ := rec["request"].(map[string]any)
	for key, want := range map[string]any{
		"recipient":       "+**********56",
		"email":           "a***@example.com",
		"user_phone_e164": "+**********21",
		"campaign_id":     "c-1",
		"idempotency_key": "idem-1",
		"hmac_key":        Redacted,
	} {
		if rec[key] != want {
			t.Errorf("%s = %v, want %v", key, rec[key], want)
		}
	}
	if contact["address"] != "d***@example.org" {
		t.Errorf("recipient_contact.address = %v, want d***@example.org (a group named after personal data)", contact["address"])
	}
	if request["path"] != "/api/campaigns" {
		t.Errorf("request.path = %v; other groups must stay readable", request["path"])
	}
}

func TestMaskPersonal(t *testing.T) {
	for in, want := range map[string]string{
		"ayse@example.com":   "a***@example.com",
		"şule@example.com":   "ş***@example.com", // first rune, not first byte
		"+90 500 012 34 56":  "+** *** *** ** 56",
		"0500 012 34 56":     "**** *** ** 56",
		"12":                 Redacted,
		"Ayşe Yılmaz":        Redacted,
		"@example.com":       Redacted,
		"+905000123456 (ev)": Redacted,
	} {
		if got := MaskPersonal(in); got != want {
			t.Errorf("MaskPersonal(%q) = %q, want %q", in, got, want)
		}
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

// Review A #17: a panic value is free text that may carry anything; only a
// runtime error's own message (which holds no data) is logged, otherwise the
// value's type.
func TestPanicValue(t *testing.T) {
	var m map[string]int
	var runtimeErr any
	func() {
		defer func() { runtimeErr = recover() }()
		m["x"] = 1
	}()
	if got := PanicValue(runtimeErr); !strings.Contains(got, "nil map") {
		t.Fatalf("runtime error %q", got)
	}
	addr := "ada" + "@" + "example.com"
	if got := PanicValue("cannot send to " + addr); strings.Contains(got, addr) || got != "string" {
		t.Fatalf("text value %q", got)
	}
}
