package plans

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the user-facing plan endpoints (JWT plane). Admin plan CRUD
// lives in admin/plans.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/plans", h.List)
	rt.Authed("GET /api/v1/plans/current", h.Current)
	rt.Authed("POST /api/v1/plans/enroll", h.Enroll)
}
