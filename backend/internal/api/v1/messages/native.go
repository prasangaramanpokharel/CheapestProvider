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
	chatReq, ok := h.processNative(w, r)
	if !ok {
		return
	}
	userID := middleware.UserID(r.Context())
	resp, cerr := chat.Process(r.Context(), h.Deps, userID, chatReq, metaFrom(r))
	if cerr != nil {
		httpx.WriteError(w, cerr.Status, cerr.Code, cerr.Message)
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
	chatReq, ok := h.processNative(w, r)
	if !ok {
		return
	}
	userID := middleware.UserID(r.Context())
	writeAnthropicStream(w, r, h.Deps, userID, chatReq, metaFrom(r))
}

// processNative decodes the request and returns the normalized chat request,
// writing native-envelope errors on the wire and reporting ok=false on failure.
func (h Handlers) processNative(w http.ResponseWriter, r *http.Request) (provider.ChatRequest, bool) {
	req := createMessageRequest{}
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return provider.ChatRequest{}, false
	}
	if req.Model == "" || len(req.Messages) == 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "model and messages are required")
		return provider.ChatRequest{}, false
	}

	msgs, images := toProviderMessages(req.Messages)
	return provider.ChatRequest{
		Model:        req.Model,
		System:       textFrom(req.System),
		Messages:     msgs,
		MaxTokens:    req.MaxTokens,
		Temperature:  req.Temperature,
		Tools:        toProviderTools(req.Tools),
		ToolChoice:   toolChoiceString(req.ToolChoice),
		VisionImages: images,
	}, true
}
