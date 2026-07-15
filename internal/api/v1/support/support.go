// Package support implements user-facing support tickets.
package support

import (
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

type createRequest struct {
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req createRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Subject) == "" || strings.TrimSpace(req.Message) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "subject and message are required")
		return
	}
	t, err := h.Store.CreateTicket(r.Context(), userID, req.Subject, req.Message)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, t)
}

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	tickets, err := h.Store.ListUserTickets(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": tickets})
}

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	t, err := h.Store.GetTicket(r.Context(), r.PathValue("id"), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, t)
}

type replyRequest struct {
	Message string `json:"message"`
}

func (h Handlers) Reply(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	id := r.PathValue("id")
	var req replyRequest
	if err := httpx.Decode(r, &req); err != nil || strings.TrimSpace(req.Message) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "message is required")
		return
	}
	// Ownership: the ticket must belong to the caller.
	if _, err := h.Store.GetTicket(r.Context(), id, userID); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if err := h.Store.AddTicketMessage(r.Context(), id, userID, req.Message, false); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.Get(w, r)
}
