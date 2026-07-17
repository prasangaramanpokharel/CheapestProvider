package support

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the user-facing support ticket endpoints (JWT plane). Admin
// ticket triage lives in admin/tickets.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("POST /api/v1/support/tickets", h.Create)
	rt.Authed("GET /api/v1/support/tickets", h.List)
	rt.Authed("GET /api/v1/support/tickets/{id}", h.Get)
	rt.Authed("POST /api/v1/support/tickets/{id}/replies", h.Reply)
}
