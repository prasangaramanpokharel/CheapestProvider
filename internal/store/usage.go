package store

import (
	"context"
	"time"
)

// UsageParams describes one usage_logs row. total_tokens is DB-generated.
type UsageParams struct {
	UserID           string
	APIKeyID         *string
	WalletTxnID      *string
	ProviderID       *string
	ModelID          *string
	PromptTokens     int
	CompletionTokens int
	CacheReadTokens  int
	CacheWriteTokens int
	EstimatedCost    float64 // credits
	CreditsCharged   float64
	LatencyMs        int
	RequestStatus    string // usage_request_status enum
	RequestMethod    string
	RequestPath      string
	RequestRef       string
}

// InsertUsageLog records a single AI request.
func (s *Store) InsertUsageLog(ctx context.Context, p UsageParams) (string, error) {
	var id string
	err := s.pool.QueryRow(ctx,
		`INSERT INTO usage_logs
		   (user_id, api_key_id, wallet_transaction_id, provider_id, model_id,
		    prompt_tokens, completion_tokens, cache_read_tokens, cache_write_tokens,
		    estimated_cost, credits_charged, latency_ms, request_status,
		    request_method, request_path, request_ref)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13,
		         NULLIF($14,''), NULLIF($15,''), NULLIF($16,''))
		 RETURNING id`,
		p.UserID, p.APIKeyID, p.WalletTxnID, p.ProviderID, p.ModelID,
		p.PromptTokens, p.CompletionTokens, p.CacheReadTokens, p.CacheWriteTokens,
		p.EstimatedCost, p.CreditsCharged, p.LatencyMs, p.RequestStatus,
		p.RequestMethod, p.RequestPath, p.RequestRef,
	).Scan(&id)
	return id, err
}

// RollupUsageDaily recomputes the usage_daily aggregate for the given day (a
// UTC calendar date) in a single upsert. It re-aggregates the whole day from
// usage_logs so it is idempotent — running it repeatedly converges to the true
// totals, which lets a periodic worker refresh recent days cheaply.
func (s *Store) RollupUsageDaily(ctx context.Context, day time.Time) (int64, error) {
	d := day.UTC().Format("2006-01-02")
	ct, err := s.pool.Exec(ctx,
		`INSERT INTO usage_daily
		   (user_id, day, requests, prompt_tokens, completion_tokens, total_tokens,
		    credits_charged, estimated_cost, success_count, error_count, updated_at)
		 SELECT user_id, $1::date,
		        count(*),
		        COALESCE(sum(prompt_tokens), 0),
		        COALESCE(sum(completion_tokens), 0),
		        COALESCE(sum(total_tokens), 0),
		        COALESCE(sum(credits_charged), 0),
		        COALESCE(sum(estimated_cost), 0),
		        COALESCE(sum(CASE WHEN request_status = 'success' THEN 1 ELSE 0 END), 0),
		        COALESCE(sum(CASE WHEN request_status = 'error' THEN 1 ELSE 0 END), 0),
		        now()
		   FROM usage_logs
		  WHERE created_at >= $1::date AND created_at < ($1::date + INTERVAL '1 day')
		  GROUP BY user_id
		 ON CONFLICT (user_id, day) DO UPDATE SET
		   requests = EXCLUDED.requests,
		   prompt_tokens = EXCLUDED.prompt_tokens,
		   completion_tokens = EXCLUDED.completion_tokens,
		   total_tokens = EXCLUDED.total_tokens,
		   credits_charged = EXCLUDED.credits_charged,
		   estimated_cost = EXCLUDED.estimated_cost,
		   success_count = EXCLUDED.success_count,
		   error_count = EXCLUDED.error_count,
		   updated_at = now()`, d)
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}
