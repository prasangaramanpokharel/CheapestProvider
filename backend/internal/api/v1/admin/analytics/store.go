package analytics

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/usage", h.Usage)
	admin("GET /api/v1/admin/revenue", h.Revenue)
	admin("GET /api/v1/admin/payments", h.Payments)
	admin("GET /api/v1/admin/audit", h.Audit)
	admin("GET /api/v1/admin/health", h.Health)
}
