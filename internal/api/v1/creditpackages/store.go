package creditpackages

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the user-facing credit-package catalog (JWT plane). Admin
// credit-package CRUD lives in admin/creditpackages.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/credit-packages", h.List)
}
