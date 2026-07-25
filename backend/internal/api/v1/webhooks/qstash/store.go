package qstash

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the public, signature-verified QStash email callback.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Pub("POST /api/v1/webhooks/qstash/email", h.SendEmail)
}
