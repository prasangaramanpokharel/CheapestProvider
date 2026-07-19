package models

import (
	"encoding/json"
	"time"
)

// AdminUsageLog is a request-log row for the platform-wide admin logs view,
// carrying the owning user's email alongside the usage fields.
type AdminUsageLog struct {
	UsageLog
	UserID    string `json:"user_id"`
	UserEmail string `json:"user_email"`
}

// AdminTransaction is a wallet-ledger row for the platform-wide transactions
// view, carrying the owning user's email.
type AdminTransaction struct {
	WalletTransaction
	UserID    string `json:"user_id"`
	UserEmail string `json:"user_email"`
}

// AdminAPIKey is an API key row for the platform-wide keys view, carrying the
// owning user's email. The secret is never included.
type AdminAPIKey struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	UserEmail  string     `json:"user_email"`
	Name       *string    `json:"name,omitempty"`
	KeyPrefix  string     `json:"key_prefix"`
	Type       string     `json:"type"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// AdminReferral is one referral edge for the admin referrals view: who invited
// whom, its status, and any reward.
type AdminReferral struct {
	ID            string     `json:"id"`
	ReferrerEmail string     `json:"referrer_email"`
	ReferredEmail string     `json:"referred_email"`
	Status        string     `json:"status"`
	RewardCredits float64    `json:"reward_credits"`
	RewardedAt    *time.Time `json:"rewarded_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// AdminWebhookEvent is a payment webhook/IPN event for the admin webhooks view,
// joined to its payment's provider and order.
type AdminWebhookEvent struct {
	ID              string          `json:"id"`
	PaymentID       string          `json:"payment_id"`
	Provider        string          `json:"provider"`
	ProviderEventID string          `json:"provider_event_id"`
	EventType       string          `json:"event_type"`
	Processed       bool            `json:"processed"`
	Payload         json.RawMessage `json:"payload,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// AdminMember is a user holding a role, for the admin Admins/Roles view.
type AdminMember struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Name      *string   `json:"name,omitempty"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
}

// Role is a role definition for the admin Roles view.
type Role struct {
	ID    string `json:"id"`
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Users int    `json:"users"`
}
