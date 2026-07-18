package catalog

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts this module's admin routes on the admin plane.
func Register(admin core.Register, d *core.Deps) {
	h := New(d)
	admin("GET /api/v1/admin/providers", h.ListProviders)
	admin("PATCH /api/v1/admin/providers/{id}", h.UpdateProvider)
	admin("POST /api/v1/admin/providers/sync", h.SyncProviders)
	admin("GET /api/v1/admin/models", h.ListModels)
	admin("POST /api/v1/admin/models", h.CreateModel)
	admin("PATCH /api/v1/admin/models/{id}", h.UpdateModel)
	admin("PUT /api/v1/admin/models/{id}/pricing", h.UpdatePricing)
}
