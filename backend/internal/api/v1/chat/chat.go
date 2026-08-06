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

	// Empty allowlist = unrestricted. A non-empty one is authoritative: a granted
	// model routes regardless of the is_open tier gate.
	allowed, _ := d.Store.PlanModelSlugs(ctx, plan.ID)
	allowSet := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		allowSet[s] = true
	}

	var chain []string
	switch {
	case strings.EqualFold(req.Model, "auto"):
		slugs, aerr := d.ResolveAutoChainForPlan(ctx, plan)
		if aerr != nil {
			return provider.ChatResponse{}, fail(http.StatusInternalServerError, "internal_error", "auto routing failed")
		}
		chain = slugs
		if len(allowSet) > 0 {
			if chain = intersectSlugs(chain, allowed); len(chain) == 0 {
				chain, _ = d.PlanAllowedChain(ctx, plan)
			}
		}
		if len(chain) == 0 {
			return provider.ChatResponse{}, fail(http.StatusServiceUnavailable, "no_auto_model",
				"no auto model available; configure an open provider key")
		}
	case len(allowSet) > 0 && allowSet[req.Model]:
		rest, _ := d.PlanAllowedChain(ctx, plan)
		chain = append([]string{req.Model}, without(rest, req.Model)...)
	case len(allowSet) > 0:
		downgrade, derr := d.PlanAllowedChain(ctx, plan)
		if derr != nil || len(downgrade) == 0 {
			return provider.ChatResponse{}, fail(http.StatusServiceUnavailable, "no_plan_model",
				"Your plan has no available model right now. Please try again later or upgrade your plan.")
		}
		d.Logger.Info("plan downgrade: requested model not in plan",
			"requested", req.Model, "served", downgrade[0])
		chain = downgrade
	default:
		var downgraded bool
		chain, downgraded = d.ExplicitChainForPlan(ctx, plan, req.Model)
		if downgraded {
			d.Logger.Info("free plan: premium model downgraded to open pool",
				"requested", req.Model, "served", chain[0])
		}
	}

	// Fail closed: no wallet or no balance means no provider call. These checks
	// are model-independent, so they run once before the failover loop.
	wallet, werr := d.Store.GetWalletByUser(ctx, userID)
	if errors.Is(werr, store.ErrNotFound) || (werr == nil && wallet.Balance <= 0) {
		return provider.ChatResponse{}, fail(http.StatusPaymentRequired, "insufficient_funds",
			"Your credit balance is too low to complete this request. Please top up your account to continue.")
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
			"Your "+exceeded.Window+" usage limit has been reached. Please wait for it to reset or upgrade your plan.")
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

// Stream carries a live provider event channel plus a settle callback the
// caller runs once the stream is fully drained (or aborted) so billing and
// usage logging happen exactly once, using the final usage if known.
type Stream struct {
	// Events yields one normalized delta per upstream frame and is closed when
	// the stream ends. Drain it to EOF; cancelling the context aborts upstream.
	Events <-chan provider.StreamEvent
	// Settle bills and logs the request. Pass the fully-assembled response:
	// content and finish_reason (as drained from Events) plus the final usage
	// (or the zero Usage if the stream never produced a terminal event). The
	// caller owns the accumulation — content is not part of billing's inputs,
	// but it is how the stream cache persists the completed response. Safe to
	// call at most once; typically run immediately after the event loop ends.
	// Returns a non-nil Error only on a settlement-time failure (rare, since
	// billing was pre-flighted and headers are already committed).
	Settle func(ctx context.Context, resp provider.ChatResponse) *Error
}

// ProcessStream runs the same plan resolution, model routing, wallet check, and
// spend-limit gate as Process, but instead of buffering a full response it
// returns a live channel of stream deltas. The response cache is always skipped
// and no headers have been written yet, so routing/billing failures come back as
// a normal Error before the caller starts streaming.
//
// Failover on a streaming path is limited: once headers are committed and the
// first event is written, the provider cannot be swapped. A pre-first-event
// failure of an earlier chain model fails over to the next candidate the same
// way Process does; a failure once the channel is opened is terminal.
func ProcessStream(ctx context.Context, d *core.Deps, userID string, req provider.ChatRequest, meta Meta) (*Stream, *Error) {
	plan, perr := d.EffectivePlan(ctx, userID)
	if perr != nil {
		return nil, fail(http.StatusInternalServerError, "internal_error", "plan lookup failed")
	}

	allowed, _ := d.Store.PlanModelSlugs(ctx, plan.ID)
	allowSet := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		allowSet[s] = true
	}

	var chain []string
	switch {
	case strings.EqualFold(req.Model, "auto"):
		slugs, aerr := d.ResolveAutoChainForPlan(ctx, plan)
		if aerr != nil {
			return nil, fail(http.StatusInternalServerError, "internal_error", "auto routing failed")
		}
		chain = slugs
		if len(allowSet) > 0 {
			if chain = intersectSlugs(chain, allowed); len(chain) == 0 {
				chain, _ = d.PlanAllowedChain(ctx, plan)
			}
		}
		if len(chain) == 0 {
			return nil, fail(http.StatusServiceUnavailable, "no_auto_model",
				"no auto model available; configure an open provider key")
		}
	case len(allowSet) > 0 && allowSet[req.Model]:
		rest, _ := d.PlanAllowedChain(ctx, plan)
		chain = append([]string{req.Model}, without(rest, req.Model)...)
	case len(allowSet) > 0:
		downgrade, derr := d.PlanAllowedChain(ctx, plan)
		if derr != nil || len(downgrade) == 0 {
			return nil, fail(http.StatusServiceUnavailable, "no_plan_model",
				"Your plan has no available model right now. Please try again later or upgrade your plan.")
		}
		chain = downgrade
	default:
		var downgraded bool
		chain, downgraded = d.ExplicitChainForPlan(ctx, plan, req.Model)
		if downgraded {
			d.Logger.Info("free plan: premium model downgraded to open pool",
				"requested", req.Model, "served", chain[0])
		}
	}

	wallet, werr := d.Store.GetWalletByUser(ctx, userID)
	if errors.Is(werr, store.ErrNotFound) || (werr == nil && wallet.Balance <= 0) {
		return nil, fail(http.StatusPaymentRequired, "insufficient_funds",
			"Your credit balance is too low to complete this request. Please top up your account to continue.")
	}
	if werr != nil {
		return nil, fail(http.StatusInternalServerError, "internal_error", "wallet lookup failed")
	}

	if exceeded, lerr := d.CheckSpendLimitForPlan(ctx, userID, plan); lerr != nil {
		return nil, fail(http.StatusInternalServerError, "internal_error", "limit check failed")
	} else if exceeded != nil {
		return nil, fail(http.StatusTooManyRequests, "usage_limit_reached",
			"Your "+exceeded.Window+" usage limit has been reached. Please wait for it to reset or upgrade your plan.")
	}

	// Try each candidate in turn until one opens a stream. Once the channel is
	// open we have committed to that provider for the whole response.
	var lastErr *Error
	for i, slug := range chain {
		req.Model = slug
		s, aerr := streamAttempt(ctx, d, userID, req, meta)
		if aerr == nil {
			return s, nil
		}
		lastErr = aerr
		if aerr.Code != "provider_error" || i == len(chain)-1 {
			return nil, aerr
		}
		d.Logger.Warn("auto stream failover: model failed to open, trying next",
			"failed_model", slug, "next_model", chain[i+1], "error", aerr.Message)
	}
	return nil, lastErr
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

func without(slugs []string, skip string) []string {
	out := slugs[:0:0]
	for _, s := range slugs {
		if s != skip {
			out = append(out, s)
		}
	}
	return out
}
