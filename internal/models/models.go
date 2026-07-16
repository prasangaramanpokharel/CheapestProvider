// Package models holds the gateway's domain structs (mirroring DB rows).
package models

import (
	"encoding/json"
	"time"
)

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

	// Roles is populated for /auth/me and admin listings (not a users column).
	Roles []string `json:"roles,omitempty"`
}

// ReferralOverview is the Refer & Earn page payload.
type ReferralOverview struct {
	Code            string          `json:"code"`
	InviteLink      string          `json:"invite_link"`
	FriendsSignedUp int64           `json:"friends_signed_up"`
	CreditsEarned   float64         `json:"credits_earned"`
	Pending         int64           `json:"pending"`
	RewardEach      float64         `json:"reward_each"`
	Recent          []ReferralEntry `json:"recent"`
}

// ReferralEntry is one row of "Recent referrals".
type ReferralEntry struct {
	Friend    string    `json:"friend"` // masked email
	Status    string    `json:"status"` // pending | rewarded
	Credit    float64   `json:"credit"` // reward_credits (0 while pending)
	CreatedAt time.Time `json:"created_at"`
}

// AdminReferralInfo is the referral trace shown on the admin user drill-down:
// who invited this user, how many they have invited, and credits earned.
type AdminReferralInfo struct {
	ReferredByEmail string  `json:"referred_by_email,omitempty"`
	ReferredByCode  string  `json:"referred_by_code,omitempty"`
	FriendsReferred int64   `json:"friends_referred"`
	CreditsEarned   float64 `json:"credits_earned"`
}

// AdminUser is a user row enriched with roles and wallet balance for the admin list.
type AdminUser struct {
	User
	Balance float64 `json:"balance"`
}

// Provider is an AI provider catalog row (admin management).
type Provider struct {
	ID           string    `json:"id"`
	Slug         string    `json:"slug"`
	DisplayName  string    `json:"display_name"`
	Enabled      bool      `json:"enabled"`
	Priority     int       `json:"priority"`
	Region       *string   `json:"region,omitempty"`
	HealthStatus string    `json:"health_status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Model is an AI model catalog row (admin management).
type Model struct {
	ID              string    `json:"id"`
	ProviderID      string    `json:"provider_id"`
	ProviderSlug    string    `json:"provider_slug"`
	Slug            string    `json:"slug"`
	DisplayName     string    `json:"display_name"`
	SupportsStream  bool      `json:"supports_stream"`
	SupportsTools   bool      `json:"supports_tools"`
	SupportsImages  bool      `json:"supports_images"`
	ContextWindow   *int      `json:"context_window,omitempty"`
	Enabled         bool      `json:"enabled"`
	InputCost       *float64  `json:"input_cost,omitempty"`
	OutputCost      *float64  `json:"output_cost,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Setting is a configurable platform setting (admin-editable).
type Setting struct {
	Key         string          `json:"key"`
	Value       json.RawMessage `json:"value"`
	Description *string         `json:"description,omitempty"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// Ticket is a support request.
type Ticket struct {
	ID        string          `json:"id"`
	UserID    string          `json:"user_id"`
	Subject   string          `json:"subject"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	Messages  []TicketMessage `json:"messages,omitempty"`
}

// TicketMessage is one message/reply on a ticket.
type TicketMessage struct {
	ID           string    `json:"id"`
	TicketID     string    `json:"ticket_id"`
	AuthorUserID *string   `json:"author_user_id,omitempty"`
	Body         string    `json:"body"`
	IsStaff      bool      `json:"is_staff"`
	CreatedAt    time.Time `json:"created_at"`
}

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
	PaymentURL        string     `json:"payment_url,omitempty"` // transient, on creation
	PaidAt            *time.Time `json:"paid_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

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

// UsageWindow is spend in a rolling window measured against a plan cap.
type UsageWindow struct {
	Window    string  `json:"window"`     // "5h" | "7d"
	SpentUSD  float64 `json:"spent_usd"`  // spend in the window
	LimitUSD  float64 `json:"limit_usd"`  // plan cap (0 = unlimited)
	Remaining float64 `json:"remaining"`  // max(limit - spent, 0)
}

// UsageLimits is the plan-window view shown on /usage.
type UsageLimits struct {
	Plan    string        `json:"plan"`
	Windows []UsageWindow `json:"windows"`
}

// AuditLog is one admin action record.
type AuditLog struct {
	ID          string          `json:"id"`
	ActorUserID *string         `json:"actor_user_id,omitempty"`
	Action      string          `json:"action"`
	TargetType  *string         `json:"target_type,omitempty"`
	TargetID    *string         `json:"target_id,omitempty"`
	Metadata    json.RawMessage `json:"metadata,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

// AdminStats is the platform overview for the admin dashboard.
type AdminStats struct {
	TotalUsers  int64        `json:"total_users"`
	ActiveUsers int64        `json:"active_users"`
	Revenue     RevenueStats `json:"revenue"`
}

// ModelUsage is per-model aggregate usage (dashboard "top models").
type ModelUsage struct {
	Model    string  `json:"model"`
	Requests int64   `json:"requests"`
	Tokens   int64   `json:"tokens"`
	Credits  float64 `json:"credits"`
}

// Dashboard is the user's home overview.
type Dashboard struct {
	Wallet         Wallet       `json:"wallet"`
	Usage          UsageSummary `json:"usage"`
	ActiveAPIKeys  int64        `json:"active_api_keys"`
	TopModels      []ModelUsage `json:"top_models"`
	RecentRequests []UsageLog   `json:"recent_requests"`
}

// UsageLog is a single request record (dashboard "recent requests" / "Logs").
type UsageLog struct {
	ID               string    `json:"id"`
	Model            *string   `json:"model,omitempty"`
	Provider         *string   `json:"provider,omitempty"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTok    int       `json:"completion_tokens"`
	TotalTokens      int       `json:"total_tokens"`
	CacheReadTokens  int       `json:"cache_read_tokens"`
	CacheWriteTokens int       `json:"cache_write_tokens"`
	EstimatedCost    float64   `json:"estimated_cost"`
	CreditsCharged   float64   `json:"credits_charged"`
	LatencyMs        *int      `json:"latency_ms,omitempty"`
	RequestStatus    string    `json:"request_status"`
	RequestMethod    *string   `json:"request_method,omitempty"`
	RequestPath      *string   `json:"request_path,omitempty"`
	RequestRef       *string   `json:"request_ref,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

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

// UsageSummary aggregates a user's AI usage (dashboard "Usage History").
type UsageSummary struct {
	Requests         int64   `json:"requests"`
	PromptTokens     int64   `json:"prompt_tokens"`
	CompletionTokens int64   `json:"completion_tokens"`
	TotalTokens      int64   `json:"total_tokens"`
	CacheReadTokens  int64   `json:"cache_read_tokens"`
	CacheWriteTokens int64   `json:"cache_write_tokens"`
	CreditsSpent     float64 `json:"credits_spent"`
	EstimatedCost    float64 `json:"estimated_cost"`
	AvgLatencyMs     float64 `json:"avg_latency_ms"`
	SuccessCount     int64   `json:"success_count"`
	ErrorCount       int64   `json:"error_count"`
}

// RevenueStats is platform-wide gross revenue (admin analytics).
type RevenueStats struct {
	Requests        int64   `json:"requests"`
	TotalCharged    float64 `json:"total_charged"`     // credits users paid
	TotalCost       float64 `json:"total_cost"`        // provider cost
	GrossRevenue    float64 `json:"gross_revenue"`     // charged − cost
	CacheHits       int64   `json:"cache_hits"`        // requests served from cache
	CacheReadTokens int64   `json:"cache_read_tokens"` // tokens served from cache (saved)
}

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

	// Plain is only populated on creation/rotation, shown to the user once.
	Plain string `json:"plain,omitempty"`
}
