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
	ctx, span := startSpan(ctx, "chat.attempt")
	defer span.End()

	ctx2, span2 := startSpan(ctx, "chat.resolveModel")
	rt, cerr := resolveModel(ctx2, d, req.Model)
	span2.End()
	if cerr != nil {
		return provider.ChatResponse{}, cerr
	}

	// Vision fallback: when the selected model cannot see images but a fallback
	// engine is configured, analyze images here and inject the results as system
	// text before the provider call. This must run even when no registry is
	// configured — otherwise images are silently dropped and the model answers
	// confidently about an image it never saw.
	visionCost, verr := pipeline.ApplyVisionFallback(ctx, &req, rt.supportsImages, rt.fallbackVision, d.VisionRegistry)
	if verr != nil {
		return provider.ChatResponse{}, visionError(d, verr)
	}

	providers := providerChain(d, rt.providerSlug)
	if len(providers) == 0 {
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_unavailable", "no provider available")
	}

	// Exact-match response cache. Streams are never cached.
	cacheable := d.Cache != nil && !req.Stream
	var cacheKey string
	if cacheable {
		ctx3, span3 := startSpan(ctx, "cache.check")
		cacheKey = cache.ResponseKey(req)
		if raw, ok := d.Cache.Get(ctx3, cacheKey); ok {
			span3.End()
			var cached provider.ChatResponse
			if json.Unmarshal([]byte(raw), &cached) == nil {
				return bill(ctx, d, billInputs{
					userID: userID, req: req, rt: rt, resp: cached, meta: meta,
					visionCost: visionCost,
				})
			}
		}
		span3.End()
	}

	// Native provider first, then the fallback aggregator on the same model.
	// Billing keys off rt (the native route), so the upstream never changes the
	// user-facing cost or margin.
	var resp provider.ChatResponse
	var err error
	var latencyMs int
	var servedBy string
	for i := 0; i < len(providers); i++ {
		prov := providers[i]
		wire := req
		if rt.upstreamModel != "" && prov.Name() == rt.providerSlug {
			wire.Model = rt.upstreamModel
		}
		start := time.Now()
		ctx4, span4 := startSpan(ctx, "provider.createMessage")
		resp, err = createMessage(ctx4, prov, wire, cacheable, cacheKey)
		span4.End()
		latencyMs = int(time.Since(start).Milliseconds())
		if err == nil {
			servedBy = prov.Name()
			break
		}
		// The fallback aggregator is only resolved once the native provider has
		// actually failed: asking the catalog whether it hosts this model costs a
		// DB round trip that the overwhelmingly common success path never needs.
		if i == len(providers)-1 {
			if fb, ok := fallbackProvider(ctx, d, providers, req.Model); ok {
				providers = append(providers, fb)
			}
		}
		if i < len(providers)-1 {
			d.Logger.Warn("provider fallback: native failed, retrying on fallback",
				"model", req.Model, "failed_provider", prov.Name(),
				"next_provider", providers[i+1].Name(), "error", err.Error())
		}
	}
	if err != nil {
		d.Logger.Error("provider call failed", "model", req.Model, "error", err)
		logUsage(d, ctx, "error", userID, nil, rt, provider.ChatResponse{}, 0, 0, latencyMs, 0, 0, meta)
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_error",
			fmt.Sprintf("%s is temporarily unavailable", req.Model))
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
	return billLatency(ctx, d, billInputs{
		userID: userID, req: req, rt: rt, resp: resp, meta: meta,
		latencyMs: latencyMs, cacheRead: cacheRead, cacheWrite: cacheWrite,
		discountEligible: discountEligible, visionCost: visionCost,
	})
}

// streamAttempt is the streaming analogue of attempt: it resolves routing,
// applies vision fallback, and either replays a cached completion as a stream
// or opens a provider stream for one concrete model (req.Model already set).
// No headers have been written, so all routing errors return normally. Billing
// is deferred to the returned Stream.Settle callback, which the caller invokes
// after draining the stream with the final usage.
func streamAttempt(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, meta Meta) (*Stream, *Error) {
	rt, cerr := resolveModel(ctx, d, req.Model)
	if cerr != nil {
		return nil, cerr
	}

	visionCost, verr := pipeline.ApplyVisionFallback(ctx, &req, rt.supportsImages, rt.fallbackVision, d.VisionRegistry)
	if verr != nil {
		return nil, visionError(d, verr)
	}

	// Streaming requests now share the same exact-match response cache as
	// non-streaming ones. A stream that matches a previous completion is replayed
	// from cache as an honest SSE sequence (content deltas + terminal done), with
	// the user billed at full price and zero upstream cost → 100% margin. The
	// cache key is distinct from any non-stream key only by request content, so a
	// prior non-stream response also serves a later stream request and vice-versa.
	if d.Cache != nil {
		cacheKey := cache.ResponseKey(req)
		if raw, ok := d.Cache.Get(ctx, cacheKey); ok {
			var cached provider.ChatResponse
			if json.Unmarshal([]byte(raw), &cached) == nil {
				d.Logger.Debug("stream cache hit, replaying cached completion",
					"model", req.Model, "tokens", cached.Usage.CompletionTokens)
				ev := make(chan provider.StreamEvent, 4)
				go func() {
					defer close(ev)
					if t := cached.Content; t != "" {
						ev <- provider.StreamEvent{Text: t}
					}
					for _, tc := range cached.ToolCalls {
						tc := tc
						// Keyed same as the non-stream Write: a tool-call stream is a real
						// completion, so it must be replayed faithfully.
						ev <- provider.StreamEvent{ToolCall: &tc}
					}
					ev <- provider.StreamEvent{
						Done: true, FinishReason: cached.FinishReason, Usage: cached.Usage,
					}
				}()
				return &Stream{
					Events: ev,
					Settle: func(ctx context.Context, resp provider.ChatResponse) *Error {
						// Cached: user pays full metered price, our record shows zero
						// upstream spend. Cache hits are never stored under a new key.
						_, billErr := bill(ctx, d, billInputs{
							userID: userID, req: req, rt: rt, resp: resp, meta: meta,
							visionCost: visionCost,
						})
						return billErr
					},
				}, nil
			}
		}
	}

	providers := providerChain(d, rt.providerSlug)
	if len(providers) == 0 {
		return nil, fail(http.StatusBadGateway, "provider_unavailable", "no provider available")
	}

	// Streams cannot fail over mid-stream, so try the native provider first, then
	// the lazily-resolved fallback aggregator — but only until the channel is
	// open. Once it is, we are committed.
	var (
		stream   <-chan provider.StreamEvent
		err      error
		start    = time.Now()
		servedBy string
	)
	for i := 0; i < len(providers); i++ {
		prov := providers[i]
		wire := req
		if rt.upstreamModel != "" && prov.Name() == rt.providerSlug {
			wire.Model = rt.upstreamModel
		}
		stream, err = prov.CreateStream(ctx, wire)
		if err == nil && stream != nil {
			servedBy = prov.Name()
			break
		}
		if i == len(providers)-1 {
			if fb, ok := fallbackProvider(ctx, d, providers, req.Model); ok {
				providers = append(providers, fb)
			}
		}
		if i < len(providers)-1 {
			d.Logger.Warn("provider fallback: native stream failed to open, retrying on fallback",
				"model", req.Model, "failed_provider", prov.Name(),
				"next_provider", providers[i+1].Name(), "error", err)
		}
	}
	if err != nil || stream == nil {
		d.Logger.Error("provider stream failed to open", "model", req.Model, "error", err)
		logUsage(d, ctx, "error", userID, nil, rt, provider.ChatResponse{}, 0, 0, 0, 0, 0, meta)
		return nil, fail(http.StatusBadGateway, "provider_error",
			fmt.Sprintf("%s is temporarily unavailable", req.Model))
	}

	s := &Stream{
		Events: stream,
		Settle: func(sctx context.Context, resp provider.ChatResponse) *Error {
			latencyMs := int(time.Since(start).Milliseconds())
			// Cache the completed stream so a subsequent request with the same
			// payload (streaming or not) serves from cache at full margin. We only
			// persist genuinely finished streams: a response that truncated
			// mid-stream (no terminal Done) is never cached, and storing a partial
			// answer would poison future exact-match hits.
			if d.Cache != nil && resp.FinishReason != "" {
				if raw, mErr := json.Marshal(resp); mErr == nil {
					d.Cache.Set(sctx, cache.ResponseKey(req), string(raw), d.ResponseCacheTTL())
				}
			}
			// Provider cache-read discount only from a native (non-fallback) upstream.
			discountEligible := servedBy != "" && servedBy != d.FallbackProvider
			cacheRead := 0
			if discountEligible {
				cacheRead = resp.Usage.CacheReadTokens
			}
			cacheWrite := 0
			if d.Cache != nil && resp.FinishReason != "" {
				cacheWrite = resp.Usage.PromptTokens
			}
			_, billErr := billLatency(ctx, d, billInputs{
				userID: userID, req: req, rt: rt, resp: resp, meta: meta,
				latencyMs: latencyMs, cacheRead: cacheRead, cacheWrite: cacheWrite,
				discountEligible: discountEligible, visionCost: visionCost,
			})
			return billErr
		},
	}
	return s, nil
}

// visionError maps a vision fallback failure to a client-facing status.
//
//   - ErrTooManyImages → 400 too_many_images (user sent too many images)
//   - ErrVisionUnsupported → 400 vision_unsupported (model has no fallback configured;
//     user should choose a vision-capable model)
//   - ErrVisionMisconfigured → 502 vision_error (fallback IS configured but the
//     VISION_ENGINE_KEY/URL is unset or the client slug is not registered; this is
//     an operator deployment bug, not a user error — log at Error and retry later)
//   - anything else → 502 vision_error (upstream engine failure)
func visionError(d *core.Deps, err error) *Error {
	switch {
	case errors.Is(err, pipeline.ErrTooManyImages):
		return fail(http.StatusBadRequest, "too_many_images",
			fmt.Sprintf("a maximum of %d images per request is supported", pipeline.MaxVisionImages))
	case errors.Is(err, pipeline.ErrVisionUnsupported):
		return fail(http.StatusBadRequest, "vision_unsupported",
			"the selected model cannot process images; choose a vision-capable model")
	case errors.Is(err, pipeline.ErrVisionMisconfigured):
		d.Logger.Error("vision fallback misconfigured — set VISION_ENGINE_KEY and VISION_ENGINE_URL", "error", err)
		return fail(http.StatusBadGateway, "vision_error",
			"image analysis is temporarily unavailable; please try again")
	}
	d.Logger.Error("vision fallback failed", "error", err)
	return fail(http.StatusBadGateway, "vision_error", "image analysis failed")
}



// providerChain returns the adapters to try first: the model's native provider,
// or d.DefaultProvider when the native slug has no registered adapter. The
// fallback aggregator is appended lazily by fallbackProvider only after these
// fail, so the success path never pays for the catalog lookup it needs.
func providerChain(d *core.Deps, nativeSlug string) []provider.Provider {
	out := make([]provider.Provider, 0, 2)
	if p, ok := d.Registry.Get(nativeSlug); ok && nativeSlug != "" {
		return append(out, p)
	}
	if p, ok := d.Registry.Get(d.DefaultProvider); ok && d.DefaultProvider != "" {
		return append(out, p)
	}
	return out
}

// fallbackProvider resolves the fallback aggregator for a model once the
// providers already tried have failed. It is skipped when the aggregator is
// already in the chain or does not serve this model — retrying a slug it does
// not host just burns a retry on a certain model_not_found.
func fallbackProvider(ctx context.Context, d *core.Deps, tried []provider.Provider, modelSlug string) (provider.Provider, bool) {
	if d.FallbackProvider == "" {
		return nil, false
	}
	for _, p := range tried {
		if p.Name() == d.FallbackProvider {
			return nil, false
		}
	}
	p, ok := d.Registry.Get(d.FallbackProvider)
	if !ok {
		return nil, false
	}
	hosts, err := d.Store.ProviderHostsModel(ctx, d.FallbackProvider, modelSlug)
	if err != nil || !hosts {
		return nil, false
	}
	return p, true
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
	// Use cached route if available
	route, err := d.GetModelBySlugCached(ctx, model)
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
