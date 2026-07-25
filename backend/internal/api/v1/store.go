// This file is the v1 route registry: the single fan-out that mounts every
// resource module on the shared registration planes. It mirrors the pattern
// each module uses internally — main → server → this store.go → each module's
// store.go (→ admin/store.go → each admin module's store.go). To add a resource,
// give it a store.go with a Register(core.Router, *core.Deps) and add one line
// here; NewRouter never needs to change.
package v1

import (
	adminapi "github.com/prasanga/ai-gateway/internal/api/v1/admin"
	apikeysapi "github.com/prasanga/ai-gateway/internal/api/v1/apikeys"
	authapi "github.com/prasanga/ai-gateway/internal/api/v1/auth"
	forgetpasswordapi "github.com/prasanga/ai-gateway/internal/api/v1/auth/forget-password"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	creditpackagesapi "github.com/prasanga/ai-gateway/internal/api/v1/creditpackages"
	dashboardapi "github.com/prasanga/ai-gateway/internal/api/v1/dashboard"
	healthapi "github.com/prasanga/ai-gateway/internal/api/v1/health"
	logsapi "github.com/prasanga/ai-gateway/internal/api/v1/logs"
	messagesapi "github.com/prasanga/ai-gateway/internal/api/v1/messages"
	paymentsapi "github.com/prasanga/ai-gateway/internal/api/v1/payments"
	invoiceapi "github.com/prasanga/ai-gateway/internal/api/v1/payments/billing/invoice"
	plansapi "github.com/prasanga/ai-gateway/internal/api/v1/plans"
	redeemapi "github.com/prasanga/ai-gateway/internal/api/v1/redeem"
	referralsapi "github.com/prasanga/ai-gateway/internal/api/v1/referrals"
	supportapi "github.com/prasanga/ai-gateway/internal/api/v1/support"
	usageapi "github.com/prasanga/ai-gateway/internal/api/v1/usage"
	walletapi "github.com/prasanga/ai-gateway/internal/api/v1/wallet"
	qstashapi "github.com/prasanga/ai-gateway/internal/api/v1/webhooks/qstash"
)

// registerRoutes mounts every resource module's routes on the shared planes.
func registerRoutes(rt core.Router, d *core.Deps) {
	healthapi.Register(rt, d)         // public probes
	authapi.Register(rt, d)           // auth + profile (+ /user aliases)
	forgetpasswordapi.Register(rt, d) // forgot/reset password
	apikeysapi.Register(rt, d)        // API-key management
	messagesapi.Register(rt, d)       // AI data plane (+ /v1 wire-compat)
	walletapi.Register(rt, d)
	redeemapi.Register(rt, d)
	usageapi.Register(rt, d)
	logsapi.Register(rt, d)
	dashboardapi.Register(rt, d)
	plansapi.Register(rt, d)
	creditpackagesapi.Register(rt, d)
	paymentsapi.Register(rt, d)
	invoiceapi.Register(rt, d) // payment receipt download
	qstashapi.Register(rt, d)  // QStash email callback
	referralsapi.Register(rt, d)
	supportapi.Register(rt, d)

	// Admin control plane (JWT + admin role): fans out to each admin feature.
	adminapi.Register(rt.Admin, d)
}
