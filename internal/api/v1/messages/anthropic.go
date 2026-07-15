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

	resp, cerr := chat.Process(r.Context(), h.Deps, userID, provider.ChatRequest{
		Model:       req.Model,
		System:      textFrom(req.System),
		Messages:    toProviderMessages(req.Messages),
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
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
		ID: resp.ID, Type: "message", Role: "assistant", Model: req.Model,
		Content:    []contentBlock{{Type: "text", Text: resp.Content}},
		StopReason: stopReason(resp.FinishReason),
		Usage:      usageBlock{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens},
	})
}

// stopReason maps a provider finish reason to Anthropic's stop_reason values.
func stopReason(finish string) string {
	if finish == "length" {
		return "max_tokens"
	}
	return "end_turn"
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
	send("content_block_start", map[string]any{
		"type": "content_block_start", "index": 0,
		"content_block": map[string]any{"type": "text", "text": ""},
	})
	send("content_block_delta", map[string]any{
		"type": "content_block_delta", "index": 0,
		"delta": map[string]any{"type": "text_delta", "text": resp.Content},
	})
	send("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
	send("message_delta", map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": stopReason(resp.FinishReason), "stop_sequence": nil},
		"usage": map[string]int{"output_tokens": resp.Usage.CompletionTokens},
	})
	send("message_stop", map[string]any{"type": "message_stop"})
}
