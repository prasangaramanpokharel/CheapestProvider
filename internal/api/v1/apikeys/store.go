package apikeys

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts API-key management (JWT plane).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/api-keys", h.List)
	rt.Authed("POST /api/v1/api-keys", h.Create)
	rt.Authed("GET /api/v1/api-keys/{id}", h.Get)
	rt.Authed("PATCH /api/v1/api-keys/{id}", h.Update)
	rt.Authed("DELETE /api/v1/api-keys/{id}", h.Delete)
	rt.Authed("POST /api/v1/api-keys/{id}/rotate", h.Rotate)
	rt.Authed("POST /api/v1/api-keys/{id}/disable", h.Disable)
	rt.Authed("POST /api/v1/api-keys/{id}/enable", h.Enable)
}
