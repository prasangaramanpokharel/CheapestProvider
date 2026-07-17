// Package plans exposes subscription plans, enrollment, and the spend-window
// limits derived from a user's active plan.
package plans

import (
	"net/http"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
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
