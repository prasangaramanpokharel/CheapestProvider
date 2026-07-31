package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

const apiKeyCols = `id, user_id, name, key_prefix, type, expires_at, last_used_at, revoked_at, created_at, updated_at, spend_limit_usd`

// lastUsedResolution is how stale an api_keys.last_used_at may be before it is
// rewritten. It bounds the write rate per key regardless of request volume.
const lastUsedResolution = time.Minute

// CreateAPIKey inserts a new API key (secret already hashed by the caller).
func (s *Store) CreateAPIKey(ctx context.Context, userID string, name *string, keyType, prefix, hash string, spendLimit *float64, expiresAt *time.Time) (models.APIKey, error) {
	var k models.APIKey
	err := s.pool.QueryRow(ctx,
		`INSERT INTO api_keys (user_id, name, key_prefix, key_hash, type, spend_limit_usd, expires_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING `+apiKeyCols,
		userID, name, prefix, hash, keyType, spendLimit, expiresAt,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.Type, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt, &k.SpendLimit)
	return k, err
}

// ListAPIKeys returns a user's API keys, newest first, each with cumulative
// spend aggregated from usage_logs (single query, no N+1).
func (s *Store) ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT k.id, k.user_id, k.name, k.key_prefix, k.type, k.expires_at, k.last_used_at,
		        k.revoked_at, k.created_at, k.updated_at, k.spend_limit_usd,
		        COALESCE(s.spent, 0)
		   FROM api_keys k
		   LEFT JOIN (
		     SELECT api_key_id, SUM(credits_charged) AS spent
		       FROM usage_logs WHERE api_key_id IS NOT NULL GROUP BY api_key_id
		   ) s ON s.api_key_id = k.id
		  WHERE k.user_id = $1
		  ORDER BY k.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.APIKey, 0)
	for rows.Next() {
		var k models.APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.Type, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt, &k.SpendLimit, &k.Spent); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// GetAPIKey returns one API key owned by userID.
func (s *Store) GetAPIKey(ctx context.Context, userID, id string) (models.APIKey, error) {
	var k models.APIKey
	err := s.pool.QueryRow(ctx, `SELECT `+apiKeyCols+` FROM api_keys WHERE id = $1 AND user_id = $2`, id, userID).
		Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.Type, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt, &k.SpendLimit)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.APIKey{}, ErrNotFound
	}
	return k, err
}

// UpdateAPIKeyName renames an API key.
func (s *Store) UpdateAPIKeyName(ctx context.Context, userID, id string, name *string) error {
	return s.execOwned(ctx, `UPDATE api_keys SET name = $3 WHERE id = $1 AND user_id = $2`, id, userID, name)
}

// UpdateAPIKeySpendLimit sets (or clears, when limit is nil) a key's lifetime cap.
func (s *Store) UpdateAPIKeySpendLimit(ctx context.Context, userID, id string, limit *float64) error {
	return s.execOwned(ctx, `UPDATE api_keys SET spend_limit_usd = $3 WHERE id = $1 AND user_id = $2`, id, userID, limit)
}

// APIKeySpend returns a key's cumulative charged spend, used to enforce its cap.
func (s *Store) APIKeySpend(ctx context.Context, apiKeyID string) (float64, error) {
	var spent float64
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(credits_charged), 0) FROM usage_logs WHERE api_key_id = $1`, apiKeyID).
		Scan(&spent)
	return spent, err
}

// SetAPIKeyRevoked enables (revoked=false) or disables (revoked=true) a key.
func (s *Store) SetAPIKeyRevoked(ctx context.Context, userID, id string, revoked bool) error {
	sql := `UPDATE api_keys SET revoked_at = NULL WHERE id = $1 AND user_id = $2`
	if revoked {
		sql = `UPDATE api_keys SET revoked_at = now() WHERE id = $1 AND user_id = $2`
	}
	return s.execOwned(ctx, sql, id, userID)
}

// RotateAPIKeySecret replaces a key's secret (hash + prefix) in place.
func (s *Store) RotateAPIKeySecret(ctx context.Context, userID, id, prefix, hash string) error {
	return s.execOwned(ctx,
		`UPDATE api_keys SET key_hash = $3, key_prefix = $4, revoked_at = NULL WHERE id = $1 AND user_id = $2`,
		id, userID, hash, prefix)
}

// DeleteAPIKey removes an API key.
func (s *Store) DeleteAPIKey(ctx context.Context, userID, id string) error {
	return s.execOwned(ctx, `DELETE FROM api_keys WHERE id = $1 AND user_id = $2`, id, userID)
}

func (s *Store) execOwned(ctx context.Context, sql string, args ...any) error {
	ct, err := s.pool.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AuthenticateAPIKey resolves a key hash to its user and key, enforcing that the
// key is live (not revoked/expired) and the user is active. Updates last_used_at.
func (s *Store) AuthenticateAPIKey(ctx context.Context, keyHash string) (models.User, models.APIKey, error) {
	var u models.User
	var k models.APIKey
	err := s.pool.QueryRow(ctx,
		`SELECT k.id, k.user_id, k.name, k.key_prefix, k.type, k.expires_at, k.last_used_at, k.revoked_at, k.created_at, k.updated_at, k.spend_limit_usd,
		        u.id, u.email, u.name, u.status, u.created_at, u.updated_at
		   FROM api_keys k
		   JOIN users u ON u.id = k.user_id
		  WHERE k.key_hash = $1
		    AND k.revoked_at IS NULL
		    AND (k.expires_at IS NULL OR k.expires_at > now())
		    AND u.status = 'active'`,
		keyHash,
	).Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.Type, &k.ExpiresAt, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt, &k.UpdatedAt, &k.SpendLimit,
		&u.ID, &u.Email, &u.Name, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, models.APIKey{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, models.APIKey{}, err
	}

	// Best-effort last-used timestamp, throttled: this runs on every authenticated
	// data-plane request, and a per-request write on a hot key row costs a round
	// trip plus WAL/index churn for a field that only needs minute granularity.
	if k.LastUsedAt == nil || time.Since(*k.LastUsedAt) > lastUsedResolution {
		_, _ = s.pool.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, k.ID)
	}
	return u, k, nil
}
