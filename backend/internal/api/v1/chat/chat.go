// Package chat runs the shared AI pipeline used by every protocol entrypoint:
// route model → verify credit → call provider → bill (cost × margin) → log usage.
// A known model is forwarded upstream via its catalog route; a model that is not
// in the catalog is rejected with a clear "not available" error rather than
// forwarded blindly.
//
// The pipeline is split across three files in this package:
//   - chat.go     — the Process() failover loop and shared Error/Meta types
//   - route.go    — model resolution, the response cache, and the provider call
//   - billing.go  — wallet settlement and usage logging (detached-context)
package chat

import (
	"context"
	"errors"
	"net/http"
	"strings"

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
	// No max-tokens default here: when the client omits it, MaxTokens stays 0 and
	// OpenAI-compatible providers drop the field (omitempty), letting each model
	// use its own natural output limit. Anthropic keeps its own required floor.

	// Resolve the caller's effective plan once and reuse it for routing and the
	// spend-limit check below — the hot path must not look the plan up twice.
	plan, perr := d.EffectivePlan(ctx, userID)
	if perr != nil {
		return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "plan lookup failed")
	}

	// model="auto": resolve the ordered candidate chain for this caller (free →
	// open pool, paid → +premium), cheapest first. We try them in order so a
	// runtime provider failure fails over to the next model. For an explicit model
	// the chain is just that one slug. Rewriting req.Model per attempt means every
	// downstream step — routing, cache key, billing, usage log — keys off the
	// chosen slug, so the global margin applies and revenue flows unchanged.
	var chain []string
	if strings.EqualFold(req.Model, "auto") {
		slugs, aerr := d.ResolveAutoChainForPlan(ctx, plan)
		if aerr != nil {
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "auto routing failed")
		}
		if len(slugs) == 0 {
			return provider.ChatResponse{}, fail(http.StatusServiceUnavailable, "no_auto_model",
				"no auto model available; configure an open provider key")
		}
		chain = slugs
	} else {
		var downgraded bool
		chain, downgraded = d.ExplicitChainForPlan(ctx, plan, req.Model)
		if downgraded {
			d.Logger.Info("free plan: premium model downgraded to open pool",
				"requested", req.Model, "served", chain[0])
		}
	}

	// Plan model allowlist. An empty list means the plan is unrestricted; a
	// non-empty list filters the chain to allowed slugs. A requested model outside
	// the plan is transparently downgraded to the plan's allowed models (cheapest
	// first) rather than rejected, so the user still gets an answer.
	if allowed, aerr := d.Store.PlanModelSlugs(ctx, plan.ID); aerr == nil && len(allowed) > 0 {
		filtered := intersectSlugs(chain, allowed)
		if len(filtered) == 0 {
			downgrade, derr := d.PlanAllowedChain(ctx, plan)
			if derr != nil || len(downgrade) == 0 {
				return provider.ChatResponse{}, fail(http.StatusServiceUnavailable, "no_plan_model",
					"no model in your plan is currently available")
			}
			d.Logger.Info("plan downgrade: requested model not in plan",
				"requested", req.Model, "served", downgrade[0])
			filtered = downgrade
		}
		chain = filtered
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
	// over their 5-hour or 7-day cap is rejected up front. Reuses the plan
	// resolved above so this adds only the window-spend query.
	if exceeded, lerr := d.CheckSpendLimitForPlan(ctx, userID, plan); lerr != nil {
		return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "limit check failed")
	} else if exceeded != nil {
		return provider.ChatResponse{}, fail(http.StatusTooManyRequests, "usage_limit_reached",
			"You've hit your "+exceeded.Window+" usage limit. Please wait for it to reset or upgrade your plan.")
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

// intersectSlugs keeps chain entries present in allowed, preserving chain order.
func intersectSlugs(chain, allowed []string) []string {
	set := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		set[s] = true
	}
	out := chain[:0:0]
	for _, s := range chain {
		if set[s] {
			out = append(out, s)
		}
	}
	return out
}
