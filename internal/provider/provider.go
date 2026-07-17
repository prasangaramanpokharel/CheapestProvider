// Package provider defines the provider-agnostic contract every AI backend
// implements. Business logic depends only on these types, never on a concrete
// provider — routing happens through the registry.
package provider

import "context"

// Message is a single conversation turn.
type Message struct {
	Role    string `json:"role"` // "user" | "assistant" | "system"
	Content string `json:"content"`
}

// ChatRequest is the normalized request passed to a provider.
type ChatRequest struct {
	Model       string
	System      string
	Messages    []Message
	MaxTokens   int
	Temperature *float64
	Stream      bool
}

// Usage reports token consumption for billing.
type Usage struct {
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
	// CacheReadTokens is the subset of PromptTokens the provider served from its
	// own prompt cache at a discounted rate. Zero when unknown or uncached. The
	// user is still billed the full input rate on these tokens; only our
	// recorded provider cost is discounted, so the difference becomes margin.
	CacheReadTokens int
}

// ChatResponse is the normalized provider response.
type ChatResponse struct {
	ID           string
	Model        string
	Content      string
	FinishReason string
	Usage        Usage
}

// Provider is implemented by every AI backend (OpenAI, Anthropic, ...).
type Provider interface {
	// Name returns the provider's stable slug, e.g. "openai".
	Name() string
	// CreateMessage performs a non-streaming completion.
	CreateMessage(ctx context.Context, req ChatRequest) (ChatResponse, error)
}
