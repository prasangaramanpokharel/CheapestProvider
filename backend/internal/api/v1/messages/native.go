package messages

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/chat"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// Create handles POST /api/v1/messages (Anthropic Messages format).
func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	resp, _, ok := h.processNative(w, r)
	if !ok {
		return
	}
	httpx.WriteJSON(w, http.StatusOK, messageResponse{
		ID:         resp.ID,
		Type:       "message",
		Role:       "assistant",
		Model:      resp.Model,
		Content:    anthropicContent(resp),
		StopReason: stopReason(resp.FinishReason),
		Usage:      usageBlock{InputTokens: resp.Usage.PromptTokens, OutputTokens: resp.Usage.CompletionTokens},
	})
}

// CreateStream handles POST /api/v1/messages/stream (always SSE).
func (h Handlers) CreateStream(w http.ResponseWriter, r *http.Request) {
	resp, req, ok := h.processNative(w, r)
	if !ok {
		return
	}
	writeAnthropicStream(w, req.Model, resp)
}

// processNative decodes + runs the pipeline, writing errors in the native envelope.
func (h Handlers) processNative(w http.ResponseWriter, r *http.Request) (provider.ChatResponse, createMessageRequest, bool) {
	userID := middleware.UserID(r.Context())

	var req createMessageRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return provider.ChatResponse{}, req, false
	}
	if req.Model == "" || len(req.Messages) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "model and messages are required")
		return provider.ChatResponse{}, req, false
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
		httpx.WriteError(w, cerr.Status, cerr.Code, cerr.Message)
		return provider.ChatResponse{}, req, false
	}
	return resp, req, true
}
