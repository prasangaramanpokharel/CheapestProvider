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
	Tools        []responsesTool `json:"tools,omitempty"`
	ToolChoice   json.RawMessage `json:"tool_choice,omitempty"`
}

// responsesTool is a Responses-API function tool. Unlike Chat Completions the
// name/description/parameters sit flat on the item, not nested under "function".
type responsesTool struct {
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
}

type responsesInputItem struct {
	Type    string          `json:"type"`    // "message" | "function_call" | "function_call_output"
	Role    string          `json:"role"`    // user | assistant | system | developer
	Content json.RawMessage `json:"content"` // string OR array of content parts
	Output  json.RawMessage `json:"output"`  // function_call_output result (string or parts)
	// function_call fields (replayed assistant tool call).
	CallID    string `json:"call_id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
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
		Tools:       responsesTools(req.Tools),
		ToolChoice:  responsesToolChoice(req.ToolChoice),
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
		// A replayed assistant tool call becomes an assistant turn with ToolCalls.
		if it.Type == "function_call" {
			args := it.Arguments
			if args == "" {
				args = "{}"
			}
			out = append(out, provider.Message{
				Role: "assistant",
				ToolCalls: []provider.ToolCall{
					{ID: it.CallID, Name: it.Name, Arguments: args},
				},
			})
			continue
		}
		// Tool results feed back as a "tool" turn keyed by the call_id.
		if it.Type == "function_call_output" {
			out = append(out, provider.Message{
				Role: "tool", ToolCallID: it.CallID, Content: textFrom(it.Output),
			})
			continue
		}
		if it.Type != "" && it.Type != "message" {
			continue // skip reasoning, etc.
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

// responsesTools maps Responses-API function tools to provider-neutral tools.
func responsesTools(in []responsesTool) []provider.Tool {
	out := make([]provider.Tool, 0, len(in))
	for _, t := range in {
		if t.Type != "" && t.Type != "function" {
			continue // skip built-in tools (web_search, etc.)
		}
		out = append(out, provider.Tool{
			Name: t.Name, Description: t.Description, Parameters: t.Parameters,
		})
	}
	return out
}

// responsesToolChoice normalizes tool_choice (string or {"type":"function",
// "name":...}) to the token the adapter forwards.
func responsesToolChoice(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var obj struct {
		Type string `json:"type"`
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Name != "" {
		return obj.Name
	}
	return ""
}

// responsesOutput builds the `output` item array: a message item when there is
// text, plus a function_call item per tool call the model emitted.
func responsesOutput(resp provider.ChatResponse) []any {
	out := make([]any, 0, 1+len(resp.ToolCalls))
	if resp.Content != "" || len(resp.ToolCalls) == 0 {
		out = append(out, map[string]any{
			"type": "message", "id": "msg_gw", "status": "completed", "role": "assistant",
			"content": []any{map[string]any{
				"type": "output_text", "text": resp.Content, "annotations": []any{},
			}},
		})
	}
	for i, tc := range resp.ToolCalls {
		args := tc.Arguments
		if args == "" {
			args = "{}"
		}
		callID := tc.ID
		if callID == "" {
			callID = fmt.Sprintf("call_gw_%d", i)
		}
		out = append(out, map[string]any{
			"type": "function_call", "id": fmt.Sprintf("fc_gw_%d", i), "status": "completed",
			"call_id": callID, "name": tc.Name, "arguments": args,
		})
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
		"tools":               responsesToolsEcho(req.Tools),
		"top_p":               req.TopP,
		"truncation":          "disabled",
		"user":                nil,
		"output":              responsesOutput(resp),
		"output_text":         resp.Content, // convenience mirror
		"usage": map[string]any{
			"input_tokens":          resp.Usage.PromptTokens,
			"input_tokens_details":  map[string]int{"cached_tokens": 0},
			"output_tokens":         resp.Usage.CompletionTokens,
			"output_tokens_details": map[string]int{"reasoning_tokens": 0},
			"total_tokens":          resp.Usage.TotalTokens,
		},
	}
}

// responsesToolsEcho reflects the request's tools back on the response object, as
// the Responses API does. Empty slice (not nil) keeps the JSON as [].
func responsesToolsEcho(in []responsesTool) []any {
	out := make([]any, 0, len(in))
	for _, t := range in {
		typ := t.Type
		if typ == "" {
			typ = "function"
		}
		out = append(out, map[string]any{
			"type": typ, "name": t.Name, "description": t.Description, "parameters": t.Parameters,
		})
	}
	return out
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
		send("response.output_text.delta", map[string]any{
			"type": "response.output_text.delta", "item_id": "msg_gw", "output_index": idx, "content_index": 0,
			"delta": resp.Content,
		})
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
