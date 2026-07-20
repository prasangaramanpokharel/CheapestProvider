package core

import (
	"context"
	"errors"
	"time"

	"github.com/prasanga/ai-gateway/internal/models"
)

// ErrNoAutoModel means no routable model is available for auto routing: either
// the catalog has no priced candidate for the caller's tier, or none of the
// candidates' providers has a registered adapter (API key configured).
var ErrNoAutoModel = errors.New("no auto model available")

// ResolveAuto picks the concrete model slug for a model="auto" request. Free
// (price-0) callers route to the open pool only; paid callers may also route to
// premium providers. Within the eligible set the cheapest candidate whose
// provider has a registered adapter wins, so we never route to a provider with
// no API key. Returns ErrNoAutoModel when nothing is routable.
func (d *Deps) ResolveAuto(ctx context.Context, userID string) (string, error) {
	chain, err := d.ResolveAutoChain(ctx, userID)
	if err != nil {
		return "", err
	}
	if len(chain) == 0 {
		return "", ErrNoAutoModel
	}
	return chain[0], nil
}

// ResolveAutoChain returns the ordered list of model slugs an "auto" request may
// use, cheapest first, filtered to providers with a registered adapter. Callers
// try them in order so a runtime provider failure (quota, 5xx, outage) fails over
// to the next model instead of surfacing an error. Empty slice means nothing is
// routable (caller maps to ErrNoAutoModel / 503).
func (d *Deps) ResolveAutoChain(ctx context.Context, userID string) ([]string, error) {
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil {
		return nil, err
	}
	return d.ResolveAutoChainForPlan(ctx, plan)
}

// ResolveAutoChainForPlan is ResolveAutoChain with the plan already resolved, so
// the hot path can reuse a single plan lookup.
func (d *Deps) ResolveAutoChainForPlan(ctx context.Context, plan models.Plan) ([]string, error) {
	includePremium := plan.Price > 0

	candidates, err := d.Store.ListAutoModels(ctx, includePremium)
	if err != nil {
		return nil, err
	}
	chain := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if _, ok := d.Registry.Get(c.ProviderSlug); ok {
			chain = append(chain, c.Slug)
		}
	}
	return chain, nil
}

// PlanAllowedChain returns the plan's allowed models, cheapest-first and filtered
// to providers with a registered adapter — the downgrade target when a caller
// requests a model outside their plan. Empty means the plan is unrestricted (all
// models allowed) or none of its allowed models is currently routable.
func (d *Deps) PlanAllowedChain(ctx context.Context, plan models.Plan) ([]string, error) {
	allowed, err := d.Store.PlanModelSlugs(ctx, plan.ID)
	if err != nil || len(allowed) == 0 {
		return nil, err
	}
	set := make(map[string]bool, len(allowed))
	for _, s := range allowed {
		set[s] = true
	}
	candidates, err := d.Store.ListAutoModels(ctx, plan.Price > 0)
	if err != nil {
		return nil, err
	}
	chain := make([]string, 0, len(allowed))
	for _, c := range candidates {
		if set[c.Slug] {
			if _, ok := d.Registry.Get(c.ProviderSlug); ok {
				chain = append(chain, c.Slug)
			}
		}
	}
	return chain, nil
}

// openPool returns routable open-pool slugs, cached briefly to keep explicit
// free-plan requests off the catalog query.
func (d *Deps) openPool(ctx context.Context) ([]string, error) {
	d.poolMu.Lock()
	defer d.poolMu.Unlock()
	if time.Now().Before(d.poolExp) {
		return d.pool, nil
	}
	candidates, err := d.Store.ListAutoModels(ctx, false)
	if err != nil {
		return nil, err
	}
	pool := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if _, ok := d.Registry.Get(c.ProviderSlug); ok {
			pool = append(pool, c.Slug)
		}
	}
	d.pool, d.poolExp = pool, time.Now().Add(30*time.Second)
	return pool, nil
}

// ExplicitChain returns the failover chain for an explicitly requested model.
// Paid plans route verbatim; free plans get the open pool as failover, or as a
// transparent downgrade when the slug is premium. Fails open to the raw slug.
func (d *Deps) ExplicitChain(ctx context.Context, userID, model string) (chain []string, downgraded bool) {
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil {
		return []string{model}, false
	}
	return d.ExplicitChainForPlan(ctx, plan, model)
}

// ExplicitChainForPlan is ExplicitChain with the plan already resolved.
func (d *Deps) ExplicitChainForPlan(ctx context.Context, plan models.Plan, model string) (chain []string, downgraded bool) {
	if plan.Price > 0 {
		return []string{model}, false
	}
	pool, err := d.openPool(ctx)
	if err != nil {
		return []string{model}, false
	}
	rest := make([]string, 0, len(pool))
	member := false
	for _, slug := range pool {
		if slug == model {
			member = true
			continue
		}
		rest = append(rest, slug)
	}
	switch {
	case member:
		return append([]string{model}, rest...), false
	case len(rest) > 0:
		return rest, true
	default:
		return []string{model}, false
	}
}
