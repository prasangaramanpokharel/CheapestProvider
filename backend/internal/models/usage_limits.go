package models

// UsageWindow is spend in a rolling window measured against a plan cap.
type UsageWindow struct {
	Window    string  `json:"window"`    // "5h" | "7d"
	SpentUSD  float64 `json:"spent_usd"` // spend in the window
	LimitUSD  float64 `json:"limit_usd"` // plan cap (0 = unlimited)
	Remaining float64 `json:"remaining"` // max(limit - spent, 0)
}

// UsageLimits is the plan-window view shown on /usage.
type UsageLimits struct {
	Plan    string        `json:"plan"`
	Windows []UsageWindow `json:"windows"`
}
