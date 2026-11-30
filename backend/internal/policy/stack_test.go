package policy_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R61: the backend is a Go module, the frontend a Vue project, and the only
// LLM SDK anywhere is Anthropic's.
func TestOnlyTheAnthropicSDKIsAnLLMClient(t *testing.T) {
	gomod := readFile(t, "backend/go.mod")
	if !strings.HasPrefix(gomod, "module scc") || !strings.Contains(gomod, "github.com/anthropics/anthropic-sdk-go") {
		t.Fatal("backend/go.mod is not the scc module with the Anthropic SDK")
	}
	llmSDKs := []string{"openai", "langchain", "generative-ai", "genai", "mistral", "cohere", "ollama", "llama", "bedrock", "vertexai"}
	for _, l := range strings.Split(gomod, "\n") {
		for _, sdk := range llmSDKs {
			if strings.Contains(l, sdk) {
				t.Errorf("backend/go.mod: another LLM SDK: %s", strings.TrimSpace(l))
			}
		}
	}

	raw, err := os.ReadFile(filepath.Join(repoRoot(t), "web", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		Dependencies, DevDependencies map[string]string
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatal(err)
	}
	if _, ok := pkg.Dependencies["vue"]; !ok {
		t.Error("the frontend is not a Vue project")
	}
	for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
		for name := range deps {
			for _, sdk := range append(llmSDKs, "anthropic") {
				if strings.Contains(name, sdk) {
					t.Errorf("web/package.json: an LLM SDK in the browser: %s", name)
				}
			}
		}
	}
}
