package users

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/users", h.List)
	admin("POST /api/v1/admin/users", h.Create)
	admin("GET /api/v1/admin/users/{id}", h.Get)
	admin("GET /api/v1/admin/users/{id}/logs", h.Logs)
	admin("GET /api/v1/admin/users/{id}/transactions", h.Transactions)
	admin("PATCH /api/v1/admin/users/{id}", h.Update)
	admin("POST /api/v1/admin/users/{id}/roles", h.AssignRole)
	admin("DELETE /api/v1/admin/users/{id}/roles/{slug}", h.RevokeRole)
	admin("POST /api/v1/admin/credits", h.Credit)
}
