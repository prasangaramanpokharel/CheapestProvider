package store

import (
	"context"
	"strconv"
	"strings"

	"github.com/prasanga/ai-gateway/internal/models"
)

// UsageLogFilter narrows a ListUsageLogs query. Zero values are ignored.
type UsageLogFilter struct {
	Status string // request_status
	Model  string // model slug (exact)
	Search string // matches model slug, request_ref, or path
	Limit  int
	Offset int
}

// ListUsageLogs returns a user's request logs, newest first, with filters.
func (s *Store) ListUsageLogs(ctx context.Context, userID string, f UsageLogFilter) ([]models.UsageLog, error) {
	where, args := usageLogWhere(userID, f)
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)
	limIdx := strconv.Itoa(len(args))
	args = append(args, f.Offset)
	offIdx := strconv.Itoa(len(args))

	q := `SELECT ul.id, m.slug, p.slug, ul.prompt_tokens, ul.completion_tokens, ul.total_tokens,
	             ul.cache_read_tokens, ul.cache_write_tokens, ul.estimated_cost, ul.credits_charged,
	             ul.latency_ms, ul.request_status, ul.request_method, ul.request_path, ul.request_ref, ul.created_at
	        FROM usage_logs ul
	        LEFT JOIN models m ON m.id = ul.model_id
	        LEFT JOIN providers p ON p.id = ul.provider_id
	       WHERE ` + strings.Join(where, " AND ") +
		` ORDER BY ul.created_at DESC LIMIT $` + limIdx + ` OFFSET $` + offIdx

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.UsageLog, 0)
	for rows.Next() {
		var u models.UsageLog
		if err := rows.Scan(&u.ID, &u.Model, &u.Provider, &u.PromptTokens, &u.CompletionTok, &u.TotalTokens,
			&u.CacheReadTokens, &u.CacheWriteTokens, &u.EstimatedCost, &u.CreditsCharged,
			&u.LatencyMs, &u.RequestStatus, &u.RequestMethod, &u.RequestPath, &u.RequestRef, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// CountUsageLogs returns the total rows matching a filter (for pagination).
func (s *Store) CountUsageLogs(ctx context.Context, userID string, f UsageLogFilter) (int64, error) {
	where, args := usageLogWhere(userID, f)
	q := `SELECT count(*) FROM usage_logs ul
	        LEFT JOIN models m ON m.id = ul.model_id
	       WHERE ` + strings.Join(where, " AND ")
	var n int64
	err := s.pool.QueryRow(ctx, q, args...).Scan(&n)
	return n, err
}

// usageLogWhere builds the shared WHERE clause + args for list and count.
func usageLogWhere(userID string, f UsageLogFilter) ([]string, []any) {
	args := []any{userID}
	where := []string{"ul.user_id = $1"}
	if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, "ul.request_status = $"+strconv.Itoa(len(args)))
	}
	if f.Model != "" {
		args = append(args, f.Model)
		where = append(where, "m.slug = $"+strconv.Itoa(len(args)))
	}
	if f.Search != "" {
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		i := strconv.Itoa(len(args))
		where = append(where, "(lower(coalesce(m.slug,'')) LIKE $"+i+" OR lower(coalesce(ul.request_ref,'')) LIKE $"+i+" OR lower(coalesce(ul.request_path,'')) LIKE $"+i+")")
	}
	return where, args
}
