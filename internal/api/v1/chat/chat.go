// Package chat runs the shared AI pipeline used by every protocol entrypoint:
// route model → verify credit → call provider → bill (cost × margin) → log usage.
// The requested model is always forwarded upstream verbatim; the catalog only
// supplies routing + pricing, and unknown models go to the default provider.
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/internal/worker/usage"
)

// providerFlight collapses concurrent identical provider calls into one upstream
// request; each caller still bills and logs independently.
var providerFlight singleflight.Group

// Error carries an HTTP status + code so all entrypoints map failures the same way.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func fail(status int, code, msg string) *Error { return &Error{status, code, msg} }

// Meta carries per-request context for the usage log (HTTP method/path + a
// short client-facing reference id).
type Meta struct {
	Method string
	Path   string
	Ref    string
}

func Process(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, meta Meta) (provider.ChatResponse, *Error) {
	if req.MaxTokens <= 0 {
		req.MaxTokens = 1024
	}

	// model="auto": resolve the ordered candidate chain for this caller (free →
	// open pool, paid → +premium), cheapest first. We try them in order so a
	// runtime provider failure fails over to the next model. For an explicit model
	// the chain is just that one slug. Rewriting req.Model per attempt means every
	// downstream step — routing, cache key, billing, usage log — keys off the
	// chosen slug, so the global margin applies and revenue flows unchanged.
	var chain []string
	if strings.EqualFold(req.Model, "auto") {
		slugs, aerr := d.ResolveAutoChain(ctx, userID)
		if aerr != nil {
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "auto routing failed")
		}
		if len(slugs) == 0 {
			return provider.ChatResponse{}, fail(http.StatusServiceUnavailable, "no_auto_model",
				"no auto model available; configure an open provider key")
		}
		chain = slugs
	} else {
		// Explicit model: paid plans route verbatim; free plans get the open pool
		// as failover — or as a transparent downgrade when the slug is premium.
		var downgraded bool
		chain, downgraded = d.ExplicitChain(ctx, userID, req.Model)
		if downgraded {
			d.Logger.Warn("free plan: premium model downgraded to open pool",
				"requested", req.Model, "chain", chain)
		}
	}

	// Fail closed: no wallet or no balance means no provider call. These checks
	// are model-independent, so they run once before the failover loop.
	wallet, werr := d.Store.GetWalletByUser(ctx, userID)
	if errors.Is(werr, store.ErrNotFound) || (werr == nil && wallet.Balance <= 0) {
		return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds", "no credit balance; please top up")
	}
	if werr != nil {
		return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "wallet lookup failed")
	}

	// Enforce the plan's rolling spend limits before any provider call. A user
	// over their 5-hour or 7-day cap is rejected up front.
	if exceeded, lerr := d.CheckSpendLimit(ctx, userID); lerr != nil {
		return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "limit check failed")
	} else if exceeded != nil {
		return provider.ChatResponse{}, fail(http.StatusTooManyRequests, "rate_limit_exceeded",
			"plan spend limit reached for the "+exceeded.Window+" window; upgrade your plan or wait for it to reset")
	}

	// Try each candidate in turn; a provider-side failure fails over to the next
	// model (relevant for auto, where the chain has more than one entry).
	var lastErr *Error
	for i, slug := range chain {
		req.Model = slug
		resp, aerr := attempt(ctx, d, userID, req, meta)
		if aerr == nil {
			return resp, nil
		}
		lastErr = aerr
		// Only retry the next model on a provider-side failure; client/billing
		// errors (disabled model, insufficient funds) are terminal.
		if aerr.Code != "provider_error" || i == len(chain)-1 {
			return provider.ChatResponse{}, aerr
		}
		d.Logger.Warn("auto failover: model failed, trying next",
			"failed_model", slug, "next_model", chain[i+1], "error", aerr.Message)
	}
	return provider.ChatResponse{}, lastErr
}

// attempt runs routing, cache, the provider call, and billing for a single
// concrete model (req.Model already set). A provider-side failure returns an
// Error with code "provider_error" so the caller can decide whether to fail over.
func attempt(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, meta Meta) (provider.ChatResponse, *Error) {
	rt, cerr := resolveModel(ctx, d, req.Model)
	if cerr != nil {
		return provider.ChatResponse{}, cerr
	}
	prov, ok := d.Registry.Get(rt.providerSlug)
	if !ok {
		if prov, ok = d.Registry.Get(d.DefaultProvider); !ok {
			return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_unavailable", "no provider available")
		}
	}

	// Exact-match response cache. Streams are never cached.
	cacheable := d.Cache != nil && !req.Stream
	var cacheKey string
	if cacheable {
		cacheKey = cache.ResponseKey(req)
		if raw, ok := d.Cache.Get(ctx, cacheKey); ok {
			var cached provider.ChatResponse
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return bill(ctx, d, userID, req, rt, cached, meta, true)
			}
		}
	}

	start := time.Now()
	resp, err := createMessage(ctx, prov, req, cacheable, cacheKey)
	latencyMs := int(time.Since(start).Milliseconds())
	if err != nil {
		logUsage(d, ctx, "error", userID, nil, rt, provider.ChatResponse{}, 0, 0, latencyMs, 0, 0, meta)
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_error", err.Error())
	}

	if cacheable {
		if raw, mErr := json.Marshal(resp); mErr == nil {
			d.Cache.Set(ctx, cacheKey, string(raw), d.ResponseCacheTTL())
		}
	}

	// A miss that we cached counts its prompt tokens as a cache write.
	cacheWrite := 0
	if cacheable {
		cacheWrite = resp.Usage.PromptTokens
	}
	return billLatency(ctx, d, userID, req, rt, resp, meta, false, latencyMs, 0, cacheWrite)
}

// createMessage calls the provider, collapsing concurrent identical cacheable
// requests into a single upstream call via singleflight.
func createMessage(ctx context.Context, prov provider.Provider, req provider.ChatRequest, dedupe bool, key string) (provider.ChatResponse, error) {
	if !dedupe {
		return prov.CreateMessage(ctx, req)
	}
	v, err, _ := providerFlight.Do(key, func() (any, error) {
		return prov.CreateMessage(ctx, req)
	})
	if err != nil {
		return provider.ChatResponse{}, err
	}
	return v.(provider.ChatResponse), nil
}

// bill charges the wallet and logs usage for a cache hit (no provider latency).
// The user pays the full metered price while recorded provider cost is zero, so
// the entire charge is profit; the prompt tokens count as a cache read.
func bill(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, rt modelRoute, resp provider.ChatResponse, meta Meta, cached bool) (provider.ChatResponse, *Error) {
	return billLatency(ctx, d, userID, req, rt, resp, meta, cached, 0, resp.Usage.PromptTokens, 0)
}

func billLatency(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, rt modelRoute, resp provider.ChatResponse, meta Meta, cached bool, latencyMs, cacheRead, cacheWrite int) (provider.ChatResponse, *Error) {
	// Settlement must survive the caller disconnecting. Once the provider has
	// answered we owe the charge regardless of whether the client is still
	// waiting, so the margin lookup, wallet debit, and usage log all run on a
	// context detached from request cancellation (with its own deadline). Using
	// the request context here would let a disconnect both skip the charge and
	// silently drop the margin multiplier back to 1.0 (undercharging).
	sctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()

	meteredCost := float64(resp.Usage.PromptTokens)/1e6*rt.inputCost +
		float64(resp.Usage.CompletionTokens)/1e6*rt.outputCost

	// Per-model margin override (R4) replaces the global multiplier when set;
	// otherwise fall back to the platform-wide margin_multiplier.
	margin := d.Margin(sctx)
	if rt.marginOverride != nil && *rt.marginOverride > 0 {
		margin = *rt.marginOverride
	}
	charged := meteredCost * margin

	// Provider cost. The user always pays the full metered input rate; our
	// recorded cost is what we actually spend upstream.
	providerCost := meteredCost
	switch {
	case cached:
		// Served from our own response cache: no upstream spend at all.
		providerCost = 0
	case resp.Usage.CacheReadTokens > 0 && rt.cacheReadCost < rt.inputCost:
		// R2: the provider served some input tokens from ITS prompt cache at a
		// discounted rate, so our real spend is lower than the metered cost.
		// The user still pays full price (charged is unchanged); the difference
		// is captured as margin by lowering only our recorded cost.
		discounted := resp.Usage.CacheReadTokens
		if discounted > resp.Usage.PromptTokens {
			discounted = resp.Usage.PromptTokens
		}
		saved := float64(discounted) / 1e6 * (rt.inputCost - rt.cacheReadCost)
		if providerCost -= saved; providerCost < 0 {
			providerCost = 0
		}
	}

	var walletTxnID *string
	if charged > 0 {
		txn, derr := d.Store.DebitWallet(sctx, store.DebitParams{
			UserID: userID, Amount: charged, Type: "usage",
			ReferenceType: core.Ptr("usage"), Description: "AI request: " + req.Model,
		})
		if derr != nil {
			logUsage(d, sctx, "error", userID, nil, rt, resp, providerCost, 0, latencyMs, cacheRead, cacheWrite, meta)
			if errors.Is(derr, store.ErrInsufficientFunds) {
				return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds", "insufficient credits")
			}
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "billing failed")
		}
		walletTxnID = core.Ptr(txn.ID)
	}

	logUsage(d, sctx, "success", userID, walletTxnID, rt, resp, providerCost, charged, latencyMs, cacheRead, cacheWrite, meta)
	return resp, nil
}

func logUsage(d *core.Deps, ctx context.Context, status, userID string, txnID *string, rt modelRoute, resp provider.ChatResponse, cost, charged float64, latencyMs, cacheRead, cacheWrite int, meta Meta) {
	// Attribute the row to the authenticating API key (nil on the JWT plane) so
	// per-key spend can be aggregated.
	var apiKeyID *string
	if id := middleware.APIKeyID(ctx); id != "" {
		apiKeyID = &id
	}
	params := store.UsageParams{
		UserID: userID, APIKeyID: apiKeyID, WalletTxnID: txnID, ProviderID: rt.providerID, ModelID: rt.modelID,
		PromptTokens: resp.Usage.PromptTokens, CompletionTokens: resp.Usage.CompletionTokens,
		CacheReadTokens: cacheRead, CacheWriteTokens: cacheWrite,
		EstimatedCost: cost, CreditsCharged: charged, LatencyMs: latencyMs, RequestStatus: status,
		RequestMethod: meta.Method, RequestPath: meta.Path, RequestRef: meta.Ref,
	}

	// Off the hot path when a worker pool is available: the response no longer
	// waits on the usage_logs write. If the queue is full Publish returns false
	// and we fall through to a synchronous insert so no record is lost.
	if d.Queue != nil {
		if d.Queue.Publish(usage.Job{Store: d.Store, Params: params}) {
			return
		}
	}
	if _, err := d.Store.InsertUsageLog(ctx, params); err != nil {
		d.Logger.Warn("usage log insert failed", "error", err)
	}
}

type modelRoute struct {
	providerSlug   string
	modelID        *string
	providerID     *string
	inputCost      float64
	outputCost     float64
	cacheReadCost  float64
	marginOverride *float64
}

// resolveModel looks up routing + pricing. Models not in the catalog still
// route (to the default provider) — they are just unpriced.
func resolveModel(ctx context.Context, d *core.Deps, model string) (modelRoute, *Error) {
	route, err := d.Store.GetModelBySlug(ctx, model)
	if err == nil {
		if !route.Enabled {
			return modelRoute{}, fail(http.StatusForbidden, "model_disabled", "model is disabled")
		}
		return modelRoute{
			providerSlug: route.ProviderSlug,
			modelID:      core.Ptr(route.ModelID), providerID: core.Ptr(route.ProviderID),
			inputCost: route.InputCost, outputCost: route.OutputCost,
			cacheReadCost: route.CacheReadCost, marginOverride: route.MarginOverride,
		}, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return modelRoute{}, fail(http.StatusInternalServerError, "internal_error", "routing failed")
	}
	return modelRoute{providerSlug: d.DefaultProvider}, nil
}
