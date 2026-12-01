package llm

import (
	"embed"
	"slices"
	"strings"
)

// Prompt versions. A prompt never changes once released: a new wording is a
// new file and a new version, so every llm_calls row names the exact text it
// was sent with (CLAUDE.md recipe "Yeni prompt sürümü").
const (
	PromptSegmentV1 = "segment.v1"
	PromptContentV1 = "content.v1"
	// PromptContentV2 writes every text set a campaign asks for (D30).
	PromptContentV2 = "content.v2"
)

//go:embed prompts/*.txt
var prompts embed.FS

// Prompt returns the system prompt of a version; it panics on an unknown
// version, which is a programming error caught by the tests.
func Prompt(version string) string {
	b, err := prompts.ReadFile("prompts/" + version + ".txt")
	if err != nil {
		panic("llm: unknown prompt version " + version)
	}
	return strings.TrimSpace(string(b))
}

// PromptVersions lists the embedded prompt versions, sorted.
func PromptVersions() []string {
	entries, err := prompts.ReadDir("prompts")
	if err != nil {
		panic("llm: prompts directory missing")
	}
	var out []string
	for _, e := range entries {
		if name, ok := strings.CutSuffix(e.Name(), ".txt"); ok {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
