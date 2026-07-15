package store

import (
	"context"

	"github.com/prasanga/ai-gateway/internal/models"
)

// CountActiveAPIKeys returns how many live (non-revoked) keys a user has.
func (s *Store) CountActiveAPIKeys(ctx context.Context, userID string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM api_keys WHERE user_id = $1 AND revoked_at IS NULL`, userID).Scan(&n)
	return n, err
}

// RecentUsage returns a user's most recent requests.
func (s *Store) RecentUsage(ctx context.Context, userID string, limit int) ([]models.UsageLog, error) {
	return s.ListUsageLogs(ctx, userID, UsageLogFilter{Limit: limit})
}

// TopModels returns a user's most-used models by request count.
func (s *Store) TopModels(ctx context.Context, userID string, limit int) ([]models.ModelUsage, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT COALESCE(m.slug, 'unknown'), count(*), COALESCE(sum(ul.total_tokens), 0), COALESCE(sum(ul.credits_charged), 0)
		   FROM usage_logs ul
		   LEFT JOIN models m ON m.id = ul.model_id
		  WHERE ul.user_id = $1
		  GROUP BY m.slug
		  ORDER BY count(*) DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.ModelUsage, 0)
	for rows.Next() {
		var mu models.ModelUsage
		if err := rows.Scan(&mu.Model, &mu.Requests, &mu.Tokens, &mu.Credits); err != nil {
			return nil, err
		}
		out = append(out, mu)
	}
	return out, rows.Err()
}
