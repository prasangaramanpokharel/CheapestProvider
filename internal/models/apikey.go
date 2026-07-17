package models

import "time"

// APIKey is a gateway credential. The secret itself is never stored.
type APIKey struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Name       *string    `json:"name,omitempty"`
	KeyPrefix  string     `json:"key_prefix"`
	Type       string     `json:"type"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	// SpendLimit is an optional lifetime USD cap; nil means unlimited.
	SpendLimit *float64 `json:"spend_limit,omitempty"`
	// Spent is the key's cumulative charged spend; populated only by ListAPIKeys.
	Spent float64 `json:"spent"`

	// Plain is only populated on creation/rotation, shown to the user once.
	Plain string `json:"plain,omitempty"`
}
