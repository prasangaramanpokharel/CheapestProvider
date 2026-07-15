// Package logs exposes the per-request usage log ("Logs" view).
package logs

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	limit, offset := core.Pagination(r, 50)
	q := r.URL.Query()
	filter := store.UsageLogFilter{
		Status: q.Get("status"),
		Model:  q.Get("model"),
		Search: q.Get("search"),
		Limit:  limit,
		Offset: offset,
	}
	rows, err := h.Store.ListUsageLogs(r.Context(), userID, filter)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, err := h.Store.CountUsageLogs(r.Context(), userID, filter)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": rows, "total": total, "limit": limit, "offset": offset})
}
