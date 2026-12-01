package policy_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"scc/internal/mockllm"
)

// D32: guards for the kinds of findings that came back more than once in the
// code reviews and requirement audits of this case. Each test checks one of
// them mechanically.

// goFiles calls f with the repo-relative path and contents of every Go file
// under backend/ (tests included when withTests).
func goFiles(t *testing.T, withTests bool, f func(rel, src string)) {
	t.Helper()
	root := repoRoot(t)
	err := filepath.WalkDir(filepath.Join(root, "backend"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || (!withTests && strings.HasSuffix(path, "_test.go")) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		f(filepath.ToSlash(rel), string(raw))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func readDoc(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// D31, D32, R36e: a recovered panic value is free text that may hold
// personal data; it is logged only through logx.PanicValue (its type, or a
// runtime error's own message).
func TestPanicsAreLoggedByType(t *testing.T) {
	logged := 0
	goFiles(t, false, func(rel, src string) {
		for _, part := range strings.Split(src, `"panic",`)[1:] {
			logged++
			if !strings.HasPrefix(strings.TrimLeft(part, " \t\n"), "logx.PanicValue(") {
				t.Errorf("%s logs a panic value without logx.PanicValue", rel)
			}
		}
	})
	if logged == 0 {
		t.Fatal("no panic log found; the pattern no longer matches the code")
	}
}

// D32, R17b, Y11: Retry-After (and Retry-After-Ms) has one reader,
// httpx.RetryAfter; two readers drifted apart before (bounds, -ms, dates).
func TestRetryAfterIsReadInOnePlace(t *testing.T) {
	read := regexp.MustCompile(`\.Get\("Retry-After`)
	found := 0
	goFiles(t, false, func(rel, src string) {
		if !read.MatchString(src) {
			return
		}
		if strings.HasPrefix(rel, "backend/internal/httpx/") {
			found++
			return
		}
		t.Errorf("%s reads Retry-After itself; use httpx.RetryAfter", rel)
	})
	if found == 0 {
		t.Fatal("httpx no longer reads Retry-After; the pattern no longer matches the code")
	}
}

// refPattern finds decision (D), requirement (R), scenario (S) and
// interpretation (Y) ids, e.g. D24, R15a, S38, Y4.
var refPattern = regexp.MustCompile(`\b([DRSY])(\d{1,2})[a-z]?\b`)

// definedRefs reads the ids the documents define: decision headings, the
// requirement and interpretation rows, the scenario rows.
func definedRefs(t *testing.T) map[string]bool {
	t.Helper()
	defined := map[string]bool{}
	add := func(doc string, re *regexp.Regexp) {
		for _, m := range re.FindAllStringSubmatch(readDoc(t, doc), -1) {
			defined[m[1]] = true
		}
	}
	add("DECISIONS.md", regexp.MustCompile(`(?m)^## (D\d+) `))
	add("docs/requirements.md", regexp.MustCompile(`(?m)^\| (R\d+|Y\d+) \|`))
	add("docs/architecture.md", regexp.MustCompile(`(?m)^\| (S\d+) \|`))
	return defined
}

// D32: every D, R, S or Y id named in the documents or in a Go comment is
// defined. A reference to a decision that does not exist (the "D26" of a
// proxy written before D26 existed) and a removed scenario are caught here.
func TestEveryReferenceIsDefined(t *testing.T) {
	defined := definedRefs(t)
	for _, want := range []string{"D0", "D31", "R1", "R61", "Y1", "S1", "S39"} {
		if !defined[want] {
			t.Fatalf("%s is not defined; the document patterns no longer match", want)
		}
	}
	check := func(where, text string) {
		seen := map[string]bool{}
		for _, m := range refPattern.FindAllStringSubmatch(text, -1) {
			id := m[1] + m[2]
			if !defined[id] && !seen[id] {
				seen[id] = true
				t.Errorf("%s names %s, which no document defines", where, id)
			}
		}
	}
	for _, doc := range []string{"README.md", "CLAUDE.md", "DECISIONS.md", "docs/architecture.md", "docs/api.md", "docs/requirements.md"} {
		check(doc, readDoc(t, doc))
	}
	comment := regexp.MustCompile(`(?m)//.*$`)
	goFiles(t, true, func(rel, src string) {
		check(rel, strings.Join(comment.FindAllString(src, -1), "\n"))
	})
}

// testName finds a Go test function name in a document.
var testName = regexp.MustCompile(`\bTest[A-Z]\w+`)

// D32: a status of "tamam" in the phase records (requirements.md §8) cites
// its evidence, and every Go test the documents cite exists. Claims without
// evidence and renamed tests came back in several audits.
func TestStatusEvidenceExists(t *testing.T) {
	funcs := map[string]bool{}
	decl := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	goFiles(t, true, func(_, src string) {
		for _, m := range decl.FindAllStringSubmatch(src, -1) {
			funcs[m[1]] = true
		}
	})
	for _, doc := range []string{"README.md", "CLAUDE.md", "DECISIONS.md", "docs/architecture.md", "docs/api.md", "docs/requirements.md"} {
		missing := map[string]bool{}
		for _, name := range testName.FindAllString(readDoc(t, doc), -1) {
			if !funcs[name] {
				missing[name] = true
			}
		}
		names := make([]string, 0, len(missing))
		for n := range missing {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			t.Errorf("%s cites %s, which is not a Go test", doc, n)
		}
	}

	req := readDoc(t, "docs/requirements.md")
	start := strings.Index(req, "\n## 8.")
	end := strings.Index(req, "\n## Ek A")
	if start < 0 || end < start {
		t.Fatal("requirements.md §8 not found")
	}
	// Evidence: a Go test, a web spec, a command run, a CI run or a script;
	// a check by hand says so ("elle").
	evidence := regexp.MustCompile(`\bTest[A-Z]\w+|\.spec\b|\.e2e\.ts|\bmake [a-z-]+|\bCI\b|\bchaos\b|\bapi-smoke\b|\be2e\b|` +
		`\bscale-check\b|\bsmoke-live\b|\b\d{11}\b|\.sh\b|\belle\b|\bVitest\b`)
	row := regexp.MustCompile(`^\| \*{0,2}(R\d+)[^|]*\|([^|]*)\|(.*)\|\s*$`)
	rows := 0
	for _, line := range strings.Split(req[start:end], "\n") {
		m := row.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		status := strings.TrimSpace(m[2])
		if i := strings.LastIndex(status, "→"); i >= 0 {
			status = strings.TrimSpace(status[i+len("→"):])
		}
		if status != "tamam" {
			continue
		}
		rows++
		if !evidence.MatchString(m[3]) {
			t.Errorf("§8: %s is tamam without evidence: %s", m[1], strings.TrimSpace(m[3]))
		}
	}
	if rows == 0 {
		t.Fatal("no tamam row found in §8; the pattern no longer matches the document")
	}
}

// D32: every API route is documented in docs/api.md, and every mock-llm
// scenario is listed there.
func TestRoutesAndScenariosAreDocumented(t *testing.T) {
	api := readDoc(t, "docs/api.md")
	src := readDoc(t, "backend/internal/api/api.go")
	route := regexp.MustCompile(`\{http\.Method(\w+), "(/api/[^"]*)"`)
	routes := route.FindAllStringSubmatch(src, -1)
	if len(routes) < 10 {
		t.Fatalf("%d routes found in api.go; the pattern no longer matches the code", len(routes))
	}
	method := map[string]string{"Get": "GET", "Post": "POST", "Put": "PUT", "Patch": "PATCH", "Delete": "DELETE"}
	for _, m := range routes {
		head := "`" + method[m[1]] + " " + m[2]
		if !strings.Contains(api, head+"`") && !strings.Contains(api, head+"?") {
			t.Errorf("docs/api.md does not document %s %s", method[m[1]], m[2])
		}
	}
	for _, s := range mockllm.Scenarios {
		if !strings.Contains(api, "`"+s+"`") {
			t.Errorf("docs/api.md does not list the mock scenario %s", s)
		}
	}
}
