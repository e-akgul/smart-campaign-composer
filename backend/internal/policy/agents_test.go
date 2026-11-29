package policy_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// agentFields are the subagent frontmatter fields of the Claude Code
// subagents reference (code.claude.com/docs/en/sub-agents, "Frontmatter
// reference", checked 2026-11-29). Claude Code ignores an unknown field
// without an error, so a typo in tools or disallowedTools would silently
// give the agent every tool.
var agentFields = map[string]bool{
	"name": true, "description": true, "tools": true, "disallowedTools": true, "model": true,
	"permissionMode": true, "maxTurns": true, "autoCompactWindow": true, "skills": true, "mcpServers": true,
	"hooks": true, "memory": true, "background": true, "omitClaudeMd": true, "effort": true,
	"isolation": true, "color": true, "initialPrompt": true, "experimental": true,
}

// readOnlyTools are the only tools the project's agents get: they review and
// report, the user decides and edits (requirements-auditor, code-reviewer).
var readOnlyTools = []string{"Read", "Grep", "Glob"}

func TestAgentFrontmatter(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot(t), ".claude", "agents", "*.md"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no agents found: %v", err)
	}
	for _, path := range files {
		stem := strings.TrimSuffix(filepath.Base(path), ".md")
		t.Run(stem, func(t *testing.T) {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			text := string(b)
			// Claude Code skips the file when --- is not the first line.
			if !strings.HasPrefix(text, "---\n") {
				t.Fatal("frontmatter must start on the first line")
			}
			end := strings.Index(text[4:], "\n---\n")
			if end < 0 {
				t.Fatal("frontmatter is not closed with ---")
			}
			var fm map[string]any
			if err := yaml.Unmarshal([]byte(text[4:4+end]), &fm); err != nil {
				t.Fatalf("frontmatter is not YAML (Claude Code would skip the agent): %v", err)
			}
			for key := range fm {
				if !agentFields[key] {
					t.Errorf("unknown frontmatter field %q", key)
				}
			}
			name, _ := fm["name"].(string)
			if name != stem || strings.HasPrefix(name, "-") || strings.Contains(name, ":") {
				t.Errorf("name %q must equal the file name %q, must not start with - or contain :", name, stem)
			}
			if desc, _ := fm["description"].(string); strings.TrimSpace(desc) == "" {
				t.Error("description is empty (Claude Code would skip the agent)")
			}
			tools, _ := fm["tools"].(string)
			var got []string
			for _, tool := range strings.Split(tools, ",") {
				if tool = strings.TrimSpace(tool); tool != "" {
					got = append(got, tool)
				}
			}
			if len(got) == 0 {
				t.Error("tools is missing: without it the agent inherits every tool, including Edit, Write and Bash")
			}
			for _, tool := range got {
				if !slices.Contains(readOnlyTools, tool) {
					t.Errorf("tool %q is not read-only; the project's agents may use only %v", tool, readOnlyTools)
				}
			}
			if _, ok := fm["disallowedTools"]; ok {
				t.Error("use the tools allowlist instead of disallowedTools")
			}
			if mode, ok := fm["permissionMode"].(string); ok && mode != "default" && mode != "plan" {
				t.Errorf("permissionMode %q would let the agent act without asking", mode)
			}
		})
	}
}

// The code reviewer covers the checklist the user asked for (Faz 4 onward).
func TestCodeReviewerChecklist(t *testing.T) {
	text := readFile(t, ".claude/agents/code-reviewer.md")
	for _, item := range []string{
		"Karakter sayımı rune ile", "Segment SQL'i parametreli", "LLM çıktısı doğrulanıyor ve UI'da escape ediliyor",
		"Idempotency ve sürüm kontrolleri", "Retry-After'a uyuluyor", "Loglarda kişisel veri yok",
		"Testler davranışı test ediyor", "Dosya:satır", "Dosya değiştirmezsin",
	} {
		if !strings.Contains(text, item) {
			t.Errorf("code-reviewer.md lacks %q", item)
		}
	}
}
