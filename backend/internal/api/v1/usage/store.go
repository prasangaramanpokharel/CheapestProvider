package usage

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the usage summary/limits endpoints (JWT plane).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/usage/summary", h.Summary)
	rt.Authed("GET /api/v1/usage/limits", h.Limits)
	rt.Authed("GET /api/v1/usage/top-models", h.TopModels)
	rt.Authed("GET /api/v1/usage/daily", h.Daily)
}
