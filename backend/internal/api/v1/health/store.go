package health

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the health/readiness/metrics probes (all public).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Pub("GET /{$}", h.Live)
	rt.Pub("GET /healthz", h.Live)
	rt.Pub("GET /api/v1/health", h.Health)
	rt.Pub("GET /api/v1/ready", h.Ready)
	rt.Pub("GET /api/v1/live", h.Live)
	rt.Pub("GET /metrics", h.Metrics)
}
