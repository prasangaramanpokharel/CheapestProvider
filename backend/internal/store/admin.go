package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

// ListUsers returns users (with roles + balance) for the admin console. A
// non-empty search filters by email (case-insensitive substring); a non-empty
// status filters by exact user status.
func (s *Store) ListUsers(ctx context.Context, limit, offset int, search, status string) ([]models.AdminUser, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT u.id, u.email, u.name, u.status, u.email_verified_at, u.created_at, u.updated_at,
		        COALESCE(w.balance, 0),
		        COALESCE(array_agg(r.slug) FILTER (WHERE r.slug IS NOT NULL), '{}')
		   FROM users u
		   LEFT JOIN wallets w ON w.user_id = u.id
		   LEFT JOIN user_roles ur ON ur.user_id = u.id
		   LEFT JOIN roles r ON r.id = ur.role_id
		  WHERE ($3 = '' OR u.email ILIKE '%' || $3 || '%')
		    AND ($4 = '' OR u.status = $4)
		  GROUP BY u.id, w.balance
		  ORDER BY u.created_at DESC
		  LIMIT $1 OFFSET $2`, limit, offset, search, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.AdminUser, 0)
	for rows.Next() {
		var a models.AdminUser
		if err := rows.Scan(&a.ID, &a.Email, &a.Name, &a.Status, &a.EmailVerifiedAt,
			&a.CreatedAt, &a.UpdatedAt, &a.Balance, &a.Roles); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountUsers returns the total user count matching the optional email search and status.
func (s *Store) CountUsers(ctx context.Context, search, status string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM users
		  WHERE ($1 = '' OR email ILIKE '%' || $1 || '%')
		    AND ($2 = '' OR status = $2)`, search, status).Scan(&n)
	return n, err
}

// CountUsersByStatus returns a per-status user tally for the console badges.
func (s *Store) CountUsersByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT status, COUNT(*) FROM users WHERE status <> 'deleted' GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]int)
	for rows.Next() {
		var status string
		var n int
		if err := rows.Scan(&status, &n); err != nil {
			return nil, err
		}
		out[status] = n
	}
	return out, rows.Err()
}

// UpdateUserStatus sets a user's status (active/suspended/deleted).
func (s *Store) UpdateUserStatus(ctx context.Context, id, status string) error {
	return s.execOwned(ctx, `UPDATE users SET status = $2 WHERE id = $1`, id, status)
}

// --- providers ---

// ListProviders returns AI providers, most-prioritized first.
func (s *Store) ListProviders(ctx context.Context, limit, offset int) ([]models.Provider, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT id, slug, display_name, enabled, priority, region, health_status, created_at, updated_at
		   FROM providers ORDER BY priority, slug
		   LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Provider, 0)
	for rows.Next() {
		var p models.Provider
		if err := rows.Scan(&p.ID, &p.Slug, &p.DisplayName, &p.Enabled, &p.Priority,
			&p.Region, &p.HealthStatus, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountProviders returns the total provider count.
func (s *Store) CountProviders(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM providers`).Scan(&n)
	return n, err
}

// ProviderUpdate carries optional provider fields to change.
type ProviderUpdate struct {
	Enabled      *bool
	Priority     *int
	HealthStatus *string
	Region       *string
}

// UpdateProvider applies a partial update to a provider.
func (s *Store) UpdateProvider(ctx context.Context, id string, u ProviderUpdate) error {
	return s.execOwned(ctx,
		`UPDATE providers SET
		    enabled       = COALESCE($2, enabled),
		    priority      = COALESCE($3, priority),
		    health_status = COALESCE($4, health_status),
		    region        = COALESCE($5, region)
		  WHERE id = $1`,
		id, u.Enabled, u.Priority, u.HealthStatus, u.Region)
}

// --- models ---

// ListModels returns AI models with provider slug and active pricing.
func (s *Store) ListModels(ctx context.Context, limit, offset int) ([]models.Model, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT m.id, m.provider_id, p.slug, m.slug, m.display_name,
		        m.supports_stream, m.supports_tools, m.supports_images,
		        m.supports_reasoning, m.fallback_vision, m.upstream_model_id,
		        m.context_window, m.enabled, p.enabled, pr.input_cost, pr.output_cost,
		        m.created_at, m.updated_at
		   FROM models m
		   JOIN providers p ON p.id = m.provider_id
		   LEFT JOIN model_pricing pr ON pr.model_id = m.id AND pr.effective_to IS NULL
		  ORDER BY p.slug, m.slug
		  LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Model, 0)
	for rows.Next() {
		var m models.Model
		if err := rows.Scan(&m.ID, &m.ProviderID, &m.ProviderSlug, &m.Slug, &m.DisplayName,
			&m.SupportsStream, &m.SupportsTools, &m.SupportsImages,
			&m.SupportsReason, &m.FallbackVision, &m.UpstreamModelID, &m.ContextWindow,
			&m.Enabled, &m.ProviderEnabled, &m.InputCost, &m.OutputCost, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountModels returns the total model count.
func (s *Store) CountModels(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM models`).Scan(&n)
	return n, err
}

// ModelUpdate carries optional model fields to change.
type ModelUpdate struct {
	Enabled         *bool   `json:"enabled"`
	DisplayName     *string `json:"display_name"`
	UpstreamModelID *string `json:"upstream_model_id"`
	SupportsStream  *bool   `json:"supports_stream"`
	SupportsTools   *bool   `json:"supports_tools"`
	SupportsImages  *bool   `json:"supports_images"`
	SupportsReason  *bool   `json:"supports_reasoning"`
	ContextWindow   *int    `json:"context_window"`
	FallbackVision  *string `json:"fallback_vision"`
}

// UpdateModel applies a partial update to a model.
func (s *Store) UpdateModel(ctx context.Context, id string, u ModelUpdate) error {
	return s.execOwned(ctx,
		`UPDATE models SET
		    enabled            = COALESCE($2, enabled),
		    display_name       = COALESCE($3, display_name),
		    upstream_model_id  = COALESCE($4, upstream_model_id),
		    supports_stream    = COALESCE($5, supports_stream),
		    supports_tools     = COALESCE($6, supports_tools),
		    supports_images    = COALESCE($7, supports_images),
		    supports_reasoning = COALESCE($8, supports_reasoning),
		    context_window     = COALESCE($9, context_window),
		    fallback_vision    = COALESCE($10, fallback_vision)
		  WHERE id = $1`,
		id, u.Enabled, u.DisplayName, u.UpstreamModelID,
		u.SupportsStream, u.SupportsTools, u.SupportsImages, u.SupportsReason,
		u.ContextWindow, u.FallbackVision)
}

// ModelCreate carries the fields to create a catalog model plus its initial
// price. ProviderSlug picks the provider; UpstreamModelID is the wire name sent
// to that provider (empty = same as Slug).
type ModelCreate struct {
	ProviderSlug    string
	Slug            string
	DisplayName     string
	UpstreamModelID string
	InputCost       float64
	OutputCost      float64
	CacheReadCost   *float64
	Enabled         bool
	SupportsStream  bool
	SupportsTools   bool
	SupportsImages  bool
	SupportsReason  bool
	ContextWindow   *int
	FallbackVision  *string
}

// CreateModel inserts a model under the named provider and opens its first
// active price, in one transaction. Returns ErrNotFound if the provider slug is
// unknown and ErrDuplicate if the provider already has a model with that slug.
func (s *Store) CreateModel(ctx context.Context, c ModelCreate) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var providerID string
	err = tx.QueryRow(ctx, `SELECT id FROM providers WHERE slug = $1`, c.ProviderSlug).Scan(&providerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	var upstream *string
	if c.UpstreamModelID != "" {
		upstream = &c.UpstreamModelID
	}
	var modelID string
	err = tx.QueryRow(ctx,
		`INSERT INTO models (provider_id, slug, display_name, upstream_model_id, enabled,
		                     supports_stream, supports_tools, supports_images,
		                     supports_reasoning, fallback_vision, context_window)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
		providerID, c.Slug, c.DisplayName, upstream, c.Enabled,
		c.SupportsStream, c.SupportsTools, c.SupportsImages, c.SupportsReason,
		c.FallbackVision, c.ContextWindow).Scan(&modelID)
	if isUniqueViolation(err) {
		return "", ErrDuplicate
	}
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost, cache_read_cost)
		 VALUES ($1, $2, $3, $4)`,
		modelID, c.InputCost, c.OutputCost, c.CacheReadCost); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return modelID, nil
}

// UpsertModelPricing closes the current active price and inserts a new one,
// preserving pricing history (time-versioned). Costs are credits per 1M tokens.
func (s *Store) UpsertModelPricing(ctx context.Context, modelID string, inputCost, outputCost float64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM models WHERE id=$1)`, modelID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}

	if _, err := tx.Exec(ctx,
		`UPDATE model_pricing SET effective_to = now() WHERE model_id = $1 AND effective_to IS NULL`,
		modelID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO model_pricing (model_id, input_cost, output_cost) VALUES ($1, $2, $3)`,
		modelID, inputCost, outputCost); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// --- analytics / payments ---

// AdminStats returns the platform overview (counts + revenue).
func (s *Store) AdminStats(ctx context.Context) (models.AdminStats, error) {
	var a models.AdminStats
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*), count(*) FILTER (WHERE status='active') FROM users`).
		Scan(&a.TotalUsers, &a.ActiveUsers); err != nil {
		return a, err
	}
	rev, err := s.PlatformRevenue(ctx)
	if err != nil {
		return a, err
	}
	a.Revenue = rev
	return a, nil
}

// GetUserByIDForAdmin is a convenience returning a user regardless of status.
func (s *Store) GetUserByIDForAdmin(ctx context.Context, id string) (models.User, error) {
	var u models.User
	var pw *string
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, name, status, password_hash, email_verified_at, referral_code, created_at, updated_at
		   FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.Status, &pw, &u.EmailVerifiedAt, &u.ReferralCode, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	return u, err
}
