// Package chat runs the shared AI pipeline used by every protocol entrypoint:
// route model → verify credit → call provider → bill (cost × margin) → log usage.
// The requested model is always forwarded upstream verbatim; the catalog only
// supplies routing + pricing, and unknown models go to the default provider.
package chat

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/prasanga/ai-gateway/internal/api/v1/core"
	"github.com/prasanga/ai-gateway/internal/provider"
	"github.com/prasanga/ai-gateway/internal/store"
)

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

	// Fail closed: no wallet or no balance means no provider call.
	wallet, werr := d.Store.GetWalletByUser(ctx, userID)
	if errors.Is(werr, store.ErrNotFound) || (werr == nil && wallet.Balance <= 0) {
		return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds", "no credit balance; please top up")
	}
	if werr != nil {
		return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "wallet lookup failed")
	}

	start := time.Now()
	resp, err := prov.CreateMessage(ctx, req)
	latencyMs := int(time.Since(start).Milliseconds())
	if err != nil {
		logUsage(d, ctx, "error", userID, nil, rt, provider.ChatResponse{}, 0, 0, latencyMs, meta)
		return provider.ChatResponse{}, fail(http.StatusBadGateway, "provider_error", err.Error())
	}

	providerCost := float64(resp.Usage.PromptTokens)/1e6*rt.inputCost +
		float64(resp.Usage.CompletionTokens)/1e6*rt.outputCost
	charged := providerCost * d.Margin(ctx)

	var walletTxnID *string
	if charged > 0 {
		txn, derr := d.Store.DebitWallet(ctx, store.DebitParams{
			UserID: userID, Amount: charged, Type: "usage",
			ReferenceType: core.Ptr("usage"), Description: "AI request: " + req.Model,
		})
		if derr != nil {
			logUsage(d, ctx, "error", userID, nil, rt, resp, providerCost, 0, latencyMs, meta)
			if errors.Is(derr, store.ErrInsufficientFunds) {
				return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds", "insufficient credits")
			}
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "billing failed")
		}
		walletTxnID = core.Ptr(txn.ID)
	}

	logUsage(d, ctx, "success", userID, walletTxnID, rt, resp, providerCost, charged, latencyMs, meta)
	return resp, nil
}

func logUsage(d *core.Deps, ctx context.Context, status, userID string, txnID *string, rt modelRoute, resp provider.ChatResponse, cost, charged float64, latencyMs int, meta Meta) {
	if _, err := d.Store.InsertUsageLog(ctx, store.UsageParams{
		UserID: userID, WalletTxnID: txnID, ProviderID: rt.providerID, ModelID: rt.modelID,
		PromptTokens: resp.Usage.PromptTokens, CompletionTokens: resp.Usage.CompletionTokens,
		EstimatedCost: cost, CreditsCharged: charged, LatencyMs: latencyMs, RequestStatus: status,
		RequestMethod: meta.Method, RequestPath: meta.Path, RequestRef: meta.Ref,
	}); err != nil {
		d.Logger.Warn("usage log insert failed", "error", err)
	}
}

type modelRoute struct {
	providerSlug string
	modelID      *string
	providerID   *string
	inputCost    float64
	outputCost   float64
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
		}, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return modelRoute{}, fail(http.StatusInternalServerError, "internal_error", "routing failed")
	}
	return modelRoute{providerSlug: d.DefaultProvider}, nil
}
