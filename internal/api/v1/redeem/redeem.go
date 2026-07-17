// Package redeem lets a user claim a redeem code for wallet credit.
package redeem

import (
	"errors"
	"net/http"
	"strings"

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
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"credited": txn.Amount, "balance": txn.BalanceAfter, "transaction": txn,
		})
	}
}
