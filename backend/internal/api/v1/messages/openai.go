package messages

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type openAIChatRequest struct {
	Model           string          `json:"model"`
	Messages        []openAIMessage `json:"messages"`
	MaxTokens       int             `json:"max_tokens,omitempty"`
	Temperature     *float64        `json:"temperature,omitempty"`
	Stream          bool            `json:"stream,omitempty"`
	Tools           []openAITool    `json:"tools,omitempty"`
	ToolChoice      json.RawMessage `json:"tool_choice,omitempty"`
	ResponseFormat  json.RawMessage `json:"response_format,omitempty"`
	ReasoningEffort string          `json:"reasoning_effort,omitempty"`
}

// openAITool is a Chat Completions function-tool declaration.
type openAITool struct {
	Type     string `json:"type"`
	Function struct {
		Name        string          `json:"name"`
		Description string          `json:"description,omitempty"`
		Parameters  json.RawMessage `json:"parameters,omitempty"`
	} `json:"function"`
}

type openAIMessage struct {
	Role       string           `json:"role"`
	Content    json.RawMessage  `json:"content"`
	ToolCalls  []openAIToolCall `json:"tool_calls,omitempty"`
	ToolCallID string           `json:"tool_call_id,omitempty"`
}

// openAIContentPart is a single element in the content array of an OpenAI message.
type openAIContentPart struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	ImageURL *openAIImageURL `json:"image_url,omitempty"`
}

type openAIImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// openAIToolCall is a tool_call on a replayed assistant turn.
type openAIToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// ChatCompletions handles POST /v1/chat/completions — the OpenAI-wire-compatible
// endpoint (OpenAI SDK / Cursor with only a base URL + API key change).
func (h Handlers) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req openAIChatRequest
	if err := httpx.DecodeLenient(r, &req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if req.Model == "" || len(req.Messages) == 0 {
		writeOpenAIError(w, http.StatusBadRequest, "bad_request", "model and messages are required")
		return
	}

	// Split leading system/developer messages out; the rest become chat turns.
	var system string
	msgs := make([]provider.Message, 0, len(req.Messages))
	var images []provider.VisionImage
	for _, m := range req.Messages {
		text, parts := parseOpenAIContent(m.Content)
		// Extract images from OpenAI content parts.
		for _, p := range parts {
			if p.Type == "image_url" && p.ImageURL != nil {
				decoded, mediaType, err := decodeDataURL(p.ImageURL.URL)
				if err == nil {
					images = append(images, provider.VisionImage{
						MediaType: mediaType,
						Data:      decoded,
					})
				}
			}
		}
		if m.Role == "system" || m.Role == "developer" {
			if system != "" {
				system += "\n"
			}
			system += text
			continue
		}
		pm := provider.Message{Role: m.Role, Content: text, ToolCallID: m.ToolCallID}
		for _, tc := range m.ToolCalls {
			pm.ToolCalls = append(pm.ToolCalls, provider.ToolCall{
				ID: tc.ID, Name: tc.Function.Name, Arguments: tc.Function.Arguments,
			})
		}
		msgs = append(msgs, pm)
	}

	tools := make([]provider.Tool, 0, len(req.Tools))
	for _, t := range req.Tools {
		tools = append(tools, provider.Tool{
			Name: t.Function.Name, Description: t.Function.Description, Parameters: t.Function.Parameters,
		})
	}

	chatReq := provider.ChatRequest{
		Model: req.Model, System: system, Messages: msgs,
		MaxTokens: req.MaxTokens, Temperature: req.Temperature,
		Tools: tools, ToolChoice: openAIToolChoice(req.ToolChoice),
		ResponseFormat:  req.ResponseFormat,
		ReasoningEffort: req.ReasoningEffort,
		VisionImages:    images,
	}
	if req.Stream {
		writeOpenAIStream(w, r, h.Deps, userID, chatReq, metaFrom(r))
		return
	}
	resp, cerr := chat.Process(r.Context(), h.Deps, userID, chatReq, metaFrom(r))
	if cerr != nil {
		writeOpenAIError(w, cerr.Status, cerr.Code, cerr.Message)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, openAIResponse(req.Model, resp))
}

// openAIErrorType maps gateway error codes to OpenAI error types.
func openAIErrorType(code string) string {
	switch code {
	case "insufficient_funds":
		return "insufficient_quota"
	case "usage_limit_reached", "rate_limited":
		return "rate_limit_error"
	case "bad_request", "invalid_request", "model_not_found":
		return "invalid_request_error"
	case "unauthorized", "invalid_api_key":
		return "invalid_request_error"
	default:
		return "server_error"
	}
}

// writeOpenAIError emits the OpenAI error envelope:
// {"error":{"message","type","param":null,"code"}}.
func writeOpenAIError(w http.ResponseWriter, status int, code, msg string) {
	httpx.WriteJSON(w, status, map[string]any{
		"error": map[string]any{
			"message": msg,
			"type":    openAIErrorType(code),
			"param":   nil,
			"code":    code,
		},
	})
}

func finishReason(finish string) string {
	if finish == "" {
		return "stop"
	}
	return finish
}

// openAIToolChoice normalizes the client's tool_choice to the string token the
// provider adapter forwards. Accepts a bare string ("auto"|"none"|"required") or
// the object form {"type":"function","function":{"name":...}}.
func openAIToolChoice(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	var obj struct {
		Type     string `json:"type"`
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Function.Name != "" {
		return obj.Function.Name
	}
	return ""
}

// oaiToolCalls converts provider tool calls to the OpenAI wire shape, or nil.
func oaiToolCalls(calls []provider.ToolCall) []any {
	if len(calls) == 0 {
		return nil
	}
	out := make([]any, 0, len(calls))
	for i, tc := range calls {
		out = append(out, map[string]any{
			"id": toolCallID(tc.ID, i), "type": "function", "index": i,
			"function": map[string]any{"name": tc.Name, "arguments": toolArgs(tc.Arguments)},
		})
	}
	return out
}

func openAIUsage(u provider.Usage) map[string]any {
	return map[string]any{
		"prompt_tokens":             u.PromptTokens,
		"completion_tokens":         u.CompletionTokens,
		"total_tokens":              u.TotalTokens,
		"prompt_tokens_details":     map[string]int{"cached_tokens": u.CacheReadTokens},
		"completion_tokens_details": map[string]int{"reasoning_tokens": 0},
	}
}

// openAIResponse builds a Chat Completions object.
func openAIResponse(model string, resp provider.ChatResponse) map[string]any {
	id := resp.ID
	if id == "" {
		id = "chatcmpl-gw"
	}
	model = servedModel(model, resp)
	message := map[string]any{"role": "assistant", "content": nilIfEmpty(resp.Content)}
	if resp.Reasoning != "" {
		message["reasoning_content"] = resp.Reasoning
	}
	if tc := oaiToolCalls(resp.ToolCalls); tc != nil {
		message["tool_calls"] = tc
	}
	return map[string]any{
		"id": id, "object": "chat.completion", "created": time.Now().Unix(),
		"model": model, "system_fingerprint": "fp_gateway",
		"choices": []any{map[string]any{
			"index":         0,
			"message":       message,
			"logprobs":      nil,
			"finish_reason": finishReason(resp.FinishReason),
		}},
		"usage": openAIUsage(resp.Usage),
	}
}

// servedModel reports the model that actually answered, so "auto" and downgrades
// surface the concrete slug instead of the client's placeholder.
func servedModel(requested string, resp provider.ChatResponse) string {
	if resp.Model != "" {
		return resp.Model
	}
	return requested
}

// nilIfEmpty returns nil for an empty string so a tool-only assistant message
// serializes content as JSON null (per the OpenAI spec) rather than "".
func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// writeOpenAIStream replays the live provider stream as OpenAI chat.completion
// chunks, finishing with a usage chunk and the [DONE] sentinel.
func writeOpenAIStream(w http.ResponseWriter, r *http.Request, d *core.Deps, userID string, req provider.ChatRequest, meta chat.Meta) {
	sctx, cancel := streamCtx(r, d)
	defer cancel()

	st, cerr := chat.ProcessStream(sctx, d, userID, req, meta)
	if cerr != nil {
		writeOpenAIError(w, cerr.Status, cerr.Code, cerr.Message)
		return
	}
	f, ok := prepareSSE(w)
	if !ok {
		st.Settle(sctx, provider.ChatResponse{Model: req.Model})
		return
	}
	id := "chatcmpl-gw"
	created := time.Now().Unix()
	chunk := func(delta map[string]any, finish any, usage map[string]any) {
		payload := map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": created,
			"model": req.Model, "system_fingerprint": "fp_gateway",
			"choices": []any{map[string]any{"index": 0, "delta": delta, "logprobs": nil, "finish_reason": finish}},
		}
		if usage != nil {
			payload["usage"] = usage
		}
		sseData(w, f, payload)
	}

	chunk(map[string]any{"role": "assistant", "content": ""}, nil, nil)
	var sb strings.Builder
	var toolCalls []provider.ToolCall
	var finalUsage provider.Usage
	var fReason string
	seenDone := false // set when the upstream stream reports a terminal event
	for ev := range st.Events {
		if ev.Reasoning != "" {
			chunk(map[string]any{"reasoning_content": ev.Reasoning}, nil, nil)
		}
		if ev.Text != "" {
			sb.WriteString(ev.Text)
			chunk(map[string]any{"content": ev.Text}, nil, nil)
		}
		if ev.ToolCall != nil {
			toolCalls = append(toolCalls, *ev.ToolCall)
			chunk(map[string]any{"tool_calls": oaiToolCalls([]provider.ToolCall{*ev.ToolCall})}, nil, nil)
		}
		if ev.Done {
			seenDone = true
			finalUsage = ev.Usage
			fReason = finishReason(ev.FinishReason)
		}
	}
	// The upstream stream closed without a terminal Done event. Don't signal a
	// clean "stop": surface "length" so the client knows the response was
	// truncated mid-stream instead of trusting a half-complete turn.
	if !seenDone {
		d.Logger.Warn("openai stream ended without a terminal Done event",
			"model", req.Model)
		fReason = "length"
	}
	chunk(map[string]any{}, fReason, openAIUsage(finalUsage))
	fmt.Fprint(w, "data: [DONE]\n\n")
	f.Flush()

	settleResp := provider.ChatResponse{
		Model: req.Model, Content: sb.String(), ToolCalls: toolCalls, Usage: finalUsage,
	}
	if seenDone {
		settleResp.FinishReason = fReason
	}
	st.Settle(sctx, settleResp)
}

// Models handles GET /v1/models. Codex's model-manager has a strict proprietary
// schema, so `models` stays an empty list while `data` carries the standard
// OpenAI catalog for every other client.
func (h Handlers) Models(w http.ResponseWriter, r *http.Request) {
	all, err := h.Store.ListModels(r.Context(), 200, 0)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not list models")
		return
	}
	data := make([]any, 0, len(all)+1)
	data = append(data, modelObject("auto", "system", time.Now().Unix()))
	for _, m := range all {
		if !m.Enabled {
			continue
		}
		data = append(data, modelObject(m.Slug, m.ProviderSlug, m.CreatedAt.Unix()))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"object": "list", "data": data, "models": []any{}})
}

// Model handles GET /v1/models/{id}.
func (h Handlers) Model(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "auto" {
		httpx.WriteJSON(w, http.StatusOK, modelObject("auto", "system", time.Now().Unix()))
		return
	}
	all, err := h.Store.ListModels(r.Context(), 500, 0)
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not list models")
		return
	}
	for _, m := range all {
		if m.Slug == id && m.Enabled {
			httpx.WriteJSON(w, http.StatusOK, modelObject(m.Slug, m.ProviderSlug, m.CreatedAt.Unix()))
			return
		}
	}
	httpx.WriteError(w, http.StatusNotFound, "model_not_found", "model "+id+" not found")
}

func modelObject(slug, owner string, created int64) map[string]any {
	return map[string]any{"id": slug, "object": "model", "created": created, "owned_by": owner}
}

// parseOpenAIContent returns the concatenated text and the full content parts
// for a message that uses the OpenAI content-part array format.
func parseOpenAIContent(raw json.RawMessage) (string, []openAIContentPart) {
	if len(raw) == 0 {
		return "", nil
	}
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		return str, nil
	}
	var parts []openAIContentPart
	if err := json.Unmarshal(raw, &parts); err != nil {
		return "", nil
	}
	var sb strings.Builder
	for _, p := range parts {
		if p.Type == "text" {
			sb.WriteString(p.Text)
		}
	}
	return sb.String(), parts
}

// decodeDataURL decodes a data URL of the form
// "data:image/jpeg;base64,/9j/4AAQ..." and returns the raw bytes + media type.
func decodeDataURL(dataURL string) ([]byte, string, error) {
	if !strings.HasPrefix(dataURL, "data:") {
		return nil, "", fmt.Errorf("not a data URL")
	}
	comma := strings.IndexByte(dataURL, ',')
	if comma < 0 {
		return nil, "", fmt.Errorf("invalid data URL")
	}
	header := dataURL[5:comma]
	encoded := dataURL[comma+1:]

	mediaType := ""
	if semi := strings.IndexByte(header, ';'); semi >= 0 {
		mediaType = header[:semi]
	} else {
		mediaType = header
	}

	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, "", err
	}
	return decoded, mediaType, nil
}
