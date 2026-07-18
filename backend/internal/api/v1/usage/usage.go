// Package usage exposes usage aggregates.
package usage

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Summary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	summary, err := h.Store.UsageSummary(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, summary)
}

// Limits reports the caller's spend in the 5-hour and 7-day windows against
// their active plan's caps.
func (h Handlers) Limits(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	limits, err := h.UsageLimits(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, limits)
}
