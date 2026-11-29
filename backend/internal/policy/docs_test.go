package policy_test

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"scc/internal/devtools/docscheck"
	"scc/internal/devtools/scrub"
	"scc/internal/testdb"
)

// R49b: every `make <target>` in the docs exists.
func TestDocsMentionOnlyExistingMakeTargets(t *testing.T) {
	problems, err := docscheck.Check(repoRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		t.Error(p)
	}
}

// R50d: the committed AI session exports are clean.
func TestAISessionsAreClean(t *testing.T) {
	findings, err := scrub.ScanPaths([]string{filepath.Join(repoRoot(t), "ai-sessions")})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range findings {
		t.Error(f)
	}
}

// R27b: inside the test sandbox nothing can reach the internet, Anthropic
// included. Outside the sandbox this test is skipped.
func TestSandboxHasNoEgress(t *testing.T) {
	if !testdb.Sandbox() {
		t.Skip("only meaningful inside the offline test sandbox (make test)")
	}
	for _, addr := range []string{"api.anthropic.com:443", "1.1.1.1:443"} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
		cancel()
		if err == nil {
			conn.Close()
			t.Errorf("connected to %s from the sandbox", addr)
		}
	}
}

// The test image never contains a real .env (Dockerfile ignore allow-list).
func TestSandboxHasNoDotEnv(t *testing.T) {
	if !testdb.Sandbox() {
		t.Skip("a developer machine may have a .env")
	}
	if _, err := os.Stat(filepath.Join(repoRoot(t), ".env")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf(".env is present in the test image: %v", err)
	}
}
