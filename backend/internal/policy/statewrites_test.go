package policy_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// statusWrite finds an UPDATE of campaigns or messages that assigns status a
// SQL value ($n or a literal), also when the statement is split over
// concatenated string literals. Go assignments (s.Status = x) do not match.
var statusWrite = regexp.MustCompile(`(?is)\bUPDATE\s+(campaigns|messages)\b[^;]{0,800}?\bstatus\s*=\s*(\$\d|')`)

// D8, CLAUDE.md invariants: campaign and message statuses change only
// through the state machines, which live in internal/campaign (campaigns)
// and internal/dispatch (messages). An UPDATE that sets status anywhere else
// bypasses the transition table.
func TestStatusWritesOnlyInStateMachines(t *testing.T) {
	root := repoRoot(t)
	allowed := []string{
		filepath.Join("backend", "internal", "campaign") + string(filepath.Separator),
		filepath.Join("backend", "internal", "dispatch") + string(filepath.Separator),
	}
	found := 0
	err := filepath.WalkDir(filepath.Join(root, "backend"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !statusWrite.Match(raw) {
			return nil
		}
		for _, a := range allowed {
			if strings.HasPrefix(rel, a) {
				found++
				return nil
			}
		}
		t.Errorf("%s updates a campaign or message status outside the state machines", rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if found == 0 {
		t.Fatal("no status write found in the state machines; the pattern no longer matches the code")
	}
}
