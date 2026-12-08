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
	statuses, err := h.SyncProviderHealth(r.Context())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	audit.Record(r, h.Deps, "sync_providers", "provider", "", nil)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "providers": statuses})
}

type createModelRequest struct {
	ProviderSlug    string   `json:"provider_slug"`
	Slug            string   `json:"slug"`
	DisplayName     string   `json:"display_name"`
	UpstreamModelID string   `json:"upstream_model_id"`
	InputCost       float64  `json:"input_cost"`
	OutputCost      float64  `json:"output_cost"`
	CacheReadCost   *float64 `json:"cache_read_cost"`
	Enabled         bool     `json:"enabled"`
	SupportsStream  *bool    `json:"supports_stream"`
	SupportsTools   *bool    `json:"supports_tools"`
	SupportsImages  *bool    `json:"supports_images"`
	SupportsReason  *bool    `json:"supports_reasoning"`
	FallbackVision  *string  `json:"fallback_vision"`
	ContextWindow   *int     `json:"context_window"`
}

// CreateModel adds a catalog model under a provider with its initial price.
// Provider is chosen by slug; upstream_model_id is the wire name (empty = slug).
// Capability flags default to a streaming+tools text model, which matches every
// OpenAI-compatible provider we route to.
func (h Handlers) CreateModel(w http.ResponseWriter, r *http.Request) {
	var req createModelRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "invalid JSON body")
		return
	}
	if req.ProviderSlug == "" || req.Slug == "" || req.DisplayName == "" || req.InputCost < 0 || req.OutputCost < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "provider_slug, slug, display_name required; costs >= 0")
		return
	}
	if req.CacheReadCost != nil && *req.CacheReadCost < 0 {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "cache_read_cost must be >= 0")
		return
	}
	var fallbackVision *string
	if req.FallbackVision != nil && *req.FallbackVision != "" {
		fallbackVision = req.FallbackVision
	}
	id, err := h.Store.CreateModel(r.Context(), store.ModelCreate{
		ProviderSlug: req.ProviderSlug, Slug: req.Slug, DisplayName: req.DisplayName,
		UpstreamModelID: req.UpstreamModelID, InputCost: req.InputCost,
		OutputCost: req.OutputCost, CacheReadCost: req.CacheReadCost, Enabled: req.Enabled,
		SupportsStream: boolOr(req.SupportsStream, true),
		SupportsTools:  boolOr(req.SupportsTools, true),
		SupportsImages: boolOr(req.SupportsImages, false),
		SupportsReason: boolOr(req.SupportsReason, false),
		FallbackVision: fallbackVision,
		ContextWindow:  req.ContextWindow,
	})
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if h.RouteCache != nil {
		h.RouteCache.InvalidateAll()
	}
	audit.Record(r, h.Deps, "create_model", "model", id, map[string]any{"slug": req.Slug, "provider_slug": req.ProviderSlug})
	httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id, "status": "created"})
}

func boolOr(v *bool, def bool) bool {
	if v != nil {
		return *v
	}
	return def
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
	if h.RouteCache != nil {
		h.RouteCache.InvalidateAll()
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
	if h.RouteCache != nil {
		h.RouteCache.InvalidateAll()
	}
	audit.Record(r, h.Deps, "update_pricing", "model", id, map[string]any{"input_cost": req.InputCost, "output_cost": req.OutputCost})
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}
