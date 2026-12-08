// Package plans implements admin CRUD for subscription plans. The user-facing
// catalog/enrollment endpoints live in api/v1/plans.
package plans

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// List returns every plan including inactive ones.
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListPlans(r.Context(), false)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": list})
}

type planRequest struct {
	Name         string  `json:"name"`
	Price        float64 `json:"price"`
	DurationDays int     `json:"duration_days"`
	Description  *string `json:"description"`
	Limit5hUSD   float64 `json:"limit_5h_usd"`
	Limit7dUSD   float64 `json:"limit_7d_usd"`
	BonusPercent float64 `json:"bonus_percent"`
	Status       string  `json:"status"`
}

func (p planRequest) params() store.PlanParams {
	return store.PlanParams{
		Name: p.Name, Price: p.Price, DurationDays: p.DurationDays,
		Description: p.Description, Limit5hUSD: p.Limit5hUSD, Limit7dUSD: p.Limit7dUSD,
		BonusPercent: p.BonusPercent, Status: p.Status,
	}
}

func (p planRequest) valid() bool {
	return p.Name != "" && p.Price >= 0 && p.DurationDays > 0 &&
		p.Limit5hUSD >= 0 && p.Limit7dUSD >= 0 && p.BonusPercent >= 0
}

// Create inserts a new plan.
func (h Handlers) Create(w http.ResponseWriter, r *http.Request) {
	var req planRequest
	if err := httpx.Decode(r, &req); err != nil || !req.valid() {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "name, positive duration, and non-negative price/limits are required")
		return
	}
	plan, err := h.Store.CreatePlan(r.Context(), req.params())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, plan)
}

// Update overwrites a plan's editable fields.
func (h Handlers) Update(w http.ResponseWriter, r *http.Request) {
	var req planRequest
	if err := httpx.Decode(r, &req); err != nil || !req.valid() {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "name, positive duration, and non-negative price/limits are required")
		return
	}
	plan, err := h.Store.UpdatePlan(r.Context(), r.PathValue("id"), req.params())
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, plan)
}

// Delete removes a plan (blocked by the FK when enrollments exist).
func (h Handlers) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.DeletePlan(r.Context(), r.PathValue("id")); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Models returns the model IDs allowed for a plan (empty = all allowed).
func (h Handlers) Models(w http.ResponseWriter, r *http.Request) {
	ids, err := h.Store.PlanModelIDs(r.Context(), r.PathValue("id"))
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"model_ids": ids})
}

type planModelsRequest struct {
	ModelIDs []string `json:"model_ids"`
}

// SetModels replaces a plan's allowed models. An empty list clears the allowlist.
func (h Handlers) SetModels(w http.ResponseWriter, r *http.Request) {
	var req planModelsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "model_ids array required")
		return
	}
	if err := h.Store.SetPlanModels(r.Context(), r.PathValue("id"), req.ModelIDs); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	if h.RouteCache != nil {
		h.RouteCache.InvalidateAll()
	}
	w.WriteHeader(http.StatusNoContent)
}
