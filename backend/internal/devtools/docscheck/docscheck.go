// Package docscheck verifies that every `make <target>` written in the docs
// exists in the Makefile (R49b). Only commands in inline code or fenced code
// blocks count, so English prose such as "make sure" is ignored.
package docscheck

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Problem is a reference to a missing target.
type Problem struct {
	Path   string
	Line   int
	Target string
}

func (p Problem) String() string {
	return fmt.Sprintf("%s:%d: make %s: no such target in Makefile", p.Path, p.Line, p.Target)
}

var (
	targetLine = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9_.-]*)\s*:([^=]|$)`)
	codeSpan   = regexp.MustCompile("`([^`]+)`")
	makeCall   = regexp.MustCompile(`^\s*(?:\$\s+)?make\s+(.*)$`)
	shellOps   = regexp.MustCompile(`&&|\|\||[;|]`)
	targetName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
)

// Targets returns the targets defined in a Makefile.
func Targets(makefile string) (map[string]bool, error) {
	f, err := os.Open(makefile)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only
	targets := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if m := targetLine.FindStringSubmatch(sc.Text()); m != nil {
			targets[m[1]] = true
		}
	}
	return targets, sc.Err()
}

// requiredDocs and requiredDirs must exist. A missing one is an error: the
// check would otherwise silently cover less than it claims, for example when
// a file is left out of the test image.
var (
	requiredDocs = []string{"README.md", "CLAUDE.md", "DECISIONS.md", "ai-sessions/README.md"}
	requiredDirs = []string{"docs", ".claude"}
)

// excluded documents describe planned commands rather than instruct the
// reader: the requirements matrix names targets of later phases and bonuses
// (e.g. `make e2e`), and the case brief is the verbatim case text.
var excluded = map[string]bool{
	"docs/requirements.md": true,
	"docs/case-brief.md":   true,
}

// DocFiles lists the documents that are checked, relative to root.
func DocFiles(root string) ([]string, error) {
	var files []string
	for _, f := range requiredDocs {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			return nil, fmt.Errorf("required document %s: %w", f, err)
		}
		files = append(files, f)
	}
	for _, dir := range requiredDirs {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf("required document directory %s: %w", dir, err)
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				rel, _ := filepath.Rel(root, path)
				if !excluded[filepath.ToSlash(rel)] {
					files = append(files, rel)
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(files)
	return files, nil
}

// Check returns references to targets missing from root/Makefile.
func Check(root string) ([]Problem, error) {
	targets, err := Targets(filepath.Join(root, "Makefile"))
	if err != nil {
		return nil, err
	}
	files, err := DocFiles(root)
	if err != nil {
		return nil, err
	}
	var problems []Problem
	for _, rel := range files {
		found, err := checkFile(root, rel, targets)
		if err != nil {
			return nil, err
		}
		problems = append(problems, found...)
	}
	return problems, nil
}

func checkFile(root, rel string, targets map[string]bool) ([]Problem, error) {
	f, err := os.Open(filepath.Join(root, rel))
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only

	var problems []Problem
	inBlock := false
	line := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line++
		text := sc.Text()
		if strings.HasPrefix(strings.TrimSpace(text), "```") {
			inBlock = !inBlock
			continue
		}
		var names []string
		if inBlock {
			names = MakeTargets(text)
		} else {
			for _, m := range codeSpan.FindAllStringSubmatch(text, -1) {
				names = append(names, MakeTargets(m[1])...)
			}
		}
		for _, name := range names {
			if !targets[name] {
				problems = append(problems, Problem{Path: rel, Line: line, Target: name})
			}
		}
	}
	return problems, sc.Err()
}

// MakeTargets returns the targets of the make invocations in one piece of
// code. Commands chained with &&, ||, ; or | are read one by one; variable
// assignments (SERVICE=api) and options are skipped; a comment or a
// redirection ends the arguments.
func MakeTargets(code string) []string {
	var out []string
	for _, command := range shellOps.Split(code, -1) {
		m := makeCall.FindStringSubmatch(command)
		if m == nil {
			continue
		}
		fields := strings.Fields(m[1])
	args:
		for i := 0; i < len(fields); i++ {
			switch f := fields[i]; {
			case strings.HasPrefix(f, "#"), strings.ContainsAny(f[:1], "<>"):
				break args
			case f == "-C" || f == "-f":
				i++ // option with a separate value
			case strings.HasPrefix(f, "-"), strings.Contains(f, "="):
			case targetName.MatchString(f):
				out = append(out, f)
			}
		}
	}
	return out
}
