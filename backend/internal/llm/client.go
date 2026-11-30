// Package llm calls the Claude Messages API (or the wire-compatible mock-llm)
// through the official Go SDK (D6). It knows nothing about segments or
// content: callers pass a schema, a prompt envelope and a validator.
package llm

import (
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Endpoints and the mock key. The mock is the compose service; its key is a
// fixed, non-secret value, and the mock rejects every other key with 401, so a
// real key can never reach it.
const (
	ClaudeBaseURL = "https://api.anthropic.com"
	MockBaseURL   = "http://mock-llm:8080"
	MockAPIKey    = "scc-mock-llm-key"
)

// ClientConfig holds every client setting explicitly.
type ClientConfig struct {
	BaseURL string
	APIKey  string
	// HTTPClient is optional; tests pass one to observe the wire.
	HTTPClient *http.Client
	// RequestTimeout bounds one HTTP attempt; the context bounds the call.
	RequestTimeout time.Duration
}

// NewClient builds the SDK client.
//
//   - The SDK reads nothing from the environment (WithoutEnvironmentDefaults):
//     no ANTHROPIC_API_KEY, ANTHROPIC_AUTH_TOKEN, ANTHROPIC_BASE_URL,
//     ANTHROPIC_CUSTOM_HEADERS or profile on disk. Base URL and key come only
//     from internal/config (R49d). SDK v2 sends the key as
//     "Authorization: Bearer".
//   - SDK retries are off: our own loop retries at most twice, honours
//     retry-after and records every attempt (D6).
//   - The SDK's request and response dumps are never used: they contain the
//     key header (D16, R28d).
func NewClient(cfg ClientConfig) anthropic.Client {
	opts := []option.RequestOption{
		option.WithoutEnvironmentDefaults(),
		option.WithBaseURL(cfg.BaseURL),
		option.WithAPIKey(cfg.APIKey),
		option.WithMaxRetries(0),
		// Streamed calls count every byte read, pings included (R26a).
		option.WithMiddleware(activityMiddleware),
	}
	if cfg.HTTPClient != nil {
		opts = append(opts, option.WithHTTPClient(cfg.HTTPClient))
	}
	if cfg.RequestTimeout > 0 {
		opts = append(opts, option.WithRequestTimeout(cfg.RequestTimeout))
	}
	return anthropic.NewClient(opts...)
}

// Call is one structured-output request.
type Call struct {
	Model     string
	Effort    string
	MaxTokens int64
	System    string
	// User is the single user message: a JSON envelope, so text inside the
	// brief cannot change the prompt's structure.
	User   string
	Schema map[string]any
	// Fallback opts into the server-side refusal fallback (decision 3 of the
	// phase 4 plan; LLM_REFUSAL_FALLBACK).
	Fallback bool
}

// FallbackBeta is the beta that enables `fallbacks: "default"`.
const FallbackBeta = anthropic.AnthropicBetaServerSideFallback2026_07_01

// Params builds the request. Thinking is not sent (always adaptive on
// claude-opus-5-5; disabling it is a 400), and there are no sampling
// parameters, no prefill and no tool_choice (all 400 on current models).
func (c Call) Params() anthropic.BetaMessageNewParams {
	p := anthropic.BetaMessageNewParams{
		Model:     c.Model,
		MaxTokens: c.MaxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: c.System}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(c.User))},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffort(c.Effort),
			Format: anthropic.BetaJSONOutputFormatParam{Schema: c.Schema},
		},
	}
	if c.Fallback {
		p.Betas = []anthropic.AnthropicBeta{FallbackBeta}
		p.Fallbacks = anthropic.BetaFallbacksParamOfDefault()
	}
	return p
}
