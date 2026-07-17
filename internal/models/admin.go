package models

// AdminStats is the platform overview for the admin dashboard.
type AdminStats struct {
	TotalUsers  int64        `json:"total_users"`
	ActiveUsers int64        `json:"active_users"`
	Revenue     RevenueStats `json:"revenue"`
}

// RevenueStats is platform-wide gross revenue (admin analytics).
type RevenueStats struct {
	Requests        int64   `json:"requests"`
	TotalCharged    float64 `json:"total_charged"`     // credits users paid
	TotalCost       float64 `json:"total_cost"`        // provider cost
	GrossRevenue    float64 `json:"gross_revenue"`     // charged − cost
	CacheHits       int64   `json:"cache_hits"`        // requests served from cache
	CacheReadTokens int64   `json:"cache_read_tokens"` // tokens served from cache (saved)
	CacheSavings    float64 `json:"cache_savings"`     // $ charged on hits with zero provider cost
}
