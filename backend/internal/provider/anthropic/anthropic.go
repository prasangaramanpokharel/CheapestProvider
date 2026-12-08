// Package anthropic implements the provider.Provider contract against Claude
// via the official Anthropic Go SDK. The system prompt is sent with an ephemeral
// cache_control breakpoint so repeated requests reuse the cached prefix and save
// input tokens. The base URL is injectable so tests can point at a mock server.
package anthropic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// DefaultModel is used when a request doesn't specify one.
const DefaultModel = anthropic.ModelClaudeOpus4_8

// Client is a Claude-backed provider.
type Client struct {
	client anthropic.Client
}

// New constructs a Client. If baseURL is empty, the SDK's default is used.
func New(apiKey, baseURL string) *Client {
	opts := []option.RequestOption{
		option.WithAPIKey(apiKey),
		option.WithHTTPClient(&http.Client{Transport: httpx.PooledTransport()}),
	}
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

// buildParams translates the normalized request into the Anthropic Messages API
// wire shape, shared by the buffered and streaming paths so they never drift.
//
// Note: sampling params (temperature/top_p/top_k) are intentionally not sent —
// current Claude models (Opus 4.7/4.8, Fable 5) reject them with a 400. Steer
// behavior via the prompt instead.
func (c *Client) buildParams(req provider.ChatRequest) anthropic.MessageNewParams {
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
	return params
}

// CreateMessage translates the normalized request to the Anthropic Messages API,
// calls Claude, and translates the response back.
func (c *Client) CreateMessage(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	resp, err := c.client.Messages.New(ctx, c.buildParams(req))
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

// CreateStream opens a streaming upstream request and forwards every delta as a
// StreamEvent on the returned channel. The channel is closed when the stream
// stops; ctx cancellation aborts the call. Arguments to tool_use blocks arrive
// as partial-JSON fragments and are accumulated until the block stops, at which
// point the completed ToolCall is emitted.
func (c *Client) CreateStream(ctx context.Context, req provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	stream := c.client.Messages.NewStreaming(ctx, c.buildParams(req))
	if stream.Err() != nil {
		return nil, fmt.Errorf("anthropic: %w", stream.Err())
	}

	ch := make(chan provider.StreamEvent)
	go func() {
		defer stream.Close()
		defer close(ch)

		emit := func(ev provider.StreamEvent) {
			select {
			case ch <- ev:
			case <-ctx.Done():
			}
		}

		// Track the per-block state across events so text and tool-call arguments
		// can be accumulated and flushed on completion.
		var (
			buf            strings.Builder // current text block (index 0 when present)
			promptTokens   int
			completionToks int
			cacheReadToks  int
			stopReason     string
			// toolBlocks tracks open tool_use blocks by index: args accumulate as
			// input_json_delta fragments arrive until the block's content_block_stop.
			toolBlocks = map[int64]*streamToolAccum{}
		)

		for stream.Next() {
			switch ev := stream.Current().AsAny().(type) {
			case anthropic.MessageStartEvent:
				// Input tokens (including any cache read/creation) are known at start.
				m := ev.Message
				cacheReadToks = int(m.Usage.CacheReadInputTokens)
				promptTokens = int(m.Usage.InputTokens + m.Usage.CacheReadInputTokens + m.Usage.CacheCreationInputTokens)

			case anthropic.ContentBlockDeltaEvent:
				switch d := ev.Delta.AsAny().(type) {
				case anthropic.TextDelta:
					buf.WriteString(d.Text)
					emit(provider.StreamEvent{Text: d.Text})
				case anthropic.InputJSONDelta:
					acc := toolBlocks[ev.Index]
					if acc == nil {
						acc = &streamToolAccum{}
						toolBlocks[ev.Index] = acc
					}
					acc.Args += d.PartialJSON
				}

			case anthropic.ContentBlockStartEvent:
				// A tool_use block announces its id/name; text blocks are announcement
				// only (content is forwarded via ContentBlockDeltaEvent).
				if t, ok := ev.ContentBlock.AsAny().(anthropic.ToolUseBlock); ok {
					acc := toolBlocks[ev.Index]
					if acc == nil {
						acc = &streamToolAccum{}
						toolBlocks[ev.Index] = acc
					}
					acc.ID = t.ID
					acc.Name = t.Name
				}

			case anthropic.ContentBlockStopEvent:
				// Flush any completed tool-use block at this index.
				if acc, ok := toolBlocks[ev.Index]; ok && acc.Name != "" {
					args := acc.Args
					if !json.Valid([]byte(args)) || len(args) == 0 {
						args = "{}"
					}
					emit(provider.StreamEvent{ToolCall: &provider.ToolCall{
						ID: acc.ID, Name: acc.Name, Arguments: args,
					}})
					delete(toolBlocks, ev.Index)
				}

			case anthropic.MessageDeltaEvent:
				// The delta carries the running output count and the stop reason when
				// generation ended. MessageDeltaUsage.OutputTokens is cumulative over
				// the whole completion, so it supersedes any per-delta sum before it.
				if u := ev.Usage; u.OutputTokens > 0 {
					completionToks = int(u.OutputTokens)
				}
				if ev.Delta.StopReason != "" {
					stopReason = string(ev.Delta.StopReason)
				}

			case anthropic.MessageStopEvent:
				// Terminal: emit whatever tool calls were not flushed by a stop event,
				// then the Done event carrying final usage for billing.
				for _, acc := range toolBlocks {
					if acc.Name == "" {
						continue
					}
					args := acc.Args
					if !json.Valid([]byte(args)) || len(args) == 0 {
						args = "{}"
					}
					emit(provider.StreamEvent{ToolCall: &provider.ToolCall{
						ID: acc.ID, Name: acc.Name, Arguments: args,
					}})
				}
				emit(provider.StreamEvent{
					Done:         true,
					FinishReason: stopReason,
					Usage: provider.Usage{
						PromptTokens:     promptTokens,
						CompletionTokens: completionToks,
						TotalTokens:      promptTokens + completionToks,
						CacheReadTokens:  cacheReadToks,
					},
				})
				return
			}
		}
		// The loop exits without MessageStop (e.g. a stall or transport error after
		// partial content). Nothing more is emitted; the closed channel signals EOF.
	}()

	return ch, nil
}

// streamToolAccum accumulates a tool_use block's identity and arguments across
// streaming frames.
type streamToolAccum struct {
	ID   string
	Name string
	Args string
}
