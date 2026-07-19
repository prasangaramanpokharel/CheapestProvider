package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

// GetMarginMultiplier returns the platform markup applied to provider cost.
// Returns ErrNotFound if unset; callers should default to 1.0 (charge at cost).
func (s *Store) GetMarginMultiplier(ctx context.Context) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key = 'margin_multiplier'`).
		Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return v, err
}

// UsageSummary returns a user's aggregate usage across all requests.
func (s *Store) UsageSummary(ctx context.Context, userID string) (models.UsageSummary, error) {
	var u models.UsageSummary
	err := s.pool.QueryRow(ctx,
		`SELECT count(*),
		        COALESCE(sum(prompt_tokens), 0),
		        COALESCE(sum(completion_tokens), 0),
		        COALESCE(sum(total_tokens), 0),
		        COALESCE(sum(cache_read_tokens), 0),
		        COALESCE(sum(cache_write_tokens), 0),
		        COALESCE(sum(credits_charged), 0),
		        COALESCE(sum(estimated_cost), 0),
		        COALESCE(avg(latency_ms), 0),
		        COALESCE(sum(CASE WHEN request_status = 'success' THEN 1 ELSE 0 END), 0),
		        COALESCE(sum(CASE WHEN request_status = 'error' THEN 1 ELSE 0 END), 0)
		   FROM usage_logs WHERE user_id = $1`, userID).
		Scan(&u.Requests, &u.PromptTokens, &u.CompletionTokens, &u.TotalTokens,
			&u.CacheReadTokens, &u.CacheWriteTokens, &u.CreditsSpent, &u.EstimatedCost,
			&u.AvgLatencyMs, &u.SuccessCount, &u.ErrorCount)
	return u, err
}

// GetUSDToCreditRate returns credits awarded per 1 USD (default 1.0 if unset).
func (s *Store) GetUSDToCreditRate(ctx context.Context) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key = 'usd_to_credit_rate'`).
		Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return v, err
}

// GetMinTopUpUSD returns the minimum allowed plain wallet top-up in USD.
// Returns 0 (no minimum) if the setting is absent.
func (s *Store) GetMinTopUpUSD(ctx context.Context) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key = 'min_topup_usd'`).
		Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

// GetUSDToNPR returns the Nepali rupees per 1 USD used for NPR payment pricing.
func (s *Store) GetUSDToNPR(ctx context.Context) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key = 'usd_to_npr'`).
		Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return v, err
}

// GetReferralReward returns the credits awarded to each side of a referral.
func (s *Store) GetReferralReward(ctx context.Context) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx,
		`SELECT (value #>> '{}')::float8 FROM platform_settings WHERE key = 'referral_reward_credits'`).
		Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return v, err
}

// ListSettings returns all configurable platform settings.
func (s *Store) ListSettings(ctx context.Context) ([]models.Setting, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT key, value, description, updated_at FROM platform_settings ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Setting, 0)
	for rows.Next() {
		var st models.Setting
		if err := rows.Scan(&st.Key, &st.Value, &st.Description, &st.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// SetSetting upserts a platform setting value (JSON).
func (s *Store) SetSetting(ctx context.Context, key string, value json.RawMessage) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO platform_settings (key, value) VALUES ($1, $2)
		 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now()`,
		key, value)
	return err
}

// PlatformRevenue returns gross revenue and cache effectiveness across all
// usage (admin analytics).
func (s *Store) PlatformRevenue(ctx context.Context) (models.RevenueStats, error) {
	var r models.RevenueStats
	err := s.pool.QueryRow(ctx,
		`SELECT count(*),
		        COALESCE(sum(credits_charged), 0),
		        COALESCE(sum(estimated_cost), 0),
		        COALESCE(sum(credits_charged - estimated_cost), 0),
		        COALESCE(count(*) FILTER (WHERE cache_read_tokens > 0), 0),
		        COALESCE(sum(cache_read_tokens), 0),
		        COALESCE(sum(credits_charged) FILTER (WHERE cache_read_tokens > 0 AND estimated_cost = 0), 0)
		   FROM usage_logs`).
		Scan(&r.Requests, &r.TotalCharged, &r.TotalCost, &r.GrossRevenue,
			&r.CacheHits, &r.CacheReadTokens, &r.CacheSavings)
	return r, err
}
