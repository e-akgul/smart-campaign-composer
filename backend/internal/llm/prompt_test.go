package llm_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"scc/internal/llm"
)

// publishedPrompts pins every released prompt (R32, D20): an llm_calls row
// names its prompt by version only, so a released text never changes. A new
// wording is a new file (CLAUDE.md recipe "Yeni prompt sürümü") whose digest
// is added here when it is released.
var publishedPrompts = map[string]string{
	"segment.v1": "2a626d94517d6e904e61e1de5ad96710137cf9b8dd4a12ee8e250b029d18d1a3",
	"content.v1": "0efba60f6c573eb8729126a4118e07747cc7919604ead3b376ef5f6253bcca99",
	"content.v2": "8f667317eaf0dd328933add585f176465a13ed0d4e01a10e0c48b6ac1c5d03ea",
}

func TestPublishedPromptsDoNotChange(t *testing.T) {
	versions := llm.PromptVersions()
	if len(versions) != len(publishedPrompts) {
		t.Errorf("prompt files %v, %d pinned digests", versions, len(publishedPrompts))
	}
	for _, v := range versions {
		want, ok := publishedPrompts[v]
		if !ok {
			t.Errorf("%s has no pinned digest; pin it when the prompt is released", v)
			continue
		}
		sum := sha256.Sum256([]byte(llm.Prompt(v)))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("%s changed (digest %s); a new wording needs a new version", v, got)
		}
	}
}
