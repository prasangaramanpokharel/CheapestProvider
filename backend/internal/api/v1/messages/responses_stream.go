package messages

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/prasanga/ai-gateway/internal/provider"
)

// writeResponsesStream emits the Responses SSE event sequence Codex consumes,
// with an incrementing sequence_number on every event.
func writeResponsesStream(w http.ResponseWriter, req responsesRequest, resp provider.ChatResponse) {
	f, ok := prepareSSE(w)
	if !ok {
		return
	}
	obj := responsesObject(req, resp, "completed")
	inProgress := responsesObject(req, provider.ChatResponse{ID: resp.ID}, "in_progress")

	seq := 0
	send := func(event string, v map[string]any) {
		v["sequence_number"] = seq
		seq++
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
		f.Flush()
	}

	send("response.created", map[string]any{"type": "response.created", "response": inProgress})
	send("response.in_progress", map[string]any{"type": "response.in_progress", "response": inProgress})

	// Emit a text message item unless the turn is tool-calls only.
	idx := 0
	if resp.Content != "" || len(resp.ToolCalls) == 0 {
		send("response.output_item.added", map[string]any{
			"type": "response.output_item.added", "output_index": idx,
			"item": map[string]any{"type": "message", "id": "msg_gw", "status": "in_progress", "role": "assistant", "content": []any{}},
		})
		send("response.content_part.added", map[string]any{
			"type": "response.content_part.added", "item_id": "msg_gw", "output_index": idx, "content_index": 0,
			"part": map[string]any{"type": "output_text", "text": "", "annotations": []any{}},
		})
		for _, w := range wordChunks(resp.Content) {
			send("response.output_text.delta", map[string]any{
				"type": "response.output_text.delta", "item_id": "msg_gw", "output_index": idx, "content_index": 0,
				"delta": w,
			})
		}
		send("response.output_text.done", map[string]any{
			"type": "response.output_text.done", "item_id": "msg_gw", "output_index": idx, "content_index": 0,
			"text": resp.Content,
		})
		send("response.content_part.done", map[string]any{
			"type": "response.content_part.done", "item_id": "msg_gw", "output_index": idx, "content_index": 0,
			"part": map[string]any{"type": "output_text", "text": resp.Content, "annotations": []any{}},
		})
		send("response.output_item.done", map[string]any{
			"type": "response.output_item.done", "output_index": idx,
			"item": map[string]any{"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
				"content": []any{map[string]any{"type": "output_text", "text": resp.Content, "annotations": []any{}}}},
		})
		idx++
	}

	// One function_call item per tool call, with an arguments delta/done pair.
	for i, tc := range resp.ToolCalls {
		args := tc.Arguments
		if args == "" {
			args = "{}"
		}
		callID := tc.ID
		if callID == "" {
			callID = fmt.Sprintf("call_gw_%d", i)
		}
		itemID := fmt.Sprintf("fc_gw_%d", i)
		fcItem := map[string]any{
			"type": "function_call", "id": itemID, "call_id": callID, "name": tc.Name, "arguments": "",
		}
		send("response.output_item.added", map[string]any{
			"type": "response.output_item.added", "output_index": idx, "item": fcItem,
		})
		send("response.function_call_arguments.delta", map[string]any{
			"type": "response.function_call_arguments.delta", "item_id": itemID, "output_index": idx, "delta": args,
		})
		send("response.function_call_arguments.done", map[string]any{
			"type": "response.function_call_arguments.done", "item_id": itemID, "output_index": idx, "arguments": args,
		})
		send("response.output_item.done", map[string]any{
			"type": "response.output_item.done", "output_index": idx,
			"item": map[string]any{"type": "function_call", "id": itemID, "status": "completed",
				"call_id": callID, "name": tc.Name, "arguments": args},
		})
		idx++
	}

	send("response.completed", map[string]any{"type": "response.completed", "response": obj})
}
