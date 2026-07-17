package models

import (
	"encoding/json"
	"time"
)

// Wallet is a user's credit balance (a projection of the ledger).
type Wallet struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	Balance        float64   `json:"balance"`
	LifetimeEarned float64   `json:"lifetime_earned"`
	LifetimeSpent  float64   `json:"lifetime_spent"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// WalletTransaction is one immutable ledger entry.
type WalletTransaction struct {
	ID              string          `json:"id"`
	WalletID        string          `json:"wallet_id"`
	TransactionType string          `json:"transaction_type"`
	Amount          float64         `json:"amount"`
	BalanceAfter    float64         `json:"balance_after"`
	ReferenceType   *string         `json:"reference_type,omitempty"`
	ReferenceID     *string         `json:"reference_id,omitempty"`
	Description     *string         `json:"description,omitempty"`
	Metadata        json.RawMessage `json:"metadata,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}
