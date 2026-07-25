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
		// The Responses API emits parallel calls as consecutive function_call items;
		// chat/completions requires them merged into one assistant message so each
		// tool result that follows still answers a call in the latest turn.
		if it.Type == "function_call" {
			args := it.Arguments
			if args == "" {
				args = "{}"
			}
			tc := provider.ToolCall{ID: it.CallID, Name: it.Name, Arguments: args}
			if n := len(out); n > 0 && out[n-1].Role == "assistant" && len(out[n-1].ToolCalls) > 0 {
				out[n-1].ToolCalls = append(out[n-1].ToolCalls, tc)
				continue
			}
			out = append(out, provider.Message{Role: "assistant", ToolCalls: []provider.ToolCall{tc}})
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

// responsesTools maps Responses-API tools to provider-neutral tools.
// Built-in tools (web_search, code_interpreter, etc.) that the upstream
// provider's Chat Completions API does not support are converted to callable
// function tools so the model can invoke them; the client executes the actual
// tool call and feeds results back.
func responsesTools(in []responsesTool) []provider.Tool {
	out := make([]provider.Tool, 0, len(in))
	for _, t := range in {
		if t.Type != "" && t.Type != "function" {
			name := t.Name
			if name == "" {
				name = t.Type
			}
			out = append(out, provider.Tool{
				Type:        "function",
				Name:        name,
				Description: t.Description,
				Parameters:  t.Parameters,
			})
			continue
		}
		if t.Name == "" {
			continue
		}
		out = append(out, provider.Tool{
			Type: "function", Name: t.Name, Description: t.Description, Parameters: t.Parameters,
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
		"status":               status,
		"error":                nil,
		"incomplete_details":   nil,
		"instructions":         req.Instructions,
		"max_output_tokens":    maxOutput,
		"model":                servedModel(req.Model, resp),
		"metadata":             map[string]any{},
		"parallel_tool_calls":  true,
		"previous_response_id": nil,
		"reasoning":            map[string]any{"effort": nil, "summary": nil},
		"store":                store,
		"temperature":          req.Temperature,
		"text":                 map[string]any{"format": map[string]any{"type": "text"}},
		"tool_choice":          "auto",
		"tools":                responsesToolsEcho(req.Tools),
		"top_p":                req.TopP,
		"truncation":           "disabled",
		"user":                 nil,
		"output":               responsesOutput(resp),
		"output_text":          resp.Content, // convenience mirror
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
