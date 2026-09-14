package messages

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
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
	chatReq := provider.ChatRequest{
		Model:        req.Model,
		System:       textFrom(req.System),
		Messages:     msgs,
		MaxTokens:    req.MaxTokens,
		Temperature:  req.Temperature,
		Tools:        toProviderTools(req.Tools),
		ToolChoice:   toolChoiceString(req.ToolChoice),
		VisionImages: images,
	}
	if req.Stream {
		writeAnthropicStream(w, r, h.Deps, userID, chatReq, metaFrom(r))
		return
	}
	resp, cerr := chat.Process(r.Context(), h.Deps, userID, chatReq, metaFrom(r))
	if cerr != nil {
		writeAnthropicError(w, cerr.Status, anthropicErrorType(cerr.Code), cerr.Message)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, messageResponse{
		ID: resp.ID, Type: "message", Role: "assistant", Model: servedModel(req.Model, resp),
		Content:    anthropicContent(resp),
		StopReason: stopReason(resp.FinishReason),
		Usage: usageBlock{
			InputTokens:              resp.Usage.PromptTokens,
			OutputTokens:             resp.Usage.CompletionTokens,
			CacheCreationInputTokens: resp.Usage.CacheWriteTokens,
			CacheReadInputTokens:     resp.Usage.CacheReadTokens,
		},
	})
}

// anthropicContent builds the response content blocks: an optional thinking block,
// a text block (when there is text), followed by one tool_use block per tool call.
func anthropicContent(resp provider.ChatResponse) []contentBlock {
	blocks := make([]contentBlock, 0, 2+len(resp.ToolCalls))
	if resp.Reasoning != "" {
		blocks = append(blocks, contentBlock{Type: "thinking", Thinking: resp.Reasoning})
	}
	if resp.Content != "" || len(resp.ToolCalls) == 0 {
		blocks = append(blocks, contentBlock{Type: "text", Text: resp.Content})
	}
	for i, tc := range resp.ToolCalls {
		blocks = append(blocks, contentBlock{
			Type: "tool_use", ID: toolCallID(tc.ID, i), Name: tc.Name,
			Input: json.RawMessage(toolArgs(tc.Arguments)),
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

// writeAnthropicStream replays the live provider stream as the Anthropic SSE
// sequence (message_start → content_block_* → message_delta → message_stop).
func writeAnthropicStream(w http.ResponseWriter, r *http.Request, d *core.Deps, userID string, req provider.ChatRequest, meta chat.Meta) {
	sctx, cancel := streamCtx(r, d)
	defer cancel()

	st, cerr := chat.ProcessStream(sctx, d, userID, req, meta)
	if cerr != nil {
		writeAnthropicError(w, cerr.Status, anthropicErrorType(cerr.Code), cerr.Message)
		return
	}
	f, ok := prepareSSE(w)
	if !ok {
		st.Settle(sctx, provider.ChatResponse{Model: req.Model})
		return
	}
	send := func(event string, v any) {
		sseEvent(w, f, event, v)
	}

	send("message_start", map[string]any{
		"type": "message_start",
		"message": map[string]any{
			"id": "msg_gw", "type": "message", "role": "assistant", "model": req.Model,
			"content": []any{}, "stop_reason": nil, "stop_sequence": nil,
			"usage": map[string]int{"input_tokens": 0, "output_tokens": 0},
		},
	})
	send("ping", map[string]any{"type": "ping"})

	// Track whether a text block is open so its close lands after the last delta.
	// finalUsage carries the provider's terminal usage (input + output + cache
	// reads) so billing logs real token counts instead of just output tokens.
	// textContent accumulates the streamed text so the stream cache can persist
	// the full completion on a clean terminal event.
	thinkingIdx, thinkingOpen := 0, false
	textIdx, textOpen := 0, false
	toolIdx := 1
	var outTok int
	var fReason string
	var textContent strings.Builder
	var toolCalls []provider.ToolCall
	finalUsage := provider.Usage{}
	seenDone := false // set when the upstream stream reports a terminal event

	for ev := range st.Events {
		if ev.Reasoning != "" {
			if !thinkingOpen {
				send("content_block_start", map[string]any{
					"type": "content_block_start", "index": thinkingIdx,
					"content_block": map[string]any{"type": "thinking", "thinking": ""},
				})
				thinkingOpen = true
			}
			send("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": thinkingIdx,
				"delta": map[string]any{"type": "thinking_delta", "thinking": ev.Reasoning},
			})
		}
		if ev.Text != "" {
			if thinkingOpen {
				send("content_block_stop", map[string]any{"type": "content_block_stop", "index": thinkingIdx})
				thinkingOpen = false
				textIdx = thinkingIdx + 1
				toolIdx = textIdx + 1
			}
			if !textOpen {
				send("content_block_start", map[string]any{
					"type": "content_block_start", "index": textIdx,
					"content_block": map[string]any{"type": "text", "text": ""},
				})
				textOpen = true
			}
			textContent.WriteString(ev.Text)
			send("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": textIdx,
				"delta": map[string]any{"type": "text_delta", "text": ev.Text},
			})
		}
		if ev.ToolCall != nil {
			if thinkingOpen {
				send("content_block_stop", map[string]any{"type": "content_block_stop", "index": thinkingIdx})
				thinkingOpen = false
				textIdx = thinkingIdx + 1
				toolIdx = textIdx + 1
			}
			tc := ev.ToolCall
			idx := toolIdx
			toolCalls = append(toolCalls, *tc)
			send("content_block_start", map[string]any{
				"type": "content_block_start", "index": idx,
				"content_block": map[string]any{"type": "tool_use", "id": toolCallID(tc.ID, idx-1), "name": tc.Name, "input": map[string]any{}},
			})
			send("content_block_delta", map[string]any{
				"type": "content_block_delta", "index": idx,
				"delta": map[string]any{"type": "input_json_delta", "partial_json": toolArgs(tc.Arguments)},
			})
			send("content_block_stop", map[string]any{"type": "content_block_stop", "index": idx})
			toolIdx++
		}
		if ev.Done {
			seenDone = true
			finalUsage = ev.Usage
			outTok = ev.Usage.CompletionTokens
			fReason = stopReason(ev.FinishReason)
		}
	}
	if thinkingOpen {
		send("content_block_stop", map[string]any{"type": "content_block_stop", "index": thinkingIdx})
	}
	if textOpen {
		send("content_block_stop", map[string]any{"type": "content_block_stop", "index": textIdx})
	}
	// The upstream stream closed without a terminal Done event. Don't report a
	// clean end_turn: surface a non-normal stop_reason so the client knows the
	// response was truncated instead of trusting a half-complete turn.
	if !seenDone {
		d.Logger.Warn("anthropic stream ended without a terminal Done event",
			"model", req.Model)
		fReason = "max_tokens" // closest valid "turn did not finish on its own" signal
	}
	msgDeltaUsage := map[string]int{"output_tokens": outTok}
	if finalUsage.CacheWriteTokens > 0 {
		msgDeltaUsage["cache_creation_input_tokens"] = finalUsage.CacheWriteTokens
	}
	if finalUsage.CacheReadTokens > 0 {
		msgDeltaUsage["cache_read_input_tokens"] = finalUsage.CacheReadTokens
	}
	send("message_delta", map[string]any{
		"type":  "message_delta",
		"delta": map[string]any{"stop_reason": fReason, "stop_sequence": nil},
		"usage": msgDeltaUsage,
	})
	send("message_stop", map[string]any{"type": "message_stop"})

	// Pass the full completion to Settle so the stream cache can persist it. A
	// truncated stream (no terminal Done) gets an empty FinishReason, which tells
	// Settle not to cache a partial answer.
	settleResp := provider.ChatResponse{
		Model: req.Model, Content: textContent.String(), ToolCalls: toolCalls,
		Usage: finalUsage,
	}
	if seenDone {
		settleResp.FinishReason = fReason
	}
	st.Settle(sctx, settleResp)
}
