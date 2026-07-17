package wallet

import "github.com/prasanga/ai-gateway/internal/api/v1/core"

// Register mounts the wallet endpoints (JWT plane).
func Register(rt core.Router, d *core.Deps) {
	h := New(d)
	rt.Authed("GET /api/v1/wallet", h.Get)
	rt.Authed("GET /api/v1/wallet/balance", h.Balance)
	rt.Authed("GET /api/v1/wallet/transactions", h.Transactions)
}
