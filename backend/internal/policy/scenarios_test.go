package policy_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	scenarioRow   = regexp.MustCompile(`(?m)^\| (S\d+) \|`)
	scenarioLabel = regexp.MustCompile(`^((?:[A-Z]\d+[a-z]?(?:[–-][A-Z]?\d+)?, )*[A-Z]\d+[a-z]?(?:[–-][A-Z]?\d+)?):`)
	scenarioRange = regexp.MustCompile(`^S(\d+)(?:[–-]S?(\d+))?$`)
)

// scenarioTags reads the ids a test claims: the list before the first colon
// of its doc comment ("S12–S14, R35b: …"); ranges are expanded.
func scenarioTags(doc string) []string {
	m := scenarioLabel.FindStringSubmatch(doc)
	if m == nil {
		return nil
	}
	var out []string
	for _, part := range strings.Split(m[1], ", ") {
		r := scenarioRange.FindStringSubmatch(part)
		if r == nil {
			continue
		}
		from, _ := strconv.Atoi(r[1])
		to := from
		if r[2] != "" {
			to, _ = strconv.Atoi(r[2])
		}
		for i := from; i <= to; i++ {
			out = append(out, "S"+strconv.Itoa(i))
		}
	}
	return out
}

// R45, docs/architecture.md §10: every loss and duplicate-send scenario has
// at least one test. A test claims a scenario with its id in the doc comment
// of the test function, in the label before the first colon
// ("// S13, R35c: …"); the test name itself tells the scenario in words.
func TestEveryScenarioHasATest(t *testing.T) {
	doc := readFile(t, "docs/architecture.md")
	start := strings.Index(doc, "## 10.")
	if start < 0 {
		t.Fatal("docs/architecture.md has no section 10")
	}
	section := doc[start:]
	if end := strings.Index(section, "### Karşılanmayan"); end > 0 {
		section = section[:end]
	}
	var want []string
	for _, m := range scenarioRow.FindAllStringSubmatch(section, -1) {
		want = append(want, m[1])
	}
	if len(want) < 39 {
		t.Fatalf("found %d scenarios in §10, want S1–S39", len(want))
	}

	tagged := map[string][]string{}
	root := filepath.Join(repoRoot(t), "backend", "internal")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Doc == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			for _, id := range scenarioTags(fn.Doc.Text()) {
				tagged[id] = append(tagged[id], fn.Name.Name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, id := range want {
		if len(tagged[id]) == 0 {
			missing = append(missing, id)
		}
	}
	slices.Sort(missing)
	if len(missing) > 0 {
		t.Errorf("scenarios without a tagged test (%d): %s", len(missing), strings.Join(missing, ", "))
	}
}

// The label parser: a list before the colon, ranges included; ids in the
// prose do not count.
func TestScenarioTagsAreReadFromTheLabel(t *testing.T) {
	cases := map[string]string{
		"S13, R35c: the worker dies":            "S13",
		"R35c, S12–S14, S38: crash and restart": "S12 S13 S14 S38",
		"D4, S23, S28: ambiguous answers":       "S23 S28",
		"Unlike S13 this one is fine.":          "",
		"R22c: counters, see S13 for crashes":   "",
	}
	for doc, want := range cases {
		if got := strings.Join(scenarioTags(doc), " "); got != want {
			t.Errorf("%q: %q, want %q", doc, got, want)
		}
	}
}
