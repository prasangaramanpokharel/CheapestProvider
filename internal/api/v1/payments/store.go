package payments

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the payment endpoints (JWT plane) plus the public,
// HMAC-verified provider webhook.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("POST /api/v1/payments", h.Create)
	rt.Authed("GET /api/v1/payments", h.List)
	rt.Authed("GET /api/v1/payments/{id}", h.Get)
	rt.Authed("POST /api/v1/payments/{id}/verify", h.Verify)
	rt.Pub("POST /api/v1/payments/webhook", h.Webhook)
}
