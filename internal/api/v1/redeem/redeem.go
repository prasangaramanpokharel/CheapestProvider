// Package redeem lets a user claim a redeem code for wallet credit.
package redeem

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Redeem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if err := httpx.Decode(r, &body); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	code := strings.ToUpper(strings.TrimSpace(body.Code))
	if code == "" {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "code is required")
		return
	}

	txn, err := h.Store.RedeemCode(r.Context(), middleware.UserID(r.Context()), code)
	switch {
	case errors.Is(err, store.ErrCodeClaimed):
		httpx.WriteError(w, http.StatusConflict, "code_claimed", "code has already been claimed")
	case errors.Is(err, store.ErrCodeExpired):
		httpx.WriteError(w, http.StatusGone, "code_expired", "code is expired or disabled")
	case errors.Is(err, store.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "not_found", "invalid code")
	case err != nil:
		core.WriteStoreError(w, err)
	default:
		httpx.WriteJSON(w, http.StatusOK, txn)
	}
}

type generateRequest struct {
	Credit    float64    `json:"credit"`
	PlanID    *string    `json:"plan_id"`
	ExpiresAt *time.Time `json:"expires_at"`
	Count     int        `json:"count"`
}

// AdminGenerate creates a batch of random codes with the given grant.
func (h Handlers) AdminGenerate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "invalid JSON body")
		return
	}
	if req.Count <= 0 {
		req.Count = 1
	}
	if req.Count > 100 || req.Credit < 0 || (req.Credit == 0 && req.PlanID == nil) {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request",
			"need a positive credit and/or a plan; max 100 codes per batch")
		return
	}
	codes, err := h.Store.CreateRedeemCodes(r.Context(), store.RedeemCodeParams{
		Credit: req.Credit, PlanID: req.PlanID, ExpiresAt: req.ExpiresAt,
		CreatedBy: middleware.UserID(r.Context()), Count: req.Count,
	})
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"data": codes})
}

// AdminList returns codes newest first, with ?status= filter.
func (h Handlers) AdminList(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	codes, err := h.Store.ListRedeemCodes(r.Context(), r.URL.Query().Get("status"), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": codes, "limit": limit, "offset": offset})
}

// AdminSetStatus enables/disables an unclaimed code.
func (h Handlers) AdminSetStatus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
	}
	if err := httpx.Decode(r, &req); err != nil || (req.Status != "active" && req.Status != "disabled") {
		httpx.WriteError(w, http.StatusBadRequest, "invalid_request", "status must be active or disabled")
		return
	}
	if err := h.Store.SetRedeemCodeStatus(r.Context(), r.PathValue("id"), req.Status); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AdminDelete removes an unclaimed code.
func (h Handlers) AdminDelete(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.DeleteRedeemCode(r.Context(), r.PathValue("id")); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
