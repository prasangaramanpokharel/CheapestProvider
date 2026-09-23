// Package messages implements the AI data plane: the native endpoint plus the
// Anthropic (/v1/messages), OpenAI (/v1/chat/completions), and Codex
// (/v1/responses) wire-compatible endpoints.
package messages

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"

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
	// Tools the model may call, and tool_choice — passed through for agentic
	// clients (Claude Code). Empty means a plain completion.
	Tools      []anthropicTool `json:"tools,omitempty"`
	ToolChoice json.RawMessage `json:"tool_choice,omitempty"`
}

// anthropicTool is a Claude tool declaration; input_schema is the JSON Schema
// that maps to the provider-neutral Tool.Parameters.
type anthropicTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"input_schema,omitempty"`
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

type imageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	// thinking fields (reasoning / thinking models).
	Thinking string `json:"thinking,omitempty"`
	// image fields (user uploads an image).
	Source *imageSource `json:"source,omitempty"`
	// tool_use fields (assistant requests a tool).
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
	// tool_result fields (user replays a tool's output).
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   json.RawMessage `json:"content,omitempty"`
}

type usageBlock struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens,omitempty"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens,omitempty"`
}

// toProviderMessages flattens Anthropic content blocks into provider messages.
// tool_use blocks on an assistant turn become ToolCalls; tool_result blocks on a
// user turn each become a separate "tool" role message (the OpenAI-wire shape the
// downstream adapter expects). Image blocks are decoded and returned separately
// for the vision fallback pipeline; they are stripped from the text messages.
func toProviderMessages(in []anthropicMessage) ([]provider.Message, []provider.VisionImage) {
	out := make([]provider.Message, 0, len(in))
	var images []provider.VisionImage
	for _, m := range in {
		blocks, ok := parseBlocks(m.Content)
		if !ok {
			// Plain string content — carry text through.
			out = append(out, provider.Message{Role: m.Role, Content: textFrom(m.Content)})
			continue
		}
		var text strings.Builder
		var toolCalls []provider.ToolCall
		for _, b := range blocks {
			switch b.Type {
			case "text":
				text.WriteString(b.Text)
			case "image":
				if b.Source != nil && b.Source.Type == "base64" {
					decoded, err := base64.StdEncoding.DecodeString(b.Source.Data)
					if err == nil {
						images = append(images, provider.VisionImage{
							MediaType: b.Source.MediaType,
							Data:      decoded,
						})
					}
				}
			case "tool_use":
				toolCalls = append(toolCalls, provider.ToolCall{
					ID: b.ID, Name: b.Name, Arguments: string(b.Input),
				})
			case "tool_result":
				out = append(out, provider.Message{
					Role: "tool", ToolCallID: b.ToolUseID, Content: textFrom(b.Content),
				})
			}
		}
		if text.Len() > 0 || len(toolCalls) > 0 {
			out = append(out, provider.Message{Role: m.Role, Content: text.String(), ToolCalls: toolCalls})
		}
	}
	return out, images
}

// parseBlocks decodes content as an array of Anthropic blocks. Returns false when
// content is a plain JSON string (handled by textFrom).
func parseBlocks(raw json.RawMessage) ([]contentBlock, bool) {
	if len(raw) == 0 || raw[0] != '[' {
		return nil, false
	}
	var blocks []contentBlock
	if err := json.Unmarshal(raw, &blocks); err != nil {
		return nil, false
	}
	return blocks, true
}

// toProviderTools maps Anthropic tool declarations to provider-neutral tools.
func toProviderTools(in []anthropicTool) []provider.Tool {
	if len(in) == 0 {
		return nil
	}
	out := make([]provider.Tool, 0, len(in))
	for _, t := range in {
		out = append(out, provider.Tool{
			Name: t.Name, Description: t.Description, Parameters: t.InputSchema,
		})
	}
	return out
}

// toolChoiceString maps an Anthropic tool_choice ({"type":"auto"|"any"|"tool",
// "name":...}) to the OpenAI-wire token the adapter forwards.
func toolChoiceString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var tc struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &tc); err != nil {
		return ""
	}
	switch tc.Type {
	case "any":
		return "required"
	case "tool":
		return tc.Name
	default:
		return tc.Type // "auto" | "none"
	}
}

// textFrom accepts content as a JSON string, an array of blocks/parts like
// {type:"text"|"input_text"|"output_text", text:"..."}, or arbitrary JSON,
// and returns the string content without dropping data.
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
	if err := json.Unmarshal(raw, &parts); err == nil && len(parts) > 0 {
		var sb strings.Builder
		for _, p := range parts {
			sb.WriteString(p.Text)
		}
		return sb.String()
	}
	// Fallback to raw string representation so non-string content (e.g. raw JSON objects/arrays)
	// is never lost in translation.
	return string(raw)
}
