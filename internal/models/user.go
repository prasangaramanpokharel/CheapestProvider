package models

import "time"

// User is a platform account.
type User struct {
	ID              string     `json:"id"`
	Email           string     `json:"email"`
	Name            *string    `json:"name,omitempty"`
	Status          string     `json:"status"`
	PasswordHash    string     `json:"-"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	ReferralCode    string     `json:"referral_code,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Roles and Plan are populated for /auth/me and admin listings (not users columns).
	Roles []string `json:"roles,omitempty"`
	Plan  string   `json:"plan,omitempty"`
}

// AdminUser is a user row enriched with roles and wallet balance for the admin list.
type AdminUser struct {
	User
	Balance float64 `json:"balance"`
}
