package policy_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// skillFields are the SKILL.md frontmatter fields of the Claude Code skills
// reference (code.claude.com/docs/en/skills, "Frontmatter reference", checked
// 2026-11-29). Claude Code ignores an unknown field without an error, so a
// typo such as disable-model-invokation would silently let Claude run a
// skill that is meant to be started by hand.
var skillFields = map[string]bool{
	"name": true, "description": true, "when_to_use": true, "argument-hint": true, "arguments": true,
	"disable-model-invocation": true, "user-invocable": true, "allowed-tools": true, "disallowed-tools": true,
	"model": true, "effort": true, "context": true, "agent": true, "background": true, "hooks": true,
	"paths": true, "shell": true, "metadata": true, "license": true, "compatibility": true,
}

var skillName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestSkillFrontmatter(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot(t), ".claude", "skills", "*", "SKILL.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no skills found: %v", err)
	}
	for _, path := range files {
		dir := filepath.Base(filepath.Dir(path))
		t.Run(dir, func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			text := string(b)
			// Claude Code reads the frontmatter only when --- is the first line.
			if !strings.HasPrefix(text, "---\n") {
				t.Fatal("frontmatter must start on the first line")
			}
			end := strings.Index(text[4:], "\n---\n")
			if end < 0 {
				t.Fatal("frontmatter is not closed with ---")
			}
			var fm map[string]any
			if err := yaml.Unmarshal([]byte(text[4:4+end]), &fm); err != nil {
				t.Fatalf("frontmatter is not YAML (the skill would load with no fields): %v", err)
			}
			for key := range fm {
				if !skillFields[key] {
					t.Errorf("unknown frontmatter field %q", key)
				}
			}
			if name, ok := fm["name"].(string); ok && (name != dir || !skillName.MatchString(name)) {
				t.Errorf("name %q must equal the directory name %q (lowercase words and hyphens)", name, dir)
			}
			desc, _ := fm["description"].(string)
			switch {
			case strings.TrimSpace(desc) == "":
				t.Error("description is empty")
			case utf8.RuneCountInString(desc) > 1536:
				t.Error("description is longer than the 1,536-character listing limit")
			case strings.ContainsAny(desc, "<>"):
				t.Error("description contains angle brackets, which the listing escapes")
			}
			// The project skills have side effects or belong to a fixed moment
			// (phase close, export, verification): the user starts them.
			if fm["disable-model-invocation"] != true {
				t.Error("disable-model-invocation must be true")
			}
		})
	}
}

// The /verify skill pre-approves exactly the command its body runs.
func TestVerifySkill(t *testing.T) {
	text := readFile(t, ".claude/skills/verify/SKILL.md")
	if !strings.Contains(text, "\nallowed-tools: Bash(make verify)\n") {
		t.Error("allowed-tools must be exactly Bash(make verify)")
	}
	if !strings.Contains(text, "`make verify`") {
		t.Error("the body must run make verify")
	}
}
