// Package core holds the shared dependencies and helpers used by every
// api/v1 resource subpackage.
package core

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/prasanga/ai-gateway/internal/config"
	"github.com/prasanga/ai-gateway/internal/payment"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/internal/provider/registry"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/pkg/auth"
	apperr "github.com/prasanga/ai-gateway/pkg/errors"
	"github.com/prasanga/ai-gateway/pkg/httpx"
	"github.com/prasanga/ai-gateway/pkg/pagination"
	"github.com/prasanga/ai-gateway/pkg/response"
	"github.com/prasanga/ai-gateway/pkg/upstash"
)

// ResponseCache is the port for the exact-match response cache (Redis-backed).
// A nil Cache disables caching; every method must be safe on a nil Redis blip
// (Get returns a miss, Set is best-effort).
type ResponseCache interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key, val string, ttl time.Duration)
}

// Job is a unit of background work; mirrors queue.Job without importing it, so
// core stays free of the queue package (which imports store).
type Job interface {
	Run(ctx context.Context) error
	Name() string
}

// JobQueue is the port for the background worker pool. A nil Queue means the
// caller must run the work synchronously instead (see chat.logUsage).
type JobQueue interface {
	Publish(job Job) bool
}

// Emailer is the port for sending transactional email. A nil Emailer disables
// outbound mail; callers treat sending as best-effort.
type Emailer interface {
	Send(ctx context.Context, to, subject, html string) error
}

// Register is how a resource module mounts one route on a registration plane.
// v1.NewRouter builds one Register per plane (public, JWT, API-key, admin) and
// hands the right one to each module's store.go.
type Register func(pattern string, h http.HandlerFunc)

// Router bundles the four registration planes a module mounts its routes on:
//
//	Pub    — public, no auth
//	Authed — requires a valid JWT (session)
//	Keyed  — requires a valid API key (data plane)
//	Admin  — requires a JWT plus the admin role
//
// v1.NewRouter builds one Router and passes it to each module's Register, which
// picks the planes it needs. The admin control plane takes only Admin directly.
type Router struct {
	Pub    Register
	Authed Register
	Keyed  Register
	Admin  Register
}

// Deps carries everything handlers need. Built once in v1.NewRouter.
type Deps struct {
	Store            Datastore
	Registry         *registry.Registry
	Tokens           *auth.TokenManager
	Config           config.Config
	Logger           *slog.Logger
	DefaultProvider  string
	FallbackProvider string                      // aggregator slug retried when a model's native provider fails; empty disables
	Payments         payment.Provider            // default gateway (OxaPay); may be nil if unconfigured
	PaymentProviders map[string]payment.Provider // all configured gateways, keyed by slug
	PublicBaseURL    string
	FrontendBaseURL  string
	MarginTTL        time.Duration            // margin cache TTL; 0 = 30s, negative = no cache
	Cache            ResponseCache            // exact-match response cache; nil disables caching
	CacheTTL         time.Duration            // response cache TTL; 0 = 5m
	Queue            JobQueue                 // background worker pool; nil = run work inline
	Neon             *auth.NeonVerifier       // Managed Better Auth verifier; nil disables Neon sign-in
	Emailer          Emailer                  // transactional email; nil disables outbound mail
	QStash           *upstash.Client          // email job queue; nil = send inline
	QStashVerifier   *upstash.Verifier        // verifies QStash callbacks; nil when queue disabled
	VisionRegistry   *pipeline.VisionRegistry // vision engine clients; nil = no vision fallback

	marginMu  sync.Mutex
	margin    float64
	marginExp time.Time

	RouteCache *RouteCache // in-memory model routing cache

	poolMu  sync.Mutex
	pool    []string
	poolExp time.Time
}

// ResponseCacheTTL returns the configured response-cache TTL, defaulting to 1h.
func (d *Deps) ResponseCacheTTL() time.Duration {
	if d.CacheTTL <= 0 {
		return time.Hour
	}
	return d.CacheTTL
}

// PaymentBySlug returns the configured gateway for slug, falling back to the
// default Payments provider when the map is empty or the slug is unknown.
func (d *Deps) PaymentBySlug(slug string) payment.Provider {
	if p, ok := d.PaymentProviders[slug]; ok {
		return p
	}
	return nil
}

// Margin returns the platform margin multiplier, cached for MarginTTL.
// Falls back to 1.0 (with a warning) when the setting is unavailable.
func (d *Deps) Margin(ctx context.Context) float64 {
	d.marginMu.Lock()
	defer d.marginMu.Unlock()
	if d.MarginTTL >= 0 && time.Now().Before(d.marginExp) {
		return d.margin
	}
	m, err := d.Store.GetMarginMultiplier(ctx)
	if err != nil || m <= 0 {
		d.Logger.Warn("margin multiplier unavailable; defaulting to 1.0", "error", err)
		m = 1.0
	}
	ttl := d.MarginTTL
	if ttl == 0 {
		ttl = 30 * time.Second
	}
	d.margin, d.marginExp = m, time.Now().Add(ttl)
	return m
}

// Pagination reads limit/offset query params, clamped to sane bounds.
func Pagination(r *http.Request, def int) (limit, offset int) {
	p := pagination.New(QueryInt(r, "limit", def), QueryInt(r, "offset", 0), def)
	return p.Limit(), p.Offset()
}

// QueryInt reads an integer query param, returning def when absent or invalid.
func QueryInt(r *http.Request, key string, def int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

// WriteStoreError maps store errors to HTTP responses via typed pkg/errors.
func WriteStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		response.Fail(w, apperr.NotFound("resource not found"))
	case errors.Is(err, store.ErrDuplicate):
		response.Fail(w, apperr.Conflict("resource already exists"))
	case errors.Is(err, store.ErrInsufficientFunds):
		response.Fail(w, apperr.New(http.StatusPaymentRequired, "insufficient_funds",
			"Your credit balance is too low to complete this request. Please top up your account to continue."))
	default:
		response.Fail(w, apperr.Internal("internal server error"))
	}
}

// Ptr returns a pointer to v.
func Ptr[T any](v T) *T { return &v }

// Stub is the 501 handler for endpoints that are registered but not yet
// implemented. Modules mount it on their own placeholder routes.
func Stub(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, http.StatusNotImplemented, "not_implemented",
		"endpoint "+r.Method+" "+r.URL.Path+" is not implemented yet")
}
