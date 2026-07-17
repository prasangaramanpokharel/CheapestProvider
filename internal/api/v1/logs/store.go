package logs

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the request-log listing endpoint (JWT plane).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/logs", h.List)
}
