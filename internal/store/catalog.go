package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ModelRoute is the routing + pricing info for a requested model slug.
type ModelRoute struct {
	ModelID      string
	ProviderID   string
	ProviderSlug string
	Enabled      bool
	// Costs are credits per 1,000,000 tokens; zero if no active pricing row.
	InputCost  float64
	OutputCost float64
}

// GetModelBySlug resolves a model slug to its provider and active pricing.
// Returns ErrNotFound if the model is not in the catalog.
func (s *Store) GetModelBySlug(ctx context.Context, slug string) (ModelRoute, error) {
	var r ModelRoute
	var input, output *float64
	err := s.pool.QueryRow(ctx,
		`SELECT m.id, p.id, p.slug, (m.enabled AND p.enabled),
		        pr.input_cost, pr.output_cost
		   FROM models m
		   JOIN providers p ON p.id = m.provider_id
		   LEFT JOIN model_pricing pr
		          ON pr.model_id = m.id AND pr.effective_to IS NULL
		  WHERE m.slug = $1`, slug).
		Scan(&r.ModelID, &r.ProviderID, &r.ProviderSlug, &r.Enabled, &input, &output)
	if errors.Is(err, pgx.ErrNoRows) {
		return ModelRoute{}, ErrNotFound
	}
	if err != nil {
		return ModelRoute{}, err
	}
	if input != nil {
		r.InputCost = *input
	}
	if output != nil {
		r.OutputCost = *output
	}
	return r, nil
}
