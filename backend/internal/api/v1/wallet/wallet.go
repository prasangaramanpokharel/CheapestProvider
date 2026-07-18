// Package wallet exposes the user's credit balance and ledger.
package wallet

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Get(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	wallet, err := h.Store.GetWalletByUser(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, wallet)
}

func (h Handlers) Balance(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	wallet, err := h.Store.GetWalletByUser(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]float64{"balance": wallet.Balance})
}

func (h Handlers) Transactions(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	limit, offset := core.Pagination(r, 50)
	txns, err := h.Store.ListWalletTransactions(r.Context(), userID, limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": txns, "limit": limit, "offset": offset})
}
