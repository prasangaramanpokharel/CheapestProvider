package dashboard

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the dashboard overview endpoint (JWT plane).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/dashboard", h.Overview)
}
