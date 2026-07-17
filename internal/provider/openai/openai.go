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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/provider"
)

// DefaultBaseURL is the public OpenAI API root.
const DefaultBaseURL = "https://api.openai.com"

// defaultCompletionsPath is the standard OpenAI-compatible chat endpoint.
const defaultCompletionsPath = "/v1/chat/completions"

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
		httpClient:      &http.Client{Timeout: 60 * time.Second, Transport: newTransport()},
	}
}

// newTransport tunes connection reuse for a single upstream host. The default
// http.Transport caps MaxIdleConnsPerHost at 2, forcing a fresh TLS handshake
// on every concurrent call past the second; raising it keeps warm keep-alive
// connections to the provider and removes per-request dial + handshake latency.
func newTransport() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 100
	t.MaxIdleConnsPerHost = 100
	t.IdleConnTimeout = 90 * time.Second
	return t
}

// Name returns the provider slug.
func (c *Client) Name() string { return c.name }

// --- wire types (OpenAI Chat Completions) ---

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	// max_completion_tokens replaces the deprecated max_tokens; newer models
	// (o-series, gpt-5.x) reject max_tokens outright.
	MaxCompletionTokens int      `json:"max_completion_tokens,omitempty"`
	Temperature         *float64 `json:"temperature,omitempty"`
	Stream              bool     `json:"stream"`
}

type chatResponse struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Message      chatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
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
		msgs = append(msgs, chatMessage{Role: m.Role, Content: m.Content})
	}

	body, err := json.Marshal(chatRequest{
		Model:               req.Model,
		Messages:            msgs,
		MaxCompletionTokens: req.MaxTokens,
		Temperature:         req.Temperature,
		Stream:              false,
	})
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("%s: marshal request: %w", c.name, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+c.completionsPath, bytes.NewReader(body))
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

	raw, _ := io.ReadAll(resp.Body)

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

	return provider.ChatResponse{
		ID:           parsed.ID,
		Model:        parsed.Model,
		Content:      parsed.Choices[0].Message.Content,
		FinishReason: parsed.Choices[0].FinishReason,
		Usage: provider.Usage{
			PromptTokens:     parsed.Usage.PromptTokens,
			CompletionTokens: parsed.Usage.CompletionTokens,
			TotalTokens:      parsed.Usage.TotalTokens,
			// Tokens OpenAI served from its prompt cache at the discounted rate.
			CacheReadTokens: parsed.Usage.PromptTokensDetails.CachedTokens,
		},
	}, nil
}
