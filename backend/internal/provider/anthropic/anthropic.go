// Package anthropic implements the provider.Provider contract against Claude
// via the official Anthropic Go SDK. The system prompt is sent with an ephemeral
// cache_control breakpoint so repeated requests reuse the cached prefix and save
// input tokens. The base URL is injectable so tests can point at a mock server.
package anthropic

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/prasanga/ai-gateway/internal/provider"
)

// DefaultModel is used when a request doesn't specify one.
const DefaultModel = anthropic.ModelClaudeOpus4_8

// Client is a Claude-backed provider.
type Client struct {
	client anthropic.Client
}

// New constructs a Client. If baseURL is empty, the SDK's default is used.
func New(apiKey, baseURL string) *Client {
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	return &Client{client: anthropic.NewClient(opts...)}
}

// Name returns the provider slug.
func (c *Client) Name() string { return "anthropic" }

// Ping checks reachability + auth cheaply by listing models.
func (c *Client) Ping(ctx context.Context) error {
	if _, err := c.client.Models.List(ctx, anthropic.ModelListParams{}); err != nil {
		return fmt.Errorf("anthropic: ping: %w", err)
	}
	return nil
}

// CreateMessage translates the normalized request to the Anthropic Messages API,
// calls Claude, and translates the response back.
//
// Note: sampling params (temperature/top_p/top_k) are intentionally not sent —
// current Claude models (Opus 4.7/4.8, Fable 5) reject them with a 400. Steer
// behavior via the prompt instead.
func (c *Client) CreateMessage(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	model := req.Model
	if model == "" {
		model = string(DefaultModel)
	}
	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = 1024
	}

	msgs := make([]anthropic.MessageParam, 0, len(req.Messages))
	for _, m := range req.Messages {
		block := anthropic.NewTextBlock(m.Content)
		if strings.EqualFold(m.Role, "assistant") {
			msgs = append(msgs, anthropic.NewAssistantMessage(block))
		} else {
			msgs = append(msgs, anthropic.NewUserMessage(block))
		}
	}

	if len(req.VisionImages) > 0 {
		blocks := make([]anthropic.ContentBlockParamUnion, 0, len(req.VisionImages))
		for _, img := range req.VisionImages {
			mediaType := img.MediaType
			if mediaType == "" {
				mediaType = "image/jpeg"
			}
			blocks = append(blocks, anthropic.NewImageBlockBase64(mediaType, base64.StdEncoding.EncodeToString(img.Data)))
		}
		idx := -1
		for i := len(msgs) - 1; i >= 0; i-- {
			if msgs[i].Role == anthropic.MessageParamRoleUser {
				idx = i
				break
			}
		}
		if idx == -1 {
			msgs = append(msgs, anthropic.NewUserMessage(blocks...))
		} else {
			msgs[idx].Content = append(msgs[idx].Content, blocks...)
		}
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		Messages:  msgs,
	}
	// Prompt caching: mark the (stable) system prompt as ephemeral so repeated
	// requests with the same prefix are billed at cache-read rates.
	if req.System != "" {
		params.System = []anthropic.TextBlockParam{{
			Text:         req.System,
			CacheControl: anthropic.NewCacheControlEphemeralParam(),
		}}
	}

	resp, err := c.client.Messages.New(ctx, params)
	if err != nil {
		return provider.ChatResponse{}, fmt.Errorf("anthropic: %w", err)
	}

	var sb strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			sb.WriteString(t.Text)
		}
	}

	return provider.ChatResponse{
		ID:           resp.ID,
		Model:        string(resp.Model),
		Content:      sb.String(),
		FinishReason: string(resp.StopReason),
		Usage: provider.Usage{
			// Cache reads count as input; expose the full billed input here.
			PromptTokens:     int(resp.Usage.InputTokens + resp.Usage.CacheReadInputTokens + resp.Usage.CacheCreationInputTokens),
			CompletionTokens: int(resp.Usage.OutputTokens),
			TotalTokens:      int(resp.Usage.InputTokens + resp.Usage.CacheReadInputTokens + resp.Usage.CacheCreationInputTokens + resp.Usage.OutputTokens),
			// Tokens Anthropic served from its prompt cache at the discounted rate.
			CacheReadTokens: int(resp.Usage.CacheReadInputTokens),
		},
	}, nil
}
