// Package v1 wires the versioned HTTP API: one subpackage per resource,
// shared dependencies in core, the AI pipeline in chat.
package v1

import (
	"log/slog"
	"net/http"
	"time"

	adminapi "github.com/prasanga/ai-gateway/internal/api/v1/admin"
	apikeysapi "github.com/prasanga/ai-gateway/internal/api/v1/apikeys"
	authapi "github.com/prasanga/ai-gateway/internal/api/v1/auth"
	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	creditpackagesapi "github.com/prasanga/ai-gateway/internal/api/v1/creditpackages"
	dashboardapi "github.com/prasanga/ai-gateway/internal/api/v1/dashboard"
	healthapi "github.com/prasanga/ai-gateway/internal/api/v1/health"
	logsapi "github.com/prasanga/ai-gateway/internal/api/v1/logs"
	messagesapi "github.com/prasanga/ai-gateway/internal/api/v1/messages"
	paymentsapi "github.com/prasanga/ai-gateway/internal/api/v1/payments"
	plansapi "github.com/prasanga/ai-gateway/internal/api/v1/plans"
	referralsapi "github.com/prasanga/ai-gateway/internal/api/v1/referrals"
	supportapi "github.com/prasanga/ai-gateway/internal/api/v1/support"
	usageapi "github.com/prasanga/ai-gateway/internal/api/v1/usage"
	redeemapi "github.com/prasanga/ai-gateway/internal/api/v1/redeem"
	walletapi "github.com/prasanga/ai-gateway/internal/api/v1/wallet"
	"github.com/prasanga/ai-gateway/internal/auth"
	"github.com/prasanga/ai-gateway/internal/config"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/pkg/httpx"
)

// Datastore is the persistence surface handlers depend on.
type Datastore = core.Datastore

// Server holds handler dependencies.
type Server struct {
	Store           Datastore
	Registry        *registry.Registry
	Tokens          *auth.TokenManager
	Config          config.Config
	Logger          *slog.Logger
	DefaultProvider string           // provider slug used when a model isn't in the catalog
	Payments        payment.Provider // crypto payment gateway (OxaPay); may be nil if unconfigured
	PaymentProviders map[string]payment.Provider // all configured gateways, keyed by slug
	PublicBaseURL   string           // used to build payment callback/return URLs
	MarginTTL       time.Duration    // margin cache TTL (0 = 30s, negative = no cache)
	Cache           core.ResponseCache // exact-match response cache; nil disables caching
	CacheTTL        time.Duration    // response cache TTL (0 = 5m)
	Queue           core.JobQueue    // background worker pool; nil = run work inline
}

// NewRouter builds the full route table with middleware applied.
func (s *Server) NewRouter() http.Handler {
	d := &core.Deps{
		Store: s.Store, Registry: s.Registry, Tokens: s.Tokens, Config: s.Config,
		Logger: s.Logger, DefaultProvider: s.DefaultProvider, Payments: s.Payments,
		PaymentProviders: s.PaymentProviders,
		PublicBaseURL: s.PublicBaseURL, FrontendBaseURL: s.Config.FrontendBaseURL, MarginTTL: s.MarginTTL,
		Cache: s.Cache, CacheTTL: s.CacheTTL, Queue: s.Queue,
	}

	mux := http.NewServeMux()
	jwt := middleware.RequireJWT(s.Tokens)
	apiKey := middleware.RequireAPIKey(s.Store)

	pub := func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, h) }
	authed := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, jwt(h)) }
	keyed := func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, apiKey(h)) }
	admin := func(pattern string, h http.HandlerFunc) {
		mux.Handle(pattern, jwt(middleware.RequireRole(s.Store, "admin")(h)))
	}

	// Health (public)
	hh := healthapi.New(d)
	pub("GET /api/v1/health", hh.Health)
	pub("GET /api/v1/ready", hh.Ready)
	pub("GET /api/v1/live", hh.Live)
	pub("GET /metrics", hh.Metrics)

	// Auth
	ah := authapi.New(d)
	pub("POST /api/v1/auth/register", ah.Register)
	pub("POST /api/v1/auth/login", ah.Login)
	pub("POST /api/v1/auth/refresh", ah.Refresh)
	pub("POST /api/v1/auth/logout", ah.Logout)
	authed("GET /api/v1/auth/me", ah.Me)
	authed("PATCH /api/v1/auth/profile", ah.UpdateProfile)
	authed("DELETE /api/v1/auth/account", ah.DeleteAccount)
	pub("POST /api/v1/auth/forgot-password", stub)
	pub("POST /api/v1/auth/reset-password", stub)
	pub("POST /api/v1/auth/verify-email", stub)
	pub("POST /api/v1/auth/resend-verification", stub)

	// User (aliases of the auth profile handlers)
	authed("GET /api/v1/user", ah.Me)
	authed("PATCH /api/v1/user", ah.UpdateProfile)
	authed("DELETE /api/v1/user", ah.DeleteAccount)

	// API keys (JWT)
	kh := apikeysapi.New(d)
	authed("GET /api/v1/api-keys", kh.List)
	authed("POST /api/v1/api-keys", kh.Create)
	authed("GET /api/v1/api-keys/{id}", kh.Get)
	authed("PATCH /api/v1/api-keys/{id}", kh.Update)
	authed("DELETE /api/v1/api-keys/{id}", kh.Delete)
	authed("POST /api/v1/api-keys/{id}/rotate", kh.Rotate)
	authed("POST /api/v1/api-keys/{id}/disable", kh.Disable)
	authed("POST /api/v1/api-keys/{id}/enable", kh.Enable)

	// AI data plane (API key)
	mh := messagesapi.New(d)
	keyed("POST /api/v1/messages", mh.Create)
	keyed("POST /api/v1/messages/stream", mh.CreateStream)

	// Wire-compatible endpoints at the root (API key):
	// Claude Code / Anthropic SDK → ANTHROPIC_BASE_URL=http://host:8080
	// Codex / Cursor / OpenAI SDK → OPENAI_BASE_URL=http://host:8080/v1
	keyed("POST /v1/messages", mh.Anthropic)
	keyed("POST /v1/chat/completions", mh.ChatCompletions)
	keyed("POST /v1/responses", mh.Responses)
	keyed("GET /v1/models", mh.Models)
	keyed("GET /v1/models/{id}", mh.Model)

	// Wallet (JWT)
	wh := walletapi.New(d)
	authed("GET /api/v1/wallet", wh.Get)
	authed("GET /api/v1/wallet/balance", wh.Balance)
	authed("GET /api/v1/wallet/transactions", wh.Transactions)
	rd := redeemapi.New(d)
	authed("POST /api/v1/redeem-codes/redeem", rd.Redeem)
	admin("GET /api/v1/admin/redeem-codes", rd.AdminList)
	admin("POST /api/v1/admin/redeem-codes", rd.AdminGenerate)
	admin("PATCH /api/v1/admin/redeem-codes/{id}", rd.AdminSetStatus)
	admin("DELETE /api/v1/admin/redeem-codes/{id}", rd.AdminDelete)

	// Usage + dashboard (JWT)
	authed("GET /api/v1/usage/summary", usageapi.New(d).Summary)
	authed("GET /api/v1/usage/limits", usageapi.New(d).Limits)
	authed("GET /api/v1/logs", logsapi.New(d).List)
	authed("GET /api/v1/dashboard", dashboardapi.New(d).Overview)

	// Plans / subscriptions (JWT; admin CRUD gated by role)
	pl := plansapi.New(d)
	authed("GET /api/v1/plans", pl.List)
	authed("GET /api/v1/plans/current", pl.Current)
	authed("POST /api/v1/plans/enroll", pl.Enroll)
	admin("GET /api/v1/admin/plans", pl.AdminList)
	admin("POST /api/v1/admin/plans", pl.AdminCreate)
	admin("PATCH /api/v1/admin/plans/{id}", pl.AdminUpdate)
	admin("DELETE /api/v1/admin/plans/{id}", pl.AdminDelete)

	// Credit packages (JWT catalog; admin CRUD gated by role)
	cp := creditpackagesapi.New(d)
	authed("GET /api/v1/credit-packages", cp.List)
	admin("GET /api/v1/admin/credit-packages", cp.AdminList)
	admin("POST /api/v1/admin/credit-packages", cp.AdminCreate)
	admin("PATCH /api/v1/admin/credit-packages/{id}", cp.AdminUpdate)
	admin("DELETE /api/v1/admin/credit-packages/{id}", cp.AdminDelete)

	// Payments (JWT; webhook is public + HMAC-verified)
	ph := paymentsapi.New(d)
	authed("POST /api/v1/payments", ph.Create)
	authed("GET /api/v1/payments", ph.List)
	authed("GET /api/v1/payments/{id}", ph.Get)
	authed("POST /api/v1/payments/{id}/verify", ph.Verify)
	pub("POST /api/v1/payments/webhook", ph.Webhook)

	// Referrals (JWT)
	authed("GET /api/v1/referrals", referralsapi.New(d).Overview)

	// Support tickets (JWT)
	sh := supportapi.New(d)
	authed("POST /api/v1/support/tickets", sh.Create)
	authed("GET /api/v1/support/tickets", sh.List)
	authed("GET /api/v1/support/tickets/{id}", sh.Get)
	authed("POST /api/v1/support/tickets/{id}/replies", sh.Reply)

	// Admin (JWT + admin role)
	adh := adminapi.New(d)
	admin("GET /api/v1/admin/users", adh.ListUsers)
	admin("GET /api/v1/admin/users/{id}", adh.GetUser)
	admin("GET /api/v1/admin/users/{id}/logs", adh.UserLogs)
	admin("GET /api/v1/admin/users/{id}/transactions", adh.UserTransactions)
	admin("PATCH /api/v1/admin/users/{id}", adh.UpdateUser)
	admin("POST /api/v1/admin/users/{id}/roles", adh.AssignRole)
	admin("DELETE /api/v1/admin/users/{id}/roles/{slug}", adh.RevokeRole)
	admin("POST /api/v1/admin/credits", adh.Credit)
	admin("GET /api/v1/admin/providers", adh.ListProviders)
	admin("PATCH /api/v1/admin/providers/{id}", adh.UpdateProvider)
	admin("POST /api/v1/admin/providers/sync", adh.SyncProviders)
	admin("GET /api/v1/admin/models", adh.ListModels)
	admin("PATCH /api/v1/admin/models/{id}", adh.UpdateModel)
	admin("PUT /api/v1/admin/models/{id}/pricing", adh.UpdatePricing)
	admin("GET /api/v1/admin/settings", adh.ListSettings)
	admin("PATCH /api/v1/admin/settings", adh.UpdateSettings)
	admin("GET /api/v1/admin/usage", adh.Usage)
	admin("GET /api/v1/admin/revenue", adh.Revenue)
	admin("GET /api/v1/admin/payments", adh.Payments)
	admin("GET /api/v1/admin/audit", adh.Audit)
	admin("GET /api/v1/admin/health", adh.Health)
	admin("GET /api/v1/admin/tickets", adh.ListTickets)
	admin("GET /api/v1/admin/tickets/{id}", adh.GetTicket)
	admin("POST /api/v1/admin/tickets/{id}/replies", adh.ReplyTicket)
	admin("PATCH /api/v1/admin/tickets/{id}", adh.UpdateTicket)

	// Stubbed resources (registered, 501)
	for _, p := range stubRoutes {
		mux.HandleFunc(p, stub)
	}

	return middleware.CORS(s.Config.CORSAllowedOrigins)(
		middleware.RequestID(middleware.Logger(middleware.Recover(mux))),
	)
}

// stub returns 501 for registered-but-unimplemented endpoints.
func stub(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, http.StatusNotImplemented, "not_implemented",
		"endpoint "+r.Method+" "+r.URL.Path+" is not implemented yet")
}

// stubRoutes are registered routes that return 501 until implemented.
var stubRoutes = []string{
	"GET /api/v1/models",
	"GET /api/v1/models/{id}",
	"GET /api/v1/providers",
	"GET /api/v1/providers/health",
	"GET /api/v1/providers/{id}",
	"GET /api/v1/usage",
	"GET /api/v1/usage/daily",
	"GET /api/v1/usage/monthly",
	"POST /api/v1/images",
	"DELETE /api/v1/images/{id}",
	"POST /api/v1/webhooks/stripe",
	"POST /api/v1/webhooks/coinbase",
	"POST /api/v1/webhooks/nowpayments",
	"POST /api/v1/webhooks/paddle",
	"POST /api/v1/webhooks/lemonsqueezy",
}
