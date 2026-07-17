package models

import "time"

// RedeemCode is a single-use voucher granting wallet credit and/or a plan.
type RedeemCode struct {
	ID        string     `json:"id"`
	Code      string     `json:"code"`
	Credit    float64    `json:"credit"`
	Currency  string     `json:"currency"`
	Status    string     `json:"status"` // active | claimed | expired | disabled
	PlanID    *string    `json:"plan_id,omitempty"`
	PlanName  *string    `json:"plan_name,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	ClaimedBy *string    `json:"claimed_by,omitempty"` // claimant email
	ClaimedAt *time.Time `json:"claimed_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
