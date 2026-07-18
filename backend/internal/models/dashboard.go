package models

// Dashboard is the user's home overview.
type Dashboard struct {
	Wallet         Wallet       `json:"wallet"`
	Usage          UsageSummary `json:"usage"`
	ActiveAPIKeys  int64        `json:"active_api_keys"`
	TopModels      []ModelUsage `json:"top_models"`
	RecentRequests []UsageLog   `json:"recent_requests"`
}

// ModelUsage is per-model aggregate usage (dashboard "top models").
type ModelUsage struct {
	Model    string  `json:"model"`
	Requests int64   `json:"requests"`
	Tokens   int64   `json:"tokens"`
	Credits  float64 `json:"credits"`
}
