package chat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/cache"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
)

// providerFlight collapses concurrent identical provider calls into one upstream
// request; each caller still bills and logs independently.
var providerFlight singleflight.Group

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
