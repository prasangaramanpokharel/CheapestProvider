package models

import "time"

// Plan is a subscription tier. Window caps are spend-based (USD) and bind to
// the plan, so an enrollment never duplicates them.
type Plan struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Price        float64   `json:"price"`         // USD per period
	DurationDays int       `json:"duration_days"` // enrollment length
	Description  *string   `json:"description,omitempty"`
	Limit5hUSD   float64   `json:"limit_5h_usd"`  // rolling 5-hour spend cap
	Limit7dUSD   float64   `json:"limit_7d_usd"`  // rolling 7-day spend cap
	BonusPercent float64   `json:"bonus_percent"` // extra wallet credit granted on purchase
	Status       string    `json:"status"`        // active | inactive
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// PlanEnrollment links a user to a plan for a bounded period.
type PlanEnrollment struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	PlanID     string    `json:"plan_id"`
	StartedAt  time.Time `json:"started_at"`
	ExpiryDate time.Time `json:"expiry_date"`
	Status     string    `json:"status"` // active | cancelled | expired
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// Plan is populated when the enrollment is returned with its plan joined.
	Plan *Plan `json:"plan,omitempty"`
}
