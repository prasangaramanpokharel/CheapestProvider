package admin

import (
	"net/http"
	"strings"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

func (h Handlers) ListTickets(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	tickets, err := h.Store.ListAllTickets(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": tickets, "limit": limit, "offset": offset})
}

func (h Handlers) GetTicket(w http.ResponseWriter, r *http.Request) {
	t, err := h.Store.GetTicket(r.Context(), r.PathValue("id"), "") // admin: no ownership filter
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, t)
}

type replyRequest struct {
	Message string `json:"message"`
}

func (h Handlers) ReplyTicket(w http.ResponseWriter, r *http.Request) {
	actor := middleware.UserID(r.Context())
	id := r.PathValue("id")
	var req replyRequest
	if err := httpx.Decode(r, &req); err != nil || strings.TrimSpace(req.Message) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "message is required")
		return
	}
	if err := h.Store.AddTicketMessage(r.Context(), id, actor, req.Message, true); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "reply_ticket", "ticket", id, nil)
	h.GetTicket(w, r)
}

type ticketStatusRequest struct {
	Status string `json:"status"`
}

func (h Handlers) UpdateTicket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req ticketStatusRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	switch req.Status {
	case "open", "pending", "resolved", "closed":
	default:
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid status")
		return
	}
	if err := h.Store.UpdateTicketStatus(r.Context(), id, req.Status); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	h.audit(r, "update_ticket_status", "ticket", id, map[string]any{"status": req.Status})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
