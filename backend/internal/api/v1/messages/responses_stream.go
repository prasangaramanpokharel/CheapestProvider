package messages

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// writeResponsesStream replays the live provider stream as the Responses SSE
// event sequence Codex consumes, with an incrementing sequence_number on every
// event. It accumulates text and tool calls so the terminal item/completed
// events carry the full assembled output.
func writeResponsesStream(w http.ResponseWriter, r *http.Request, d *core.Deps, userID string, req responsesRequest, chatReq provider.ChatRequest, meta chat.Meta) {
	sctx, cancel := streamCtx(r, d)
	defer cancel()

	st, cerr := chat.ProcessStream(sctx, d, userID, chatReq, meta)
	if cerr != nil {
		httpx.WriteError(w, cerr.Status, cerr.Code, cerr.Message)
		return
	}
	f, ok := prepareSSE(w)
	if !ok {
		st.Settle(sctx, provider.ChatResponse{Model: chatReq.Model})
		return
	}

	inProgress := responsesObject(req, provider.ChatResponse{ID: "resp_gw"}, "in_progress")
	seq := 0
	send := func(event string, v map[string]any) {
		v["sequence_number"] = seq
		seq++
		sseEvent(w, f, event, v)
	}

	send("response.created", map[string]any{"type": "response.created", "response": inProgress})
	send("response.in_progress", map[string]any{"type": "response.in_progress", "response": inProgress})

	// Text message item, opened lazily on first text delta so tool-only turns
	// never emit a stray empty message.
	textIdx, itemOpen := 0, false
	var sb strings.Builder
	oi := 0 // running output index across text + tool items
	var fReason string
	var toolCalls []provider.ToolCall
	var finalUsage provider.Usage
	seenDone := false // set when the upstream stream reports a terminal event

	openMessage := func() {
		if itemOpen {
			return
		}
		itemOpen = true
		send("response.output_item.added", map[string]any{
			"type": "response.output_item.added", "output_index": oi,
			"item": map[string]any{"type": "message", "id": "msg_gw", "status": "in_progress", "role": "assistant", "content": []any{}},
		})
		send("response.content_part.added", map[string]any{
			"type": "response.content_part.added", "item_id": "msg_gw", "output_index": oi, "content_index": 0,
			"part": map[string]any{"type": "output_text", "text": "", "annotations": []any{}},
		})
	}

	for ev := range st.Events {
		if ev.Text != "" {
			openMessage()
			sb.WriteString(ev.Text)
			send("response.output_text.delta", map[string]any{
				"type": "response.output_text.delta", "item_id": "msg_gw", "output_index": oi, "content_index": 0,
				"delta": ev.Text,
			})
		}
		if ev.ToolCall != nil {
			tc := ev.ToolCall
			toolCalls = append(toolCalls, *tc)
			callID := toolCallID(tc.ID, oi)
			itemID := fmt.Sprintf("fc_gw_%d", oi)
			args := toolArgs(tc.Arguments)
			send("response.output_item.added", map[string]any{
				"type": "response.output_item.added", "output_index": oi,
				"item": map[string]any{"type": "function_call", "id": itemID, "call_id": callID, "name": tc.Name, "arguments": ""},
			})
			send("response.function_call_arguments.delta", map[string]any{
				"type": "response.function_call_arguments.delta", "item_id": itemID, "output_index": oi, "delta": args,
			})
			send("response.function_call_arguments.done", map[string]any{
				"type": "response.function_call_arguments.done", "item_id": itemID, "output_index": oi, "arguments": args,
			})
			send("response.output_item.done", map[string]any{
				"type": "response.output_item.done", "output_index": oi,
				"item": map[string]any{"type": "function_call", "id": itemID, "status": "completed",
					"call_id": callID, "name": tc.Name, "arguments": args},
			})
			oi++
		}
		if ev.Done {
			seenDone = true
			finalUsage = ev.Usage
			fReason = ev.FinishReason
		}
	}

	// The upstream channel closed without ever emitting a terminal Done event.
	// This is an incomplete stream (provider dropped the connection, cancelled
	// mid-response, or failed after headers were committed). Billing still runs
	// with whatever tokens streamed, and we surface the truncation to the client
	// explicitly instead of pretending the response completed cleanly.
	if !seenDone {
		d.Logger.Warn("responses stream ended without a terminal Done event",
			"model", req.Model, "text_tokens", len(sb.String()))
		if itemOpen {
			send("response.output_text.done", map[string]any{
				"type": "response.output_text.done", "item_id": "msg_gw", "output_index": textIdx, "content_index": 0,
				"text": sb.String(),
			})
			send("response.content_part.done", map[string]any{
				"type": "response.content_part.done", "item_id": "msg_gw", "output_index": textIdx, "content_index": 0,
				"part": map[string]any{"type": "output_text", "text": sb.String(), "annotations": []any{}},
			})
			send("response.output_item.done", map[string]any{
				"type": "response.output_item.done", "output_index": textIdx,
				"item": map[string]any{"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
					"content": []any{map[string]any{"type": "output_text", "text": sb.String(), "annotations": []any{}}}},
			})
			oi++
		}
		incomplete := responsesObject(req, provider.ChatResponse{
			ID: "resp_gw", Content: sb.String(), Usage: finalUsage,
		}, "incomplete")
		incomplete["incomplete_details"] = map[string]any{"reason": "max_output_tokens"}
		incomplete["error"] = map[string]any{
			"code":    "stream_interrupted",
			"type":    "incomplete_stream",
			"message": "the upstream stream ended before completion; please retry",
		}
		send("response.completed", map[string]any{"type": "response.completed", "response": incomplete})
		// Truncated stream: no FinishReason, so streamAttempt will not cache the
		// partial answer. Billing still runs with whatever tokens streamed.
		if err := st.Settle(sctx, provider.ChatResponse{
			Model: chatReq.Model, Content: sb.String(), Usage: finalUsage,
		}); err != nil {
			d.Logger.Error("responses stream settle failed after incomplete close", "error", err)
		}
		return
	}

	// Close the message item with the full accumulated text, if one was opened.
	if itemOpen {
		text := sb.String()
		send("response.output_text.done", map[string]any{
			"type": "response.output_text.done", "item_id": "msg_gw", "output_index": textIdx, "content_index": 0,
			"text": text,
		})
		send("response.content_part.done", map[string]any{
			"type": "response.content_part.done", "item_id": "msg_gw", "output_index": textIdx, "content_index": 0,
			"part": map[string]any{"type": "output_text", "text": text, "annotations": []any{}},
		})
		send("response.output_item.done", map[string]any{
			"type": "response.output_item.done", "output_index": textIdx,
			"item": map[string]any{"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": text, "annotations": []any{}}}},
		})
		oi++
	}

	completed := responsesObject(req, provider.ChatResponse{
		ID: "resp_gw", Content: sb.String(),
		FinishReason: fReason, Usage: finalUsage,
	}, "completed")
	send("response.completed", map[string]any{"type": "response.completed", "response": completed})

	st.Settle(sctx, provider.ChatResponse{
		Model: chatReq.Model, Content: sb.String(),
		FinishReason: fReason, ToolCalls: toolCalls, Usage: finalUsage,
	})
}
