package plans

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/plans", h.List)
	admin("POST /api/v1/admin/plans", h.Create)
	admin("PATCH /api/v1/admin/plans/{id}", h.Update)
	admin("DELETE /api/v1/admin/plans/{id}", h.Delete)
	admin("GET /api/v1/admin/plans/{id}/models", h.Models)
	admin("PUT /api/v1/admin/plans/{id}/models", h.SetModels)
}
