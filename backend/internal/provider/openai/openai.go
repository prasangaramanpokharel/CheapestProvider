// Package openai implements the provider.Provider contract against the OpenAI
// (GPT) Chat Completions API. The base URL is injectable so tests can point at
// a mock server.
//
// The wire format (POST {base}/v1/chat/completions) is shared by every
// OpenAI-compatible open-model host — DeepSeek, Moonshot/Kimi, Qwen, GLM,
// MiniMax, Groq/Llama — so the same Client backs the whole pool via
// NewCompatible; only the slug, base URL, and (rarely) the path differ.
package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/retry"
)

// DefaultBaseURL is the public OpenAI API root.
const DefaultBaseURL = "https://api.openai.com"

// defaultCompletionsPath is the standard OpenAI-compatible chat endpoint.
const defaultCompletionsPath = "/v1/chat/completions"

// maxResponseBytes caps how much of an upstream body we buffer, so a broken or
// hostile provider cannot exhaust memory with an unbounded response.
const maxResponseBytes = 10 << 20 // 10 MiB

// Client is an OpenAI-backed provider.
type Client struct {
	name            string
	apiKey          string
	baseURL         string
	completionsPath string
	httpClient      *http.Client
}

// New constructs an OpenAI Client. If baseURL is empty, DefaultBaseURL is used.
func New(apiKey, baseURL string) *Client {
	return NewCompatible("openai", apiKey, baseURL, "")
}

// NewCompatible constructs a Client for any OpenAI-compatible provider (the open
// pool: DeepSeek, Kimi, Qwen, GLM, MiniMax, Llama). name is the provider slug
// used for registry lookup, baseURL the host root, and completionsPath the chat
// endpoint (defaults to /v1/chat/completions when empty — a few hosts, e.g. GLM,
// use a different path).
func NewCompatible(name, apiKey, baseURL, completionsPath string) *Client {
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	if completionsPath == "" {
		completionsPath = defaultCompletionsPath
	}
	return &Client{
		name:            name,
		apiKey:          apiKey,
		baseURL:         strings.TrimRight(baseURL, "/"),
		completionsPath: completionsPath,
		httpClient: retry.NewClient(retry.Options{
			MaxRetries: 2,
			Timeout:    60 * time.Second,
			Transport:  httpx.PooledTransport(),
		}),
	}
}

// Name returns the provider slug.
func (c *Client) Name() string { return c.name }

// Ping checks reachability + auth cheaply via a GET on the provider's models
// endpoint, derived from the completions path so hosts on a non-standard base
// (e.g. GLM's /api/paas/v4) are probed correctly. A 2xx means the key works; any
// transport error or non-2xx status is returned so the health sync marks the
// provider degraded.
func (c *Client) Ping(ctx context.Context) error {
	modelsURL := c.baseURL + strings.TrimSuffix(c.completionsPath, "/chat/completions") + "/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("openai: ping %s: %w", c.name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("openai: ping %s: status %d", c.name, resp.StatusCode)
	}
	return nil
}

// --- wire types (OpenAI Chat Completions) ---

type chatMessage struct {
	Role string `json:"role"`
	// Content is a plain string for text-only turns and a []contentPart array
	// when images are attached; both are valid OpenAI content shapes.
	Content any `json:"content"`
	// Tool-calling fields. ToolCalls is set on assistant turns that requested
	// tools; ToolCallID links a "tool" role result back to its call.
	ToolCalls  []wireToolCall `json:"tool_calls,omitempty"`
	ToolCallID string         `json:"tool_call_id,omitempty"`
}

// contentPart is one element of a multimodal content array. Type selects which
// of the two payload fields is populated.
type contentPart struct {
	Type     string        `json:"type"`
	Text     string        `json:"text,omitempty"`
	ImageURL *contentImage `json:"image_url,omitempty"`
}

type contentImage struct {
	URL string `json:"url"`
}

// wireTool is the OpenAI function-tool declaration. Function is a pointer so
// omitempty actually drops it for non-function types (it is a no-op on structs).
type wireTool struct {
	Type     string            `json:"type"`
	Function *wireToolFunction `json:"function,omitempty"`
}

type wireToolFunction struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

// wireToolCall is an OpenAI tool_call, on both the request (replayed assistant
// turns) and the response (what the model emitted).
type wireToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Index    int    `json:"index,omitempty"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	// max_completion_tokens replaces the deprecated max_tokens; newer models
	// (o-series, gpt-5.x) reject max_tokens outright.
	MaxCompletionTokens int        `json:"max_completion_tokens,omitempty"`
	Temperature         *float64   `json:"temperature,omitempty"`
	Stream              bool       `json:"stream"`
	Tools               []wireTool `json:"tools,omitempty"`
	ToolChoice          any        `json:"tool_choice,omitempty"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message struct {
			Role             string         `json:"role"`
			Content          string         `json:"content"`
			ReasoningContent string         `json:"reasoning_content"`
			ToolCalls        []wireToolCall `json:"tool_calls"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens        int `json:"prompt_tokens"`
		CompletionTokens    int `json:"completion_tokens"`
		TotalTokens         int `json:"total_tokens"`
		PromptTokensDetails struct {
			CachedTokens int `json:"cached_tokens"`
		} `json:"prompt_tokens_details"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    string `json:"code"`
	} `json:"error"`
}

// CreateMessage translates the normalized request to OpenAI, calls the API, and
// translates the response back.
func (c *Client) CreateMessage(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	msgs := make([]chatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		cm := chatMessage{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			wc := wireToolCall{ID: tc.ID, Type: "function"}
			wc.Function.Name = tc.Name
			wc.Function.Arguments = tc.Arguments
			cm.ToolCalls = append(cm.ToolCalls, wc)
		}
		msgs = append(msgs, cm)
	}

	if len(req.VisionImages) > 0 {
		idx := -1
		for i := len(msgs) - 1; i >= 0; i-- {
			if strings.EqualFold(msgs[i].Role, "user") {
				idx = i
				break
			}
		}
		if idx == -1 {
			msgs = append(msgs, chatMessage{Role: "user", Content: ""})
			idx = len(msgs) - 1
		}
		text, _ := msgs[idx].Content.(string)
		parts := make([]contentPart, 0, len(req.VisionImages)+1)
		if text != "" {
			parts = append(parts, contentPart{Type: "text", Text: text})
		}
		for _, img := range req.VisionImages {
			mediaType := img.MediaType
			if mediaType == "" {
				mediaType = "image/jpeg"
			}
			parts = append(parts, contentPart{
				Type:     "image_url",
				ImageURL: &contentImage{URL: "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(img.Data)},
			})
		}
		msgs[idx].Content = parts
	}

	tools := make([]wireTool, 0, len(req.Tools))
	for _, t := range req.Tools {
		toolType := t.Type
		if toolType == "" {
			toolType = "function"
		}
		wt := wireTool{Type: toolType}
		if toolType == "function" {
			wt.Function = &wireToolFunction{
				Name: t.Name, Description: t.Description, Parameters: t.Parameters,
			}
		}
		tools = append(tools, wt)
	}
	// tool_choice is only valid alongside tools; sending it alone is a 400.
	var toolChoice any
	if req.ToolChoice != "" && len(tools) > 0 {
		toolChoice = req.ToolChoice
	}

	body, err := json.Marshal(chatRequest{
		Model:               req.Model,
		Messages:            msgs,
		MaxCompletionTokens: req.MaxTokens,
		Temperature:         req.Temperature,
		Stream:              false,
		Tools:               tools,
		ToolChoice:          toolChoice,
	})
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: marshal request: %w", c.name, err)
	}

	httpReq, err := retry.NewRequest(ctx, http.MethodPost, c.baseURL+c.completionsPath, body)
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: build request: %w", c.name, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: request failed: %w", c.name, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: read response (status %d): %w", c.name, resp.StatusCode, err)
	}

	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: decode response (status %d): %w", c.name, resp.StatusCode, err)
	}

	if resp.StatusCode != http.StatusOK {
		msg := http.StatusText(resp.StatusCode)
		if parsed.Error != nil && parsed.Error.Message != "" {
			msg = parsed.Error.Message
		}
		return provider.ChatResponse{}, fmt.Errorf("%s: api error (status %d): %s", c.name, resp.StatusCode, msg)
	}
	if len(parsed.Choices) == 0 {
		return provider.ChatResponse{}, fmt.Errorf("%s: empty choices", c.name)
	}

	choice := parsed.Choices[0]
	toolCalls := make([]provider.ToolCall, 0, len(choice.Message.ToolCalls))
	for _, tc := range choice.Message.ToolCalls {
		toolCalls = append(toolCalls, provider.ToolCall{
			ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments,
		})
	}

	// Reasoning models can spend the whole budget thinking, leaving content empty.
	content := choice.Message.Content
	if content == "" && len(toolCalls) == 0 {
		content = choice.Message.ReasoningContent
	}

	return provider.ChatResponse{
		ID:           parsed.ID,
		Model:        parsed.Model,
		Content:      content,
		FinishReason: choice.FinishReason,
		ToolCalls:    toolCalls,
		Usage: provider.Usage{
			PromptTokens:     parsed.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens,
			TotalTokens:      parsed.Usage.TotalTokens,
			// Tokens OpenAI served from its prompt cache at the discounted rate.
			CacheReadTokens: parsed.Usage.PromptTokensDetails.CachedTokens,
		},
	}, nil
}
