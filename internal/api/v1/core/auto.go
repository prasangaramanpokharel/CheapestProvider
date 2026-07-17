package core

import (
	"context"
	"errors"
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

// ExplicitChain returns the failover chain for an explicitly requested model.
// Paid callers route verbatim. Free callers requesting a model in the open pool
// get that model first with the rest of the pool as failover; requesting a
// premium model gets the open pool instead (downgraded=true). An empty pool or
// any plan-lookup error falls back to the requested slug so chat never blocks
// on this helper.
func (d *Deps) ExplicitChain(ctx context.Context, userID, model string) (chain []string, downgraded bool) {
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil || plan.Price > 0 {
		return []string{model}, false
	}

	candidates, err := d.Store.ListAutoModels(ctx, false)
	if err != nil {
		return []string{model}, false
	}
	pool := make([]string, 0, len(candidates))
	member := false
	for _, c := range candidates {
		if _, ok := d.Registry.Get(c.ProviderSlug); !ok {
			continue
		}
		if c.Slug == model {
			member = true
			continue
		}
		pool = append(pool, c.Slug)
	}
	switch {
	case member:
		return append([]string{model}, pool...), false
	case len(pool) > 0:
		return pool, true
	default:
		return []string{model}, false
	}
}
