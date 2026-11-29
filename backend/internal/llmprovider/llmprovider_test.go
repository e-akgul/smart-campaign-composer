package llmprovider

import (
	"errors"
	"strings"
	"testing"
)

func TestResolve(t *testing.T) {
	key := "sk-" + strings.Repeat("k", 20) // fake, built at runtime
	cases := []struct {
		mode, key  string
		want       Provider
		wantReason string
		wantErr    bool
	}{
		{mode: "", key: "", want: Mock, wantReason: ReasonNoAPIKey},
		{mode: "auto", key: "   ", want: Mock, wantReason: ReasonNoAPIKey},
		{mode: "auto", key: key, want: Claude, wantReason: ReasonAPIKeyPresent},
		{mode: "mock", key: key, want: Mock, wantReason: ReasonForcedMock},
		{mode: " mock ", key: "", want: Mock, wantReason: ReasonForcedMock},
		{mode: "claude", key: key, want: Claude, wantReason: ReasonForcedClaude},
		{mode: "claude", key: "", wantErr: true},
		{mode: "openai", key: key, wantErr: true},
	}
	for _, c := range cases {
		got, err := Resolve(c.mode, c.key)
		if c.wantErr {
			if err == nil {
				t.Errorf("Resolve(%q): want an error", c.mode)
			}
			if err != nil && strings.Contains(err.Error(), key) {
				t.Errorf("error leaks the key: %v", err)
			}
			continue
		}
		if err != nil {
			t.Errorf("Resolve(%q): %v", c.mode, err)
			continue
		}
		if got.Provider != c.want || got.Reason != c.wantReason {
			t.Errorf("Resolve(%q, keySet=%v) = %+v, want %s/%s", c.mode, c.key != "", got, c.want, c.wantReason)
		}
	}
}

func TestClaudeWithoutKeyIsExplicit(t *testing.T) {
	if _, err := Resolve("claude", ""); !errors.Is(err, ErrClaudeWithoutKey) {
		t.Fatalf("got %v, want ErrClaudeWithoutKey", err)
	}
}
