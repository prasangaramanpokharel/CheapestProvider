package tickets

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/tickets", h.List)
	admin("GET /api/v1/admin/tickets/{id}", h.Get)
	admin("POST /api/v1/admin/tickets/{id}/replies", h.Reply)
	admin("PATCH /api/v1/admin/tickets/{id}", h.UpdateStatus)
}
