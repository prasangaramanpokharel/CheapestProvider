package models

import "time"

// Payment is a credit top-up via a payment provider.
type Payment struct {
	ID                string     `json:"id"`
	UserID            string     `json:"user_id"`
	Provider          string     `json:"provider"`
	ExternalPaymentID *string    `json:"external_payment_id,omitempty"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	CreditsAwarded    float64    `json:"credits_awarded"`
	Status            string     `json:"status"`
	PaymentURL        string     `json:"payment_url,omitempty"` // hosted checkout link (resume while pending)
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}
