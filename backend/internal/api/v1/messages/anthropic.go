package messages

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// Anthropic handles POST /v1/messages — the Anthropic-wire-compatible endpoint
// (Claude Code / Anthropic SDK with only a base URL + API key change).
func (h Handlers) Anthropic(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req createMessageRequest
	if err := httpx.DecodeLenient(r, &req); err != nil {
		writeAnthropicError(w, http.StatusBadRequest, "invalid_request_error", "invalid JSON body")
		return
	}
	if req.Model == "" || len(req.Messages) == 0 {
		writeAnthropicError(w, http.StatusBadRequest, "invalid_request_error", "model and messages are required")
		return
	}

	msgs, images := toProviderMessages(req.Messages)
	resp, cerr := chat.Process(r.Context(), h.Deps, userID, provider.ChatRequest{
		Model:        req.Model,
		System:       textFrom(req.System),
		Messages:     msgs,
		MaxTokens:    req.MaxTokens,
		Temperature:  req.Temperature,
		Tools:        toProviderTools(req.Tools),
		ToolChoice:   toolChoiceString(req.ToolChoice),
		VisionImages: images,
	}, metaFrom(r))
	if cerr != nil {
		writeAnthropicError(w, cerr.Status, anthropicErrorType(cerr.Code), cerr.Message)
		return
	}

	if req.Stream {
		writeAnthropicStream(w, req.Model, resp)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, messageResponse{
		ID: resp.ID, Type: "message", Role: "assistant", Model: servedModel(req.Model, resp),
		Content:    anthropicContent(resp),
		StopReason: stopReason(resp.FinishReason),
		Usage:      usageBlock{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens},
	})
}

// anthropicContent builds the response content blocks: a text block (when there
// is text) followed by one tool_use block per tool call the model emitted.
func anthropicContent(resp provider.ChatResponse) []contentBlock {
	blocks := make([]contentBlock, 0, 1+len(resp.ToolCalls))
	if resp.Content != "" || len(resp.ToolCalls) == 0 {
		blocks = append(blocks, contentBlock{Type: "text", Text: resp.Content})
	}
	for _, tc := range resp.ToolCalls {
		input := json.RawMessage(tc.Arguments)
		if len(input) == 0 {
			input = json.RawMessage("{}")
		}
		blocks = append(blocks, contentBlock{
			Type: "tool_use", ID: tc.ID, Name: tc.Name, Input: input,
		})
	}
	return blocks
}

// stopReason maps a provider finish reason to Anthropic's stop_reason values.
func stopReason(finish string) string {
	switch finish {
	case "length":
		return "max_tokens"
	case "tool_calls":
		return "tool_use"
	default:
		return "end_turn"
	}
}

// anthropicErrorType maps gateway error codes to Anthropic error types.
func anthropicErrorType(code string) string {
	switch code {
	case "bad_request", "model_disabled":
		return "invalid_request_error"
	case "insufficient_funds":
		return "billing_error"
	case "provider_error", "provider_unavailable":
		return "api_error"
	default:
		return "api_error"
	}
}

// writeAnthropicError emits the Anthropic error envelope:
// {"type":"error","error":{"type","message"}}.
func writeAnthropicError(w http.ResponseWriter, status int, errType, msg string) {
	httpx.WriteJSON(w, status, map[string]any{
		"type":  "error",
		"error": map[string]string{"type": errType, "message": msg},
	})
}

// writeAnthropicStream emits the full response as an Anthropic SSE sequence.
func writeAnthropicStream(w http.ResponseWriter, model string, resp provider.ChatResponse) {
	model = servedModel(model, resp)
	f, ok := prepareSSE(w)
	if !ok {
		return
	}
	id := resp.ID
	if id == "" {
		id = "msg_gw"
	}
	send := func(event string, v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		f.Flush()
	}

	send("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id": id, "type": "message", "role": "assistant", "model": model,
			"content": []any{}, "stop_reason": nil, "stop_sequence": nil,
			"usage": map[string]int{"input_tokens": resp.Usage.PromptTokens, "output_tokens": 0},
		},
	})
	send("ping", map[string]any{"type": "ping"})

	// Text block first (index 0), then one tool_use block per tool call.
	idx := 0
	if resp.Content != "" || len(resp.ToolCalls) == 0 {
		send("content_block_start", map[string]any{
			"type": "content_block_start", "index": idx,
			"content_block": map[string]any{"type": "text", "text": ""},
		})
		for _, chunk := range wordChunks(resp.Content) {
			send("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": idx,
				"delta": map[string]any{"type": "text_delta", "text": chunk},
			})
		}
		send("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
		idx++
	}
	for _, tc := range resp.ToolCalls {
		args := tc.Arguments
		if args == "" {
			args = "{}"
		}
		send("content_block_start", map[string]any{
			"type": "content_block_start", "index": idx,
			"content_block": map[string]any{"type": "tool_use", "id": tc.ID, "name": tc.Name, "input": map[string]any{}},
		})
		send("content_block_delta", map[string]any{
			"type": "content_block_delta", "index": idx,
			"delta": map[string]any{"type": "input_json_delta", "partial_json": args},
		})
		send("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
		idx++
	}
	send("message_delta", map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": stopReason(resp.FinishReason), "stop_sequence": nil},
		"usage": map[string]int{"output_tokens": resp.Usage.CompletionTokens},
	})
	send("message_stop", map[string]any{"type": "message_stop"})
}
