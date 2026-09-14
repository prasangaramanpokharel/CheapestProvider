// Package usage exposes usage aggregates.
package usage

import (
	"net/http"
	"strconv"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/models"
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

// TopModels returns the caller's most-used models by request count. An optional
// ?limit= query param caps the results (default 5, max 20).
func (h Handlers) TopModels(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	limit := 5
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 20 {
			limit = n
		}
	}
	top, err := h.Store.TopModels(r.Context(), userID, limit)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if top == nil {
		top = make([]models.ModelUsage, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": top})
}

// Daily returns per-day usage aggregates for the past N days (default 30,
// max 90). Days with no activity are omitted — the client zero-fills them.
func (h Handlers) Daily(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 90 {
			days = n
		}
	}
	daily, err := h.Store.DailyUsage(r.Context(), userID, days)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if daily == nil {
		daily = make([]models.DailyUsage, 0)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": daily})
}
