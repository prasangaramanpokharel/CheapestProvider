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

// billInputs carries the per-call settlement inputs. It exists to keep the
// billing entrypoint from growing an unreadable positional parameter list.
type billInputs struct {
	userID           string
	req              provider.ChatRequest
	rt               modelRoute
	resp             provider.ChatResponse
	meta             Meta
	cached           bool
	latencyMs        int
	cacheRead        int
	cacheWrite       int
	discountEligible bool
	// visionCost is upstream spend on the vision fallback engine for this
	// request. It is real money we paid, so it lands in providerCost; it must
	// never reach meteredCost, which is derived from the text model's token
	// rates and is what the user is charged on.
	visionCost float64
}

// bill charges the wallet and logs usage for a cache hit (no provider latency).
// The user pays the full metered price while recorded provider cost is zero, so
// the entire charge is profit; the prompt tokens count as a cache read.
func bill(ctx context.Context, d *core.Deps, in billInputs) (provider.ChatResponse, *Error) {
	in.cached = true
	in.latencyMs = 0
	in.cacheRead = in.resp.Usage.PromptTokens
	in.cacheWrite = 0
	in.discountEligible = false
	return billLatency(ctx, d, in)
}

func billLatency(ctx context.Context, d *core.Deps, in billInputs) (provider.ChatResponse, *Error) {
	userID, req, rt, resp, meta := in.userID, in.req, in.rt, in.resp, in.meta
	latencyMs, cacheRead, cacheWrite := in.latencyMs, in.cacheRead, in.cacheWrite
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

	// User always pays full metered rate; providerCost is our real upstream spend.
	providerCost := meteredCost
	switch {
	case in.cached:
		providerCost = 0
	case in.discountEligible && resp.Usage.CacheReadTokens > 0 && rt.cacheReadSet && rt.cacheReadCost < rt.inputCost:
		// Native prompt-cache hit on a provider that passes cache savings: our
		// spend drops, user still pays full → margin. Requires an explicit
		// cache-read rate; a NULL rate means the provider gives no discount. The
		// fallback aggregator is excluded upstream (it bills cached tokens full).
		discounted := resp.Usage.CacheReadTokens
		if discounted > resp.Usage.PromptTokens {
			discounted = resp.Usage.PromptTokens
		}
		saved := float64(discounted) / 1e6 * (rt.inputCost - rt.cacheReadCost)
		if providerCost -= saved; providerCost < 0 {
			providerCost = 0
		}
	}

	// Added after the cached/discount branches: a response-cache hit zeroes the
	// text spend, but any vision call made on this request was still paid for.
	providerCost += in.visionCost

	var walletTxnID *string
	if charged > 0 {
		txn, derr := d.Store.DebitWallet(sctx, store.DebitParams{
			UserID: userID, Amount: charged, Type: "usage",
			ReferenceType: core.Ptr("usage"), Description: "AI request: " + req.Model,
		})
		if derr != nil {
			logUsage(d, sctx, "error", userID, nil, rt, resp, providerCost, 0, latencyMs, cacheRead, cacheWrite, meta)
			if errors.Is(derr, store.ErrInsufficientFunds) {
				return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds",
					"Your credit balance is too low to complete this request. Please top up your account to continue.")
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
