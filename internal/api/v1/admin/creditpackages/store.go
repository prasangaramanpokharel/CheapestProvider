package creditpackages

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/credit-packages", h.List)
	admin("POST /api/v1/admin/credit-packages", h.Create)
	admin("PATCH /api/v1/admin/credit-packages/{id}", h.Update)
	admin("DELETE /api/v1/admin/credit-packages/{id}", h.Delete)
}
