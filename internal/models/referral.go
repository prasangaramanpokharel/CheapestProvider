package models

import "time"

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
