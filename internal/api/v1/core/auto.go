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
	plan, err := d.EffectivePlan(ctx, userID)
	if err != nil {
		return "", err
	}
	includePremium := plan.Price > 0

	candidates, err := d.Store.ListAutoModels(ctx, includePremium)
	if err != nil {
		return "", err
	}
	for _, c := range candidates {
		if _, ok := d.Registry.Get(c.ProviderSlug); ok {
			return c.Slug, nil
		}
	}
	return "", ErrNoAutoModel
}
