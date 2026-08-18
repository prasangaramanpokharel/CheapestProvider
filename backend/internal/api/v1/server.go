// Package v1 wires the versioned HTTP API: one subpackage per resource, each
// mounting its own routes via a store.go Register(core.Router, *core.Deps).
// server.go builds the shared dependencies and registration planes; store.go
// fans out to every module. Shared deps live in core, the AI pipeline in chat.
package v1

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/config"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/pkg/auth"
	"github.com/prasanga/ai-gateway/pkg/ratelimit"
	"github.com/prasanga/ai-gateway/pkg/upstash"
)

// Datastore is the persistence surface handlers depend on.
type Datastore = core.Datastore

// Server holds handler dependencies.
type Server struct {
	Store            Datastore
	Registry         *registry.Registry
	Tokens           *auth.TokenManager
	Config           config.Config
	Logger           *slog.Logger
	DefaultProvider  string                      // provider slug used when a model isn't in the catalog
	FallbackProvider string                      // aggregator slug retried when a model's native provider fails; empty disables
	Payments         payment.Provider            // crypto payment gateway (OxaPay); may be nil if unconfigured
	PaymentProviders map[string]payment.Provider // all configured gateways, keyed by slug
	PublicBaseURL    string                      // used to build payment callback/return URLs
	MarginTTL        time.Duration               // margin cache TTL (0 = 30s, negative = no cache)
	Cache            core.ResponseCache          // exact-match response cache; nil disables caching
	CacheTTL         time.Duration               // response cache TTL (0 = 5m)
	Queue            core.JobQueue               // background worker pool; nil = run work inline
	Neon             *auth.NeonVerifier          // Managed Better Auth verifier; nil disables Neon sign-in
	Emailer          core.Emailer                // transactional email; nil disables outbound mail
	QStash           *upstash.Client             // email job queue; nil = send inline
	QStashVerifier   *upstash.Verifier           // verifies QStash callbacks; nil when queue disabled
	VisionRegistry   *pipeline.VisionRegistry    // vision engine clients; nil = no vision fallback
}

// NewRouter builds the full route table with middleware applied.
func (s *Server) NewRouter() http.Handler {
	d := &core.Deps{
		Store: s.Store, Registry: s.Registry, Tokens: s.Tokens, Config: s.Config,
		Logger: s.Logger, DefaultProvider: s.DefaultProvider, FallbackProvider: s.FallbackProvider, Payments: s.Payments,
		PaymentProviders: s.PaymentProviders,
		PublicBaseURL:    s.PublicBaseURL, FrontendBaseURL: s.Config.FrontendBaseURL, MarginTTL: s.MarginTTL,
		Cache: s.Cache, CacheTTL: s.CacheTTL, Queue: s.Queue, Neon: s.Neon, Emailer: s.Emailer,
		QStash: s.QStash, QStashVerifier: s.QStashVerifier,
		VisionRegistry: s.VisionRegistry,
	}

	// Initialize route cache (5 minute TTL)
	routeCache := core.NewRouteCache(5 * time.Minute)

	mux := http.NewServeMux()
	jwt := middleware.RequireJWT(s.Tokens)
	apiKey := middleware.RequireAPIKey(s.Store)
	keyed := apiKey
	if s.Config.RateLimitRPS > 0 {
		limiter := ratelimit.New(ratelimit.Config{
			RPS:   s.Config.RateLimitRPS,
			Burst: s.Config.RateLimitBurst,
			TTL:   10 * time.Minute,
		})
		byKey := limiter.Middleware(func(r *http.Request) string {
			return middleware.APIKeyID(r.Context())
		})
		keyed = func(next http.Handler) http.Handler { return apiKey(byKey(next)) }
	}

	// Attach route cache to deps
	d.RouteCache = routeCache

	// The four registration planes each module mounts its routes on.
	rt := core.Router{
		Pub:    func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, h) },
		Authed: func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, jwt(h)) },
		Keyed:  func(pattern string, h http.HandlerFunc) { mux.Handle(pattern, keyed(h)) },
		Admin: func(pattern string, h http.HandlerFunc) {
			mux.Handle(pattern, jwt(middleware.RequireRole(s.Store, "admin")(h)))
		},
	}

	registerRoutes(rt, d)

	// Stubbed resources (registered, 501)
	for _, p := range stubRoutes {
		mux.HandleFunc(p, core.Stub)
	}

	return middleware.CORS(s.Config.CORSAllowedOrigins)(
		middleware.RequestID(
			middleware.Tracing(
				middleware.Logger(middleware.Recover(mux)),
			),
		),
	)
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
