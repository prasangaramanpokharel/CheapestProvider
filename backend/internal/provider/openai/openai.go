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
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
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
	// streamingClient is used only for CreateStream. A whole-request Timeout
	// would tear down a long-lived stream mid-flight, so streaming deliberately
	// uses a client with no global deadline; cancellation is driven solely by the
	// request context.
	streamingClient *http.Client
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
		streamingClient: &http.Client{Transport: httpx.PooledTransport()},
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
	Stream              bool            `json:"stream"`
	Tools               []wireTool      `json:"tools,omitempty"`
	ToolChoice          any             `json:"tool_choice,omitempty"`
	ResponseFormat      json.RawMessage `json:"response_format,omitempty"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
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

// buildChatRequest translates the normalized request into the OpenAI wire shape,
// shared by the buffered and streaming paths so they never drift apart.
func buildChatRequest(req provider.ChatRequest) chatRequest {
	msgs := make([]chatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		msgs = append(msgs, chatMessage{Role: "system", Content: req.System})
	}
	// Track all tool response IDs present in the input conversation.
	toolRespIDs := make(map[string]bool)
	for _, m := range req.Messages {
		if strings.EqualFold(m.Role, "tool") && m.ToolCallID != "" {
			toolRespIDs[m.ToolCallID] = true
		}
	}

	for _, m := range req.Messages {
		if strings.EqualFold(m.Role, "assistant") && len(msgs) > 0 && msgs[len(msgs)-1].Role == "assistant" {
			last := &msgs[len(msgs)-1]
			if m.Content != "" {
				if lastText, ok := last.Content.(string); ok && lastText != "" {
					last.Content = lastText + "\n" + fmt.Sprint(m.Content)
				} else {
					last.Content = m.Content
				}
			}
			for _, tc := range m.ToolCalls {
				last.ToolCalls = append(last.ToolCalls, wireToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: struct {
						Name      string `json:"name"`
						Arguments string `json:"arguments"`
					}{Name: tc.Name, Arguments: tc.Arguments},
				})
			}
			continue
		}

		cm := chatMessage{Role: m.Role, Content: m.Content, ToolCallID: m.ToolCallID}
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				wc := wireToolCall{ID: tc.ID, Type: "function"}
				wc.Function.Name = tc.Name
				wc.Function.Arguments = tc.Arguments
				cm.ToolCalls = append(cm.ToolCalls, wc)
			}
		}
		msgs = append(msgs, cm)
	}

	// DeepSeek and OpenAI require every tool call on an assistant turn to be answered
	// by a tool role message. If a client cancelled or dropped a tool output, synthesize
	// a placeholder result so the turn remains valid.
	finalMsgs := make([]chatMessage, 0, len(msgs))
	for _, m := range msgs {
		finalMsgs = append(finalMsgs, m)
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			for _, tc := range m.ToolCalls {
				if tc.ID != "" && !toolRespIDs[tc.ID] {
					finalMsgs = append(finalMsgs, chatMessage{
						Role:       "tool",
						ToolCallID: tc.ID,
						Content:    "tool call cancelled or unsupported",
					})
					toolRespIDs[tc.ID] = true
				}
			}
		}
	}
	msgs = finalMsgs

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
		switch req.ToolChoice {
		case "auto", "none", "required":
			toolChoice = req.ToolChoice
		default:
			toolChoice = map[string]any{
				"type":     "function",
				"function": map[string]string{"name": req.ToolChoice},
			}
		}
	}

	var rf json.RawMessage
	if len(req.ResponseFormat) > 0 {
		rf = req.ResponseFormat
	}

	return chatRequest{
		Model:               req.Model,
		Messages:            msgs,
		MaxCompletionTokens: req.MaxTokens,
		Temperature:         req.Temperature,
		Tools:               tools,
		ToolChoice:          toolChoice,
		ResponseFormat:      rf,
		ReasoningEffort:     req.ReasoningEffort,
	}
}

// CreateMessage translates the normalized request to OpenAI, calls the API, and
// translates the response back.
func (c *Client) CreateMessage(ctx context.Context, req provider.ChatRequest) (provider.ChatResponse, error) {
	body, err := json.Marshal(buildChatRequest(req))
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
		Reasoning:    choice.Message.ReasoningContent,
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

// streamChunk is one frame of an OpenAI Chat Completions SSE stream.
type streamChunk struct {
	ID      string `json:"id"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int            `json:"index"`
		Delta        streamDelta    `json:"delta"`
		FinishReason *string        `json:"finish_reason"`
		Logprobs     json.RawMessage `json:"logprobs"`
	} `json:"choices"`
	// The final frame carries cumulative usage (when the upstream reports it).
	Usage *chatResponseUsage `json:"usage"`
}

// streamDelta is the per-frame delta payload.
type streamDelta struct {
	Role             string        `json:"role"`
	Content          string        `json:"content"`
	ReasoningContent string        `json:"reasoning_content"`
	ToolCalls        []wireToolCall `json:"tool_calls"`
}

// chatResponseUsage mirrors the usage object already embedded in chatResponse so
// the stream's terminal frame can reuse the same shape.
type chatResponseUsage struct {
	PromptTokens        int `json:"prompt_tokens"`
	CompletionTokens    int `json:"completion_tokens"`
	TotalTokens         int `json:"total_tokens"`
	PromptTokensDetails struct {
		CachedTokens int `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

// CreateStream opens a streaming upstream request and forwards every delta as a
// StreamEvent on the returned channel. The channel is closed when the stream
// ends (data: [DONE] or the connection closes); ctx cancellation aborts the call.
func (c *Client) CreateStream(ctx context.Context, req provider.ChatRequest) (<-chan provider.StreamEvent, error) {
	wire := buildChatRequest(req)
	wire.Stream = true
	body, err := json.Marshal(wire)
	if err != nil {
		return nil, fmt.Errorf("%s: marshal request: %w", c.name, err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+c.completionsPath, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%s: build request: %w", c.name, err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("Accept", "text/event-stream")

	resp, err := c.streamingClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("%s: request failed: %w", c.name, err)
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
		msg := http.StatusText(resp.StatusCode)
		var perr struct {
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &perr) == nil && perr.Error != nil && perr.Error.Message != "" {
			msg = perr.Error.Message
		}
		log.Printf("[openai-provider] %s stream error (status %d): %s | wire request body: %s", c.name, resp.StatusCode, msg, string(body))
		return nil, fmt.Errorf("%s: api error (status %d): %s", c.name, resp.StatusCode, msg)
	}

	ch := make(chan provider.StreamEvent)
	go c.readStream(ctx, resp, ch)
	return ch, nil
}

// readStream parses the SSE body and pushes normalized deltas onto ch, closing
// it on completion or error. Tool-call arguments arrive as fragments across
// frames, so they are accumulated frame-to-frame until finish; the completed
// call is emitted as a single ToolCall with the full arguments.
func (c *Client) readStream(ctx context.Context, resp *http.Response, ch chan<- provider.StreamEvent) {
	defer resp.Body.Close()
	defer close(ch)

	sc := bufio.NewScanner(resp.Body)
	// Tokens/JSON arguments can arrive as large single frames; give the scanner
	// headroom well beyond the default 64 KiB token limit.
	sc.Buffer(make([]byte, 64*1024), maxResponseBytes)

	// toolFrames accumulates per-index tool-call fragments across frames.
	toolFrames := make(map[int]*toolAccum)

	emit := func(ev provider.StreamEvent) {
		select {
		case ch <- ev:
		case <-ctx.Done():
		}
	}

	for {
		if err := ctx.Err(); err != nil {
			return
		}
		if !sc.Scan() {
			return
		}
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return
		}
		if data == "" {
			continue
		}

		var chunk streamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue // malformed frame: skip rather than abort the stream
		}

		// Forward text/reasoning deltas live as they arrive.
		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta
			if delta.Content != "" {
				emit(provider.StreamEvent{Text: delta.Content})
			}
			if delta.ReasoningContent != "" {
				emit(provider.StreamEvent{Reasoning: delta.ReasoningContent})
			}

			// Accumulate tool-call argument fragments.
			for _, tc := range delta.ToolCalls {
				acc, ok := toolFrames[tc.Index]
				if !ok || acc == nil {
					acc = &toolAccum{ID: tc.ID, Name: tc.Function.Name}
					toolFrames[tc.Index] = acc
				}
				if tc.ID != "" {
					acc.ID = tc.ID
				}
				if tc.Function.Name != "" {
					acc.Name = tc.Function.Name
				}
				acc.Arguments += tc.Function.Arguments
			}
		}

		// Terminal frame: finish_reason or cumulative usage.
		done := false
		var finishReason string
		if len(chunk.Choices) > 0 && chunk.Choices[0].FinishReason != nil {
			finishReason = *chunk.Choices[0].FinishReason
			done = true
		}
		if chunk.Usage != nil {
			done = true
		}

		if done {
			// Flush completed tool calls before the terminal event.
			for i := 0; i < len(toolFrames); i++ {
				acc, ok := toolFrames[i]
				if !ok || (!acc.Emitted && acc.Name == "") {
					continue
				}
				id := acc.ID
				if id == "" {
					id = fmt.Sprintf("call_gw_%d", i)
				}
				args := acc.Arguments
				if !json.Valid([]byte(args)) || len(args) == 0 {
					args = "{}"
				}
				emit(provider.StreamEvent{ToolCall: &provider.ToolCall{ID: id, Name: acc.Name, Arguments: args}})
				acc.Emitted = true
			}
			usage := provider.Usage{}
			if chunk.Usage != nil {
				usage = provider.Usage{
					PromptTokens:     chunk.Usage.PromptTokens,
					CompletionTokens: chunk.Usage.CompletionTokens,
					TotalTokens:      chunk.Usage.TotalTokens,
					CacheReadTokens:  chunk.Usage.PromptTokensDetails.CachedTokens,
				}
			}
			// The client always sees the requested model slug, never the upstream name.
			emit(provider.StreamEvent{Done: true, FinishReason: finishReason, Usage: usage})
			return
		}
	}
}

// toolAccum accumulates tool-call argument fragments across stream frames.
type toolAccum struct {
	ID        string
	Name      string
	Arguments string
	Emitted   bool
}
