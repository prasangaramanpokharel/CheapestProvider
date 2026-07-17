package redeemcodes

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/redeem-codes", h.List)
	admin("POST /api/v1/admin/redeem-codes", h.Generate)
	admin("PATCH /api/v1/admin/redeem-codes/{id}", h.SetStatus)
	admin("DELETE /api/v1/admin/redeem-codes/{id}", h.Delete)
}
