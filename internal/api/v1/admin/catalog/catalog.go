// Package catalog implements admin management of the AI catalog: providers,
// models, and pricing.
package catalog

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/admin/audit"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

func (h Handlers) ListProviders(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	p, err := h.Store.ListProviders(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountProviders(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": p, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) UpdateProvider(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req store.ProviderUpdate
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateProvider(r.Context(), id, req); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	audit.Record(r, h.Deps, "update_provider", "provider", id, nil)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h Handlers) SyncProviders(w http.ResponseWriter, r *http.Request) {
	// Health-sync is a no-op placeholder until provider health checks land.
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "providers": h.Registry.List()})
}

func (h Handlers) ListModels(w http.ResponseWriter, r *http.Request) {
	limit, offset := core.Pagination(r, 50)
	m, err := h.Store.ListModels(r.Context(), limit, offset)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	total, _ := h.Store.CountModels(r.Context())
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": m, "total": total, "limit": limit, "offset": offset})
}

func (h Handlers) UpdateModel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req store.ModelUpdate
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if err := h.Store.UpdateModel(r.Context(), id, req); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	audit.Record(r, h.Deps, "update_model", "model", id, nil)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

type pricingRequest struct {
	InputCost  float64 `json:"input_cost"`
	OutputCost float64 `json:"output_cost"`
}

func (h Handlers) UpdatePricing(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req pricingRequest
	if err := httpx.Decode(r, &req); err != nil || req.InputCost < 0 || req.OutputCost < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "input_cost and output_cost required (>= 0)")
		return
	}
	if err := h.Store.UpsertModelPricing(r.Context(), id, req.InputCost, req.OutputCost); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	audit.Record(r, h.Deps, "update_pricing", "model", id, map[string]any{"input_cost": req.InputCost, "output_cost": req.OutputCost})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
