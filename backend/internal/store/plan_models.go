package store

import "context"

// PlanModelIDs returns the model IDs explicitly allowed for a plan. An empty
// slice means the plan is unrestricted (all models allowed).
func (s *Store) PlanModelIDs(ctx context.Context, planID string) ([]string, error) {
	return s.planModels(ctx,
		`SELECT model_id FROM plan_models WHERE plan_id = $1 ORDER BY model_id`, planID)
}

// PlanModelSlugs returns the model slugs allowed for a plan. Empty = unrestricted.
// A disabled model (model or provider) drops out of the allowlist so routing
// downgrades to the next available model rather than surfacing a hard 403.
func (s *Store) PlanModelSlugs(ctx context.Context, planID string) ([]string, error) {
	return s.planModels(ctx,
		`SELECT m.slug FROM plan_models pm
		   JOIN models m ON m.id = pm.model_id
		   JOIN providers p ON p.id = m.provider_id
		  WHERE pm.plan_id = $1 AND m.enabled AND p.enabled`, planID)
}

// PlanModelRoutes returns a plan's allowed models as routable candidates,
// cheapest first. No is_open gate — an explicit assignment is authoritative.
func (s *Store) PlanModelRoutes(ctx context.Context, planID string) ([]ModelRoute, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT m.id, m.slug, p.id, p.slug, true,
		        pr.input_cost, pr.output_cost, pr.cache_read_cost, m.margin_override
		   FROM plan_models pm
		   JOIN models m ON m.id = pm.model_id
		   JOIN providers p ON p.id = m.provider_id
		   JOIN model_pricing pr ON pr.model_id = m.id AND pr.effective_to IS NULL
		  WHERE pm.plan_id = $1 AND m.enabled AND p.enabled
		  ORDER BY pr.input_cost + pr.output_cost ASC, p.priority ASC`, planID)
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

// SetPlanModels replaces a plan's allowed models with modelIDs. An empty slice
// clears the allowlist, making the plan unrestricted again.
func (s *Store) SetPlanModels(ctx context.Context, planID string, modelIDs []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM plan_models WHERE plan_id = $1`, planID); err != nil {
		return err
	}
	if len(modelIDs) > 0 {
		if _, err := tx.Exec(ctx,
			`INSERT INTO plan_models (plan_id, model_id)
			 SELECT $1, unnest($2::uuid[])
			 ON CONFLICT (plan_id, model_id) DO NOTHING`,
			planID, modelIDs); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) planModels(ctx context.Context, query, planID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, query, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
