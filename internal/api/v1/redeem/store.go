package redeem

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the redeem-code redemption endpoint (JWT plane). Admin
// generation/listing lives in admin/redeemcodes.
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("POST /api/v1/redeem-codes/redeem", h.Redeem)
}
