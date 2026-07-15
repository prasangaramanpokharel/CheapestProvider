// Package dashboard exposes the user's home overview.
package dashboard

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Overview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())

	wallet, err := h.Store.GetWalletByUser(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	usage, err := h.Store.UsageSummary(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	keys, _ := h.Store.CountActiveAPIKeys(r.Context(), userID)
	top, _ := h.Store.TopModels(r.Context(), userID, 5)
	recent, _ := h.Store.RecentUsage(r.Context(), userID, 10)

	httpx.WriteJSON(w, http.StatusOK, models.Dashboard{
		Wallet:         wallet,
		Usage:          usage,
		ActiveAPIKeys:  keys,
		TopModels:      top,
		RecentRequests: recent,
	})
}
