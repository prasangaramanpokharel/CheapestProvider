// Package provider defines the provider-agnostic contract every AI backend
// implements. Business logic depends only on these types, never on a concrete
// provider — routing happens through the registry.
package provider

import (
	"context"
	"encoding/json"
)

// Message is a single conversation turn.
type Message struct {
	Role    string `json:"role"` // "user" | "assistant" | "system" | "tool"
	Content string `json:"content"`
	// ToolCalls carries function/tool calls an assistant turn requested. Set only
	// on assistant messages replayed back to the provider in a tool loop.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolCallID links a "tool" role message to the ToolCall.ID it answers.
	ToolCallID string `json:"tool_call_id,omitempty"`
}

// Tool is a function the model may call (JSON Schema parameters).
type Tool struct {
	// Type is "function" for standard function tools. Built-in tool types
	// (web_search, code_interpreter, etc.) are converted to "function" by the
	// Responses API entrypoint when the upstream provider does not support them
	// natively.
	Type        string          `json:"type,omitempty"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

// ToolCall is a function invocation the model emitted. Arguments is a raw JSON
// object string, passed through verbatim to keep the agentic loop lossless.
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// VisionImage carries raw image data from the original client request for
// the vision fallback pipeline. Populated by protocol handlers, consumed by
// the pipeline before the provider call. Never forwarded to a provider.
type VisionImage struct {
	MediaType string // "image/jpeg", "image/png", etc.
	Data      []byte // decoded image bytes
}

// ChatRequest is the normalized request passed to a provider.
type ChatRequest struct {
	Model       string
	System      string
	Messages    []Message
	MaxTokens   int
	Temperature *float64
	Stream      bool
	// Tools the model may call. Empty means a plain (non-agentic) completion.
	Tools []Tool
	// ToolChoice mirrors the client's tool_choice ("auto"|"none"|"required" or a
	// named function); empty defers to the provider default.
	ToolChoice string
	// VisionImages carries raw image data extracted from the original client
	// request. Populated by protocol handlers before calling Process, consumed
	// by the pipeline in attempt(). The provider never sees these images — they
	// are analyzed by the vision fallback engine and replaced with text.
	VisionImages []VisionImage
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
	// ToolCalls the model emitted this turn. Non-empty when the model wants the
	// client to run tools and feed results back (FinishReason == "tool_calls").
	ToolCalls []ToolCall
}

// Provider is implemented by every AI backend (OpenAI, Anthropic, ...).
type Provider interface {
	// Name returns the provider's stable slug, e.g. "openai".
	Name() string
	// CreateMessage performs a non-streaming completion.
	CreateMessage(ctx context.Context, req ChatRequest) (ChatResponse, error)
}

// Pinger is an optional capability: a cheap reachability/auth check used by the
// admin health sync. Providers that don't implement it are treated as unknown.
type Pinger interface {
	Ping(ctx context.Context) error
}
