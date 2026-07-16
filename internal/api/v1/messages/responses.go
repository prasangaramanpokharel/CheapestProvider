package messages

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// responsesRequest is the OpenAI Responses API request (Codex wire_api="responses").
type responsesRequest struct {
	Model        string          `json:"model"`
	Instructions string          `json:"instructions,omitempty"`
	Input        json.RawMessage `json:"input"` // string OR array of input items
	MaxOutput    int             `json:"max_output_tokens,omitempty"`
	Temperature  *float64        `json:"temperature,omitempty"`
	TopP         *float64        `json:"top_p,omitempty"`
	Store        *bool           `json:"store,omitempty"`
	Stream       bool            `json:"stream,omitempty"`
}

type responsesInputItem struct {
	Type    string          `json:"type"`    // "message" | "function_call_output" (others ignored)
	Role    string          `json:"role"`    // user | assistant | system | developer
	Content json.RawMessage `json:"content"` // string OR array of content parts
	Output  json.RawMessage `json:"output"`  // function_call_output result (string or parts)
}

// Responses handles POST /v1/responses.
func (h Handlers) Responses(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req responsesRequest
	if err := httpx.DecodeLenient(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if req.Model == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "model is required")
		return
	}

	msgs := parseResponsesInput(req.Input)
	if len(msgs) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "input is required")
		return
	}

	resp, cerr := chat.Process(r.Context(), h.Deps, userID, provider.ChatRequest{
		Model:       req.Model,
		System:      req.Instructions,
		Messages:    msgs,
		MaxTokens:   req.MaxOutput,
		Temperature: req.Temperature,
	}, metaFrom(r))
	if cerr != nil {
		httpx.WriteError(w, cerr.Status, cerr.Code, cerr.Message)
		return
	}

	if req.Stream {
		writeResponsesStream(w, req, resp)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, responsesObject(req, resp, "completed"))
}

// parseResponsesInput accepts `input` as a bare string or an array of message
// items and returns normalized chat turns.
func parseResponsesInput(raw json.RawMessage) []provider.Message {
	if len(raw) == 0 {
		return nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		if str == "" {
			return nil
		}
		return []provider.Message{{Role: "user", Content: str}}
	}
	var items []responsesInputItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil
	}
	out := make([]provider.Message, 0, len(items))
	for _, it := range items {
		// Tool results feed back as a user turn so tool-loop requests stay valid.
		if it.Type == "function_call_output" {
			if text := textFrom(it.Output); text != "" {
				out = append(out, provider.Message{Role: "user", Content: text})
			}
			continue
		}
		if it.Type != "" && it.Type != "message" {
			continue // skip tool calls, reasoning, etc.
		}
		role := it.Role
		if role == "developer" || role == "system" {
			role = "system"
		}
		text := textFrom(it.Content)
		if text == "" {
			continue
		}
		out = append(out, provider.Message{Role: role, Content: text})
	}
	return out
}

// responsesObject builds a Responses API `response` object.
func responsesObject(req responsesRequest, resp provider.ChatResponse, status string) map[string]any {
	id := resp.ID
	if id == "" {
		id = "resp_gw"
	}
	var maxOutput any
	if req.MaxOutput > 0 {
		maxOutput = req.MaxOutput
	}
	store := true
	if req.Store != nil {
		store = *req.Store
	}
	return map[string]any{
		"id": id, "object": "response", "created_at": time.Now().Unix(),
		"status":              status,
		"error":               nil,
		"incomplete_details":  nil,
		"instructions":        req.Instructions,
		"max_output_tokens":   maxOutput,
		"model":               req.Model,
		"metadata":            map[string]any{},
		"parallel_tool_calls": true,
		"previous_response_id": nil,
		"reasoning":           map[string]any{"effort": nil, "summary": nil},
		"store":               store,
		"temperature":         req.Temperature,
		"text":                map[string]any{"format": map[string]any{"type": "text"}},
		"tool_choice":         "auto",
		"tools":               []any{},
		"top_p":               req.TopP,
		"truncation":          "disabled",
		"user":                nil,
		"output": []any{map[string]any{
			"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
			"content": []any{map[string]any{
				"type": "output_text", "text": resp.Content, "annotations": []any{},
			}},
		}},
		"output_text": resp.Content, // convenience mirror
		"usage": map[string]any{
			"input_tokens":          resp.Usage.PromptTokens,
			"input_tokens_details":  map[string]int{"cached_tokens": 0},
			"output_tokens":         resp.Usage.CompletionTokens,
			"output_tokens_details": map[string]int{"reasoning_tokens": 0},
			"total_tokens":          resp.Usage.TotalTokens,
		},
	}
}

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
	send("response.output_item.added", map[string]any{
		"type": "response.output_item.added", "output_index": 0,
		"item": map[string]any{"type": "message", "id": "msg_gw", "status": "in_progress", "role": "assistant", "content": []any{}},
	})
	send("response.content_part.added", map[string]any{
		"type": "response.content_part.added", "item_id": "msg_gw", "output_index": 0, "content_index": 0,
		"part": map[string]any{"type": "output_text", "text": "", "annotations": []any{}},
	})
	send("response.output_text.delta", map[string]any{
		"type": "response.output_text.delta", "item_id": "msg_gw", "output_index": 0, "content_index": 0,
		"delta": resp.Content,
	})
	send("response.output_text.done", map[string]any{
		"type": "response.output_text.done", "item_id": "msg_gw", "output_index": 0, "content_index": 0,
		"text": resp.Content,
	})
	send("response.content_part.done", map[string]any{
		"type": "response.content_part.done", "item_id": "msg_gw", "output_index": 0, "content_index": 0,
		"part": map[string]any{"type": "output_text", "text": resp.Content, "annotations": []any{}},
	})
	send("response.output_item.done", map[string]any{
		"type": "response.output_item.done", "output_index": 0,
		"item": map[string]any{"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
			"content": []any{map[string]any{"type": "output_text", "text": resp.Content, "annotations": []any{}}}},
	})
	send("response.completed", map[string]any{"type": "response.completed", "response": obj})
}
