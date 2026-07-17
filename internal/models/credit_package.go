package models

import "time"

// CreditPackage is an admin-defined top-up bundle that grants bonus credits.
// A user paying Price receives Price * (1 + BonusPercent/100) credits before
// the platform usd_to_credit_rate is applied. Custom top-ups carry no bonus.
type CreditPackage struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Price        float64   `json:"price"`         // USD paid
	BonusPercent float64   `json:"bonus_percent"` // extra credits, e.g. 20 = +20%
	SortOrder    int       `json:"sort_order"`
	Status       string    `json:"status"` // active | inactive
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
