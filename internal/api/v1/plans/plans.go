// Package plans exposes subscription plans, enrollment, and the spend-window
// limits derived from a user's active plan.
package plans

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

type Handlers struct{ *core.Deps }

func New(d *core.Deps) Handlers { return Handlers{d} }

// List returns the active plan catalog (user-facing).
func (h Handlers) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.Store.ListPlans(r.Context(), true)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"data": list})
}

// Current returns the user's active enrollment (plan joined), or 404 when the
// user is on the implicit free tier with no enrollment.
func (h Handlers) Current(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	e, err := h.Store.GetActiveEnrollment(r.Context(), userID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, e)
}

type enrollRequest struct {
	PlanID string `json:"plan_id"`
}

// Enroll activates a plan for the caller. Enrollment is idempotent per request:
// any prior active enrollment is cancelled and replaced.
func (h Handlers) Enroll(w http.ResponseWriter, r *http.Request) {
	userID := middleware.UserID(r.Context())
	var req enrollRequest
	if err := httpx.Decode(r, &req); err != nil || req.PlanID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "bad_request", "plan_id is required")
		return
	}
	e, err := h.Store.EnrollUser(r.Context(), userID, req.PlanID)
	if err != nil {
		core.WriteStoreError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, e)
}

// AdminList returns every plan including inactive ones.
func (h Handlers) AdminList(w http.ResponseWriter, r *http.Request) {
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
	Status       string  `json:"status"`
}

func (p planRequest) params() store.PlanParams {
	return store.PlanParams{
		Name: p.Name, Price: p.Price, DurationDays: p.DurationDays,
		Description: p.Description, Limit5hUSD: p.Limit5hUSD, Limit7dUSD: p.Limit7dUSD,
		Status: p.Status,
	}
}

func (p planRequest) valid() bool {
	return p.Name != "" && p.Price >= 0 && p.DurationDays > 0 &&
		p.Limit5hUSD >= 0 && p.Limit7dUSD >= 0
}

// AdminCreate inserts a new plan.
func (h Handlers) AdminCreate(w http.ResponseWriter, r *http.Request) {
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

// AdminUpdate overwrites a plan's editable fields.
func (h Handlers) AdminUpdate(w http.ResponseWriter, r *http.Request) {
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

// AdminDelete removes a plan (blocked by the FK when enrollments exist).
func (h Handlers) AdminDelete(w http.ResponseWriter, r *http.Request) {
	if err := h.Store.DeletePlan(r.Context(), r.PathValue("id")); err != nil {
		core.WriteStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
