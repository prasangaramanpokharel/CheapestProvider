package store

import "context"

// PlanModelIDs returns the model IDs explicitly allowed for a plan. An empty
// slice means the plan is unrestricted (all models allowed).
func (s *Store) PlanModelIDs(ctx context.Context, planID string) ([]string, error) {
	return s.planModels(ctx,
		`SELECT model_id FROM plan_models WHERE plan_id = $1 ORDER BY model_id`, planID)
}

// PlanModelSlugs returns the model slugs allowed for a plan. Empty = unrestricted.
func (s *Store) PlanModelSlugs(ctx context.Context, planID string) ([]string, error) {
	return s.planModels(ctx,
		`SELECT m.slug FROM plan_models pm
		   JOIN models m ON m.id = pm.model_id
		  WHERE pm.plan_id = $1`, planID)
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
