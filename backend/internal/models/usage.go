package models

import "time"

// UsageLog is a single request record (dashboard "recent requests" / "Logs").
type UsageLog struct {
	ID               string    `json:"id"`
	Model            *string   `json:"model,omitempty"`
	Provider         *string   `json:"provider,omitempty"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTok    int       `json:"completion_tokens"`
	TotalTokens      int       `json:"total_tokens"`
	CacheReadTokens  int       `json:"cache_read_tokens"`
	CacheWriteTokens int       `json:"cache_write_tokens"`
	EstimatedCost    float64   `json:"estimated_cost"`
	CreditsCharged   float64   `json:"credits_charged"`
	LatencyMs        *int      `json:"latency_ms,omitempty"`
	RequestStatus    string    `json:"request_status"`
	RequestMethod    *string   `json:"request_method,omitempty"`
	RequestPath      *string   `json:"request_path,omitempty"`
	RequestRef       *string   `json:"request_ref,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// UsageSummary aggregates a user's AI usage (dashboard "Usage History").
type UsageSummary struct {
	Requests         int64   `json:"requests"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CreditsSpent     float64 `json:"credits_spent"`
	EstimatedCost    float64 `json:"estimated_cost"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
	SuccessCount     int64   `json:"success_count"`
	ErrorCount       int64   `json:"error_count"`
}

// DailyUsage represents aggregate activity for a single UTC day.
type DailyUsage struct {
	Date             string  `json:"date"`
	Requests         int64   `json:"requests"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CreditsSpent     float64 `json:"credits_spent"`
	EstimatedCost    float64 `json:"estimated_cost"`
	SuccessCount     int64   `json:"success_count"`
	ErrorCount       int64   `json:"error_count"`
}
