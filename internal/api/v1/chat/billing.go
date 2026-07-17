package chat

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/middleware"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
	"github.com/prasanga/ai-gateway/internal/worker/usage"
)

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
