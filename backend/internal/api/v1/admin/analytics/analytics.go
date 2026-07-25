// Package analytics implements the admin read-only dashboards: usage stats,
// revenue, payments, the audit log, and platform health.
package analytics

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) Usage(w http.ResponseWriter, r *http.Request) {
	stats, err := h.Store.AdminStats(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, stats)
}

// Revenue reports platform profit and cache economics (admin analytics):
// gross revenue, margin %, cache hit rate, and dollars saved by the cache.
func (h Handlers) Revenue(w http.ResponseWriter, r *http.Request) {
	rev, err := h.Store.PlatformRevenue(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	pct := func(part, whole float64) float64 {
		if whole == 0 {
			return 0
		}
		return part / whole * 100
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"revenue":            rev,
		"margin_pct":         pct(rev.GrossRevenue, rev.TotalCharged),
		"cache_hit_rate_pct": pct(float64(rev.CacheHits), float64(rev.Requests)),
		"cache_saving_pct":   pct(rev.CacheSavings, rev.TotalCost+rev.CacheSavings),
	})
}

func (h Handlers) Payments(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	payments, err := h.Store.ListPayments(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountPayments(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": payments, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) Audit(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 100)
	logs, err := h.Store.ListAudit(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": logs, "limit": limit, "offset": offset})
}

func (h Handlers) Health(w http.ResponseWriter, r *http.Request) {
	dbOK := h.Store.Ping(r.Context()) == nil
	stats, _ := h.Store.AdminStats(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"database":  map[string]bool{"ok": dbOK},
		"providers": h.Registry.List(),
		"stats":     stats,
	})
}
