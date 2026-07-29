package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ModelRoute is the routing + pricing info for a requested model slug.
type ModelRoute struct {
	ModelID string
	// Slug is the concrete model slug. It equals the requested slug for a direct
	// lookup, and identifies the chosen model when auto routing forwards upstream.
	Slug string
	// UpstreamModelID is the model name sent to the provider on the wire; empty
	// means "same as Slug". Lets a branded catalog slug map to a different
	// provider-facing name (e.g. deepseek-v4-flash → deepseek-chat).
	UpstreamModelID string
	ProviderID      string
	ProviderSlug    string
	Enabled         bool
	// SupportsImages reports whether this model natively handles image input.
	SupportsImages bool
	// FallbackVision names a registered vision engine used when SupportsImages
	// is false and the request contains images. Empty = no fallback configured.
	FallbackVision string
	// Costs are credits per 1,000,000 tokens; zero if no active pricing row.
	InputCost  float64
	OutputCost float64
	// CacheReadCost is the provider's discounted rate for cached input tokens
	// (credits per 1,000,000 tokens). CacheReadSet reports whether the pricing
	// row actually carried a value: a NULL means the provider gives no cache
	// discount (e.g. Comet bills cached tokens at full input rate), which must
	// NOT be read as "cache is free".
	CacheReadCost float64
	CacheReadSet  bool
	// MarginOverride, when non-nil, replaces the global margin multiplier for
	// this model. nil means "use the platform-wide margin_multiplier".
	MarginOverride *float64
}

// GetModelBySlug resolves a model slug to its provider and active pricing.
// Returns ErrNotFound if the model is not in the catalog.
//
// When the same slug is served by more than one provider, the cheapest
// routable option wins: enabled provider+model with active pricing first,
// then lowest blended (input+output) cost, then lowest provider priority. This
// lowers our provider cost at the same user-facing price. For a single-provider
// slug the result is identical to before.
func (s *Store) GetModelBySlug(ctx context.Context, slug string) (ModelRoute, error) {
	var r ModelRoute
	var input, output, cacheRead *float64
	var upstream, fallback *string
	err := s.pool.QueryRow(ctx,
		`SELECT m.id, m.slug, m.upstream_model_id, p.id, p.slug, (m.enabled AND p.enabled),
		        m.supports_images, m.fallback_vision,
		        pr.input_cost, pr.output_cost, pr.cache_read_cost, m.margin_override
		   FROM models m
		   JOIN providers p ON p.id = m.provider_id
		   LEFT JOIN model_pricing pr
		          ON pr.model_id = m.id AND pr.effective_to IS NULL
		  WHERE m.slug = $1
		  ORDER BY (m.enabled AND p.enabled) DESC,
		           (pr.input_cost IS NOT NULL) DESC,
		           COALESCE(pr.input_cost, 0) + COALESCE(pr.output_cost, 0) ASC,
		           p.priority ASC
		  LIMIT 1`, slug).
		Scan(&r.ModelID, &r.Slug, &upstream, &r.ProviderID, &r.ProviderSlug, &r.Enabled,
			&r.SupportsImages, &fallback,
			&input, &output, &cacheRead, &r.MarginOverride)
	if errors.Is(err, pgx.ErrNoRows) {
		return ModelRoute{}, ErrNotFound
	}
	if err != nil {
		return ModelRoute{}, err
	}
	if upstream != nil {
		r.UpstreamModelID = *upstream
	}
	if fallback != nil {
		r.FallbackVision = *fallback
	}
	if input != nil {
		r.InputCost = *input
	}
	if output != nil {
		r.OutputCost = *output
	}
	if cacheRead != nil {
		r.CacheReadCost = *cacheRead
		r.CacheReadSet = true
	}
	return r, nil
}

// ProviderHostsModel reports whether providerSlug serves modelSlug. The chat
// pipeline uses it to skip the fallback aggregator for models it cannot serve,
// which would otherwise burn retries on a guaranteed model_not_found.
func (s *Store) ProviderHostsModel(ctx context.Context, providerSlug, modelSlug string) (bool, error) {
	var exists bool
	err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (
		    SELECT 1 FROM models m
		      JOIN providers p ON p.id = m.provider_id
		     WHERE p.slug = $1 AND m.slug = $2 AND m.enabled AND p.enabled)`,
		providerSlug, modelSlug).Scan(&exists)
	return exists, err
}

// ListAutoModels returns the routable candidates for model="auto", cheapest
// first. A candidate is enabled (model + provider), has active pricing, and —
// unless includePremium is true — belongs to an open (is_open) provider. The
// caller picks the first candidate whose provider has a registered adapter.
// Ordering: lowest blended (input+output) cost, then provider priority.
func (s *Store) ListAutoModels(ctx context.Context, includePremium bool) ([]ModelRoute, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT m.id, m.slug, p.id, p.slug, true,
		        pr.input_cost, pr.output_cost, pr.cache_read_cost, m.margin_override
		   FROM models m
		   JOIN providers p ON p.id = m.provider_id
		   JOIN model_pricing pr
		          ON pr.model_id = m.id AND pr.effective_to IS NULL
		  WHERE m.enabled AND p.enabled AND ($1 OR p.is_open)
		  ORDER BY pr.input_cost + pr.output_cost ASC, p.priority ASC`, includePremium)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ModelRoute
	for rows.Next() {
		var r ModelRoute
		var input, output, cacheRead *float64
		if err := rows.Scan(&r.ModelID, &r.Slug, &r.ProviderID, &r.ProviderSlug, &r.Enabled,
			&input, &output, &cacheRead, &r.MarginOverride); err != nil {
			return nil, err
		}
		if input != nil {
			r.InputCost = *input
		}
		if output != nil {
			r.OutputCost = *output
		}
		if cacheRead != nil {
			r.CacheReadCost = *cacheRead
			r.CacheReadSet = true
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
