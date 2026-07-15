package store

import "context"

// UsageParams describes one usage_logs row. total_tokens is DB-generated.
type UsageParams struct {
	UserID           string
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
		   (user_id, wallet_transaction_id, provider_id, model_id,
		    prompt_tokens, completion_tokens, cache_read_tokens, cache_write_tokens,
		    estimated_cost, credits_charged, latency_ms, request_status,
		    request_method, request_path, request_ref)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
		         NULLIF($13,''), NULLIF($14,''), NULLIF($15,''))
		 RETURNING id`,
		p.UserID, p.WalletTxnID, p.ProviderID, p.ModelID,
		p.PromptTokens, p.CompletionTokens, p.CacheReadTokens, p.CacheWriteTokens,
		p.EstimatedCost, p.CreditsCharged, p.LatencyMs, p.RequestStatus,
		p.RequestMethod, p.RequestPath, p.RequestRef,
	).Scan(&id)
	return id, err
}
