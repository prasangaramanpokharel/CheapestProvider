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

type openAIChatRequest struct {
	Model       string          `json:"model"`
	Messages    []openAIMessage `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature *float64        `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
}

type openAIMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// ChatCompletions handles POST /v1/chat/completions — the OpenAI-wire-compatible
// endpoint (OpenAI SDK / Cursor with only a base URL + API key change).
func (h Handlers) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req openAIChatRequest
	if err := httpx.DecodeLenient(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if req.Model == "" || len(req.Messages) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "model and messages are required")
		return
	}

	// Split leading system/developer messages out; the rest become chat turns.
	var system string
	msgs := make([]provider.Message, 0, len(req.Messages))
	for _, m := range req.Messages {
		text := textFrom(m.Content)
		if m.Role == "system" || m.Role == "developer" {
			if system != "" {
				system += "\n"
			}
			system += text
			continue
		}
		msgs = append(msgs, provider.Message{Role: m.Role, Content: text})
	}

	resp, cerr := chat.Process(r.Context(), h.Deps, userID, provider.ChatRequest{
		Model: req.Model, System: system, Messages: msgs,
		MaxTokens: req.MaxTokens, Temperature: req.Temperature,
	}, metaFrom(r))
	if cerr != nil {
		httpx.WriteError(w, cerr.Status, cerr.Code, cerr.Message)
		return
	}

	if req.Stream {
		writeOpenAIStream(w, req.Model, resp)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, openAIResponse(req.Model, resp))
}

func finishReason(finish string) string {
	if finish == "" {
		return "stop"
	}
	return finish
}

func openAIUsage(u provider.Usage) map[string]any {
	return map[string]any{
		"prompt_tokens":     u.PromptTokens,
		"completion_tokens": u.CompletionTokens,
		"total_tokens":      u.TotalTokens,
		"prompt_tokens_details":     map[string]int{"cached_tokens": 0},
		"completion_tokens_details": map[string]int{"reasoning_tokens": 0},
	}
}

// openAIResponse builds a Chat Completions object.
func openAIResponse(model string, resp provider.ChatResponse) map[string]any {
	id := resp.ID
	if id == "" {
		id = "chatcmpl-gw"
	}
	return map[string]any{
		"id": id, "object": "chat.completion", "created": time.Now().Unix(),
		"model": model, "system_fingerprint": "fp_gateway",
		"choices": []any{map[string]any{
			"index":         0,
			"message":       map[string]any{"role": "assistant", "content": resp.Content},
			"logprobs":      nil,
			"finish_reason": finishReason(resp.FinishReason),
		}},
		"usage": openAIUsage(resp.Usage),
	}
}

// writeOpenAIStream emits the response as OpenAI SSE chunks + [DONE].
func writeOpenAIStream(w http.ResponseWriter, model string, resp provider.ChatResponse) {
	f, ok := prepareSSE(w)
	if !ok {
		return
	}
	id := resp.ID
	if id == "" {
		id = "chatcmpl-gw"
	}
	created := time.Now().Unix()
	chunk := func(delta map[string]any, finish any, usage map[string]any) {
		payload := map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": created,
			"model": model, "system_fingerprint": "fp_gateway",
			"choices": []any{map[string]any{"index": 0, "delta": delta, "logprobs": nil, "finish_reason": finish}},
		}
		if usage != nil {
			payload["usage"] = usage
		}
		b, _ := json.Marshal(payload)
		fmt.Fprintf(w, "data: %s\n\n", b)
		f.Flush()
	}
	chunk(map[string]any{"role": "assistant", "content": ""}, nil, nil)
	chunk(map[string]any{"content": resp.Content}, nil, nil)
	chunk(map[string]any{}, finishReason(resp.FinishReason), openAIUsage(resp.Usage))
	fmt.Fprint(w, "data: [DONE]\n\n")
	f.Flush()
}

// Models handles GET /v1/models. Codex's model-manager has a strict proprietary
// schema, so `models` stays an empty list while `data` carries the standard
// OpenAI catalog for every other client.
func (h Handlers) Models(w http.ResponseWriter, r *http.Request) {
	all, err := h.Store.ListModels(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not list models")
		return
	}
	data := make([]any, 0, len(all))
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
	all, err := h.Store.ListModels(r.Context())
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "internal_error", "could not list models")
		return
	}
	id := r.PathValue("id")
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
