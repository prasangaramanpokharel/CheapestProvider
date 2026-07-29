package chat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/pipeline"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
)

// providerFlight collapses concurrent identical provider calls into one upstream
// request; each caller still bills and logs independently.
var providerFlight singleflight.Group

// attempt runs routing, cache, the provider call, and billing for a single
// concrete model (req.Model already set). The model's native provider is tried
// first, then the fallback aggregator on the same model. A provider-side failure
// (all upstreams exhausted) returns an Error with code "provider_error" so the
// caller can decide whether to fail over to the next model.
func attempt(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, meta Meta) (provider.ChatResponse, *Error) {
	rt, cerr := resolveModel(ctx, d, req.Model)
	if cerr != nil {
		return provider.ChatResponse{}, cerr
	}

	// Vision fallback: when the selected model cannot see images but a
	// fallback engine is configured, analyze images here and inject the
	// results as system text before the provider call.
	if d.VisionRegistry != nil {
		if verr := pipeline.ApplyVisionFallback(ctx, &req, rt.supportsImages, rt.fallbackVision, d.VisionRegistry); verr != nil {
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "vision_error", verr.Error())
		}
	}

	providers := providerChain(ctx, d, rt.providerSlug, req.Model)
	if len(providers) == 0 {
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_unavailable", "no provider available")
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

	// Native provider first, then the fallback aggregator on the same model.
	// Billing keys off rt (the native route), so the upstream never changes the
	// user-facing cost or margin.
	var resp provider.ChatResponse
	var err error
	var latencyMs int
	var servedBy string
	for i, prov := range providers {
		wire := req
		if rt.upstreamModel != "" && prov.Name() == rt.providerSlug {
			wire.Model = rt.upstreamModel
		}
		start := time.Now()
		resp, err = createMessage(ctx, prov, wire, cacheable, cacheKey)
		latencyMs = int(time.Since(start).Milliseconds())
		if err == nil {
			servedBy = prov.Name()
			break
		}
		if i < len(providers)-1 {
			d.Logger.Warn("provider fallback: native failed, retrying on fallback",
				"model", req.Model, "failed_provider", prov.Name(),
				"next_provider", providers[i+1].Name(), "error", err.Error())
		}
	}
	if err != nil {
		logUsage(d, ctx, "error", userID, nil, rt, provider.ChatResponse{}, 0, 0, latencyMs, 0, 0, meta)
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_error", err.Error())
	}
	// The client always sees the requested slug, never the upstream wire name.
	resp.Model = req.Model

	if cacheable {
		if raw, mErr := json.Marshal(resp); mErr == nil {
			d.Cache.Set(ctx, cacheKey, string(raw), d.ResponseCacheTTL())
		}
	}

	// Our response-cache write counts prompt tokens. A provider cache-read
	// discount only applies when a provider that actually passes cache savings
	// served the call: the fallback aggregator bills cached tokens at the full
	// input rate whether it acts as a model's native provider or as the fallback.
	cacheWrite := 0
	if cacheable {
		cacheWrite = resp.Usage.PromptTokens
	}
	discountEligible := servedBy != "" && servedBy != d.FallbackProvider
	cacheRead := 0
	if discountEligible {
		cacheRead = resp.Usage.CacheReadTokens
	}
	return billLatency(ctx, d, userID, req, rt, resp, meta, false, latencyMs, cacheRead, cacheWrite, discountEligible)
}

// providerChain returns the ordered, deduped adapters to try for a model: the
// model's native provider first, then d.FallbackProvider (the aggregator) as a
// safety net. When the native slug has no registered adapter it falls back to
// d.DefaultProvider. The fallback is only added when it actually serves this
// model — retrying a slug it doesn't host just burns retries on a certain
// model_not_found before failing the request.
func providerChain(ctx context.Context, d *core.Deps, nativeSlug, modelSlug string) []provider.Provider {
	out := make([]provider.Provider, 0, 2)
	seen := map[string]bool{}
	add := func(slug string) {
		if slug == "" || seen[slug] {
			return
		}
		if p, ok := d.Registry.Get(slug); ok {
			seen[slug] = true
			out = append(out, p)
		}
	}
	add(nativeSlug)
	if len(out) == 0 {
		add(d.DefaultProvider)
	}
	if d.FallbackProvider != "" && !seen[d.FallbackProvider] {
		if hosts, err := d.Store.ProviderHostsModel(ctx, d.FallbackProvider, modelSlug); err == nil && hosts {
			add(d.FallbackProvider)
		}
	}
	return out
}

// createMessage calls the provider, collapsing concurrent identical cacheable
// requests into a single upstream call via singleflight. Dedup trades a shared
// blast radius (a persistent upstream failure fails every collapsed caller at
// once) for far fewer upstream calls; transient blips are already absorbed by
// the provider's own retry layer before the leader returns, and the outer
// native→fallback chain still runs per caller, so only a hard, sustained outage
// is shared — an acceptable trade for the cache-stampede protection it buys.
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

type modelRoute struct {
	providerSlug   string
	upstreamModel  string
	supportsImages bool
	fallbackVision string
	modelID        *string
	providerID     *string
	inputCost      float64
	outputCost     float64
	cacheReadCost  float64
	cacheReadSet   bool
	marginOverride *float64
}

// resolveModel looks up routing + pricing for a model in the catalog. A model
// that is not in the catalog (or not enabled) is rejected with a clear message
// rather than forwarded blindly to the default provider, which would otherwise
// hang or return an opaque upstream error.
func resolveModel(ctx context.Context, d *core.Deps, model string) (modelRoute, *Error) {
	route, err := d.Store.GetModelBySlug(ctx, model)
	if err == nil {
		if !route.Enabled {
			return modelRoute{}, fail(http.StatusForbidden, "model_disabled",
				fmt.Sprintf("%s is currently not available", model))
		}
		return modelRoute{
			providerSlug:   route.ProviderSlug,
			upstreamModel:  route.UpstreamModelID,
			supportsImages: route.SupportsImages,
			fallbackVision: route.FallbackVision,
			modelID:        core.Ptr(route.ModelID), providerID: core.Ptr(route.ProviderID),
			inputCost: route.InputCost, outputCost: route.OutputCost,
			cacheReadCost: route.CacheReadCost, cacheReadSet: route.CacheReadSet,
			marginOverride: route.MarginOverride,
		}, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return modelRoute{}, fail(http.StatusInternalServerError, "internal_error", "routing failed")
	}
	return modelRoute{}, fail(http.StatusNotFound, "model_not_available",
		fmt.Sprintf("%s is currently not available", model))
}
