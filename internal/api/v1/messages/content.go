// Package messages implements the AI data plane: the native endpoint plus the
// Anthropic (/v1/messages), OpenAI (/v1/chat/completions), and Codex
// (/v1/responses) wire-compatible endpoints.
package messages

import (
	"encoding/json"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// metaFrom builds the usage-log context from the request (method, path, and the
// propagated X-Request-ID as the client-facing reference).
func metaFrom(r *http.Request) chat.Meta {
	return chat.Meta{
		Method: r.Method,
		Path:   r.URL.Path,
		Ref:    middleware.RequestIDFromContext(r.Context()),
	}
}

// createMessageRequest is the (subset of the) Anthropic Messages API request.
type createMessageRequest struct {
	Model       string             `json:"model"`
	MaxTokens   int                `json:"max_tokens"`
	System      json.RawMessage    `json:"system,omitempty"`
	Messages    []anthropicMessage `json:"messages"`
	Temperature *float64           `json:"temperature,omitempty"`
	Stream      bool               `json:"stream,omitempty"`
}

type anthropicMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type messageResponse struct {
	ID           string         `json:"id"`
	Type         string         `json:"type"`
	Role         string         `json:"role"`
	Model        string         `json:"model"`
	Content      []contentBlock `json:"content"`
	StopReason   string         `json:"stop_reason"`
	StopSequence *string        `json:"stop_sequence"`
	Usage        usageBlock     `json:"usage"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type usageBlock struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

func toProviderMessages(in []anthropicMessage) []provider.Message {
	out := make([]provider.Message, 0, len(in))
	for _, m := range in {
		out = append(out, provider.Message{Role: m.Role, Content: textFrom(m.Content)})
	}
	return out
}

// textFrom accepts content as a JSON string or an array of blocks/parts like
// {type:"text"|"input_text"|"output_text", text:"..."} and returns the
// concatenated text.
func textFrom(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return ""
	}
	var sb string
	for _, p := range parts {
		sb += p.Text
	}
	return sb
}
