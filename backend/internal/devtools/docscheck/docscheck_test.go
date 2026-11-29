package docscheck

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo creates the required documents and a Makefile with up, test and lint.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "Makefile", "VAR := x ## not a target\nup: ## start\n\techo up\ntest:\n\techo test\nlint:\n\techo lint\n.PHONY: up test lint\n")
	for _, f := range requiredDocs {
		write(t, root, f, "# "+f+"\n")
	}
	write(t, root, "docs/.keep.md", "")
	write(t, root, ".claude/.keep.md", "")
	return root
}

func TestCheckFindsMissingTargets(t *testing.T) {
	root := repo(t)
	write(t, root, "README.md", "Run `make up` and `make test`, then `make deploy`.\nMake sure prose is ignored.\nChained: `make lint ghost` and `docker compose up && make test TEST_PROJECT=x`.\n")
	write(t, root, "docs/a.md", "```bash\nmake up\n$ make logs SERVICE=api\nmake up && make phantom # comment\nmake test > out.log\n```\n")
	write(t, root, ".claude/skills/x/SKILL.md", "Use `make test`.\n")
	write(t, root, "docs/requirements.md", "Planned: `make e2e`.\n") // excluded

	problems, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range problems {
		got = append(got, p.Target)
	}
	slices.Sort(got)
	if want := []string{"deploy", "ghost", "logs", "phantom"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCheckFailsWhenARequiredDocumentIsMissing(t *testing.T) {
	root := repo(t)
	if err := os.Remove(filepath.Join(root, "DECISIONS.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := Check(root); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v, want a missing-document error", err)
	}
}

func TestMakeTargets(t *testing.T) {
	for code, want := range map[string][]string{
		"make lint test":                        {"lint", "test"},
		"make test TEST_PROJECT=scc-clean-test": {"test"},
		"make -C web lint":                      {"lint"},
		"cd x && make up; make smoke | tee log": {"up", "smoke"},
		"make logs SERVICE=api # follow":        {"logs"},
		"make <hedef>":                          nil,
		"make":                                  nil,
		"docker compose up":                     nil,
	} {
		if got := MakeTargets(code); !slices.Equal(got, want) {
			t.Errorf("MakeTargets(%q) = %v, want %v", code, got, want)
		}
	}
}
