// Package llmprovider decides, once at start-up, whether the api talks to the
// real Claude API or to mock-llm (Y21). It never calls either; the SDK client
// arrives with the content generation phase.
package llmprovider

import (
	"errors"
	"fmt"
	"strings"
)

// Provider is the resolved LLM backend.
type Provider string

// Providers.
const (
	Mock   Provider = "mock"
	Claude Provider = "claude"
)

// Reasons reported in the start-up log.
const (
	ReasonNoAPIKey      = "no_api_key"
	ReasonAPIKeyPresent = "api_key_present"
	ReasonForcedMock    = "forced_mock"
	ReasonForcedClaude  = "forced_claude"
)

// ErrClaudeWithoutKey is returned when LLM_PROVIDER=claude but no key is set.
// The api then refuses to start instead of silently falling back (R26d).
var ErrClaudeWithoutKey = errors.New("LLM_PROVIDER=claude requires ANTHROPIC_API_KEY")

// Resolution is the outcome of Resolve.
type Resolution struct {
	Provider Provider
	Reason   string
	KeySet   bool
}

// Resolve maps LLM_PROVIDER (auto, mock or claude; empty means auto) and the
// API key to a provider.
func Resolve(mode, apiKey string) (Resolution, error) {
	keySet := strings.TrimSpace(apiKey) != ""
	switch strings.TrimSpace(mode) {
	case "", "auto":
		if keySet {
			return Resolution{Provider: Claude, Reason: ReasonAPIKeyPresent, KeySet: true}, nil
		}
		return Resolution{Provider: Mock, Reason: ReasonNoAPIKey, KeySet: false}, nil
	case "mock":
		return Resolution{Provider: Mock, Reason: ReasonForcedMock, KeySet: keySet}, nil
	case "claude":
		if !keySet {
			return Resolution{}, ErrClaudeWithoutKey
		}
		return Resolution{Provider: Claude, Reason: ReasonForcedClaude, KeySet: true}, nil
	}
	return Resolution{}, fmt.Errorf("invalid LLM_PROVIDER %q: want auto, mock or claude", mode)
}
