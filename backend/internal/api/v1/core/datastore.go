package core

import (
	"context"
	"encoding/json"
	"time"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/internal/store"
)

// Datastore is the persistence surface the HTTP handlers depend on.
// *store.Store implements it; tests provide an in-memory fake.
type Datastore interface {
	Ping(ctx context.Context) error

	// Users
	CreateUser(ctx context.Context, email, passwordHash string, name *string) (models.User, error)
	GetUserByEmail(ctx context.Context, email string) (models.User, error)
	GetUserByID(ctx context.Context, id string) (models.User, error)
	UpdateUserName(ctx context.Context, id string, name *string) error
	DeleteUser(ctx context.Context, id string) error

	// Refresh tokens
	SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	GetValidRefreshToken(ctx context.Context, tokenHash string) (string, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error

	// Password reset
	SavePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error
	ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error)
	UpdatePassword(ctx context.Context, userID, passwordHash string) error

	// API keys
	CreateAPIKey(ctx context.Context, userID string, name *string, keyType, prefix, hash string, spendLimit *float64, expiresAt *time.Time) (models.APIKey, error)
	ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error)
	GetAPIKey(ctx context.Context, userID, id string) (models.APIKey, error)
	UpdateAPIKeyName(ctx context.Context, userID, id string, name *string) error
	UpdateAPIKeySpendLimit(ctx context.Context, userID, id string, limit *float64) error
	SetAPIKeyRevoked(ctx context.Context, userID, id string, revoked bool) error
	RotateAPIKeySecret(ctx context.Context, userID, id, prefix, hash string) error
	DeleteAPIKey(ctx context.Context, userID, id string) error
	AuthenticateAPIKey(ctx context.Context, keyHash string) (models.User, models.APIKey, error)
	APIKeySpend(ctx context.Context, apiKeyID string) (float64, error)

	// Wallet / ledger
	GetWalletByUser(ctx context.Context, userID string) (models.Wallet, error)
	ListWalletTransactions(ctx context.Context, userID string, limit, offset int) ([]models.WalletTransaction, error)
	DebitWallet(ctx context.Context, p store.DebitParams) (models.WalletTransaction, error)
	RedeemCode(ctx context.Context, userID, code string) (store.RedeemResult, error)
	CreateRedeemCodes(ctx context.Context, p store.RedeemCodeParams) ([]models.RedeemCode, error)
	ListRedeemCodes(ctx context.Context, status string, limit, offset int) ([]models.RedeemCode, error)
	CountRedeemCodes(ctx context.Context, status string) (int64, error)
	SetRedeemCodeStatus(ctx context.Context, id, status string) error
	DeleteRedeemCode(ctx context.Context, id string) error

	// Catalog / usage
	GetModelBySlug(ctx context.Context, slug string) (store.ModelRoute, error)
	ListAutoModels(ctx context.Context, includePremium bool) ([]store.ModelRoute, error)
	ProviderHostsModel(ctx context.Context, providerSlug, modelSlug string) (bool, error)
	InsertUsageLog(ctx context.Context, p store.UsageParams) (string, error)
	UsageSummary(ctx context.Context, userID string) (models.UsageSummary, error)
	DailyUsage(ctx context.Context, userID string, days int) ([]models.DailyUsage, error)
	ListUsageLogs(ctx context.Context, userID string, f store.UsageLogFilter) ([]models.UsageLog, error)
	CountUsageLogs(ctx context.Context, userID string, f store.UsageLogFilter) (int64, error)

	// Pricing
	GetMarginMultiplier(ctx context.Context) (float64, error)

	// Plans / subscriptions + spend-window rate limiting
	ListPlans(ctx context.Context, activeOnly bool) ([]models.Plan, error)
	GetPlan(ctx context.Context, id string) (models.Plan, error)
	GetPlanByName(ctx context.Context, name string) (models.Plan, error)
	CreatePlan(ctx context.Context, p store.PlanParams) (models.Plan, error)
	UpdatePlan(ctx context.Context, id string, p store.PlanParams) (models.Plan, error)
	DeletePlan(ctx context.Context, id string) error
	EnrollUser(ctx context.Context, userID, planID string) (models.PlanEnrollment, error)
	GetActiveEnrollment(ctx context.Context, userID string) (models.PlanEnrollment, error)
	WindowSpendUSD(ctx context.Context, userID string, window time.Duration) (float64, error)
	PlanModelIDs(ctx context.Context, planID string) ([]string, error)
	PlanModelSlugs(ctx context.Context, planID string) ([]string, error)
	PlanModelRoutes(ctx context.Context, planID string) ([]store.ModelRoute, error)
	SetPlanModels(ctx context.Context, planID string, modelIDs []string) error

	// Credit packages: admin-defined top-up bundles with bonus credits
	ListCreditPackages(ctx context.Context, activeOnly bool) ([]models.CreditPackage, error)
	GetCreditPackage(ctx context.Context, id string) (models.CreditPackage, error)
	CreateCreditPackage(ctx context.Context, p store.CreditPackageParams) (models.CreditPackage, error)
	UpdateCreditPackage(ctx context.Context, id string, p store.CreditPackageParams) (models.CreditPackage, error)
	DeleteCreditPackage(ctx context.Context, id string) error

	// RBAC
	HasRole(ctx context.Context, userID, slug string) (bool, error)
	UserRoles(ctx context.Context, userID string) ([]string, error)
	AssignRole(ctx context.Context, userID, slug string) error
	RevokeRole(ctx context.Context, userID, slug string) error

	// Admin: users, wallet credit, catalog, settings, analytics, audit
	ListUsers(ctx context.Context, limit, offset int, search, status string) ([]models.AdminUser, error)
	CountUsers(ctx context.Context, search, status string) (int, error)
	CountUsersByStatus(ctx context.Context) (map[string]int, error)
	GetUserByIDForAdmin(ctx context.Context, id string) (models.User, error)
	UpdateUserStatus(ctx context.Context, id, status string) error
	CreditWallet(ctx context.Context, p store.CreditParams) (models.WalletTransaction, error)
	ListProviders(ctx context.Context, limit, offset int) ([]models.Provider, error)
	CountProviders(ctx context.Context) (int, error)
	UpdateProvider(ctx context.Context, id string, u store.ProviderUpdate) error
	ListModels(ctx context.Context, limit, offset int) ([]models.Model, error)
	CountModels(ctx context.Context) (int, error)
	CreateModel(ctx context.Context, c store.ModelCreate) (string, error)
	UpdateModel(ctx context.Context, id string, u store.ModelUpdate) error
	UpsertModelPricing(ctx context.Context, modelID string, inputCost, outputCost float64) error
	ListSettings(ctx context.Context) ([]models.Setting, error)
	SetSetting(ctx context.Context, key string, value json.RawMessage) error
	AdminStats(ctx context.Context) (models.AdminStats, error)
	PlatformRevenue(ctx context.Context) (models.RevenueStats, error)
	InsertAudit(ctx context.Context, p store.AuditParams) error
	ListAudit(ctx context.Context, limit, offset int) ([]models.AuditLog, error)

	// Admin: platform-wide read-only lists (logs, transactions, keys, referrals,
	// webhooks, roles/admins)
	ListAllUsageLogs(ctx context.Context, f store.AdminLogFilter) ([]models.AdminUsageLog, error)
	CountAllUsageLogs(ctx context.Context, f store.AdminLogFilter) (int64, error)
	ListAllTransactions(ctx context.Context, txType string, limit, offset int) ([]models.AdminTransaction, error)
	CountAllTransactions(ctx context.Context, txType string) (int64, error)
	ListAllAPIKeys(ctx context.Context, search string, limit, offset int) ([]models.AdminAPIKey, error)
	CountAllAPIKeys(ctx context.Context, search string) (int64, error)
	ListReferrals(ctx context.Context, limit, offset int) ([]models.AdminReferral, error)
	CountReferrals(ctx context.Context) (int64, error)
	ListWebhookEvents(ctx context.Context, limit, offset int) ([]models.AdminWebhookEvent, error)
	CountWebhookEvents(ctx context.Context) (int64, error)
	ListRoles(ctx context.Context) ([]models.Role, error)
	ListMembersByRole(ctx context.Context, slug string) ([]models.AdminMember, error)

	// Dashboard
	CountActiveAPIKeys(ctx context.Context, userID string) (int64, error)
	RecentUsage(ctx context.Context, userID string, limit int) ([]models.UsageLog, error)
	TopModels(ctx context.Context, userID string, limit int) ([]models.ModelUsage, error)

	// Payments
	GetUSDToCreditRate(ctx context.Context) (float64, error)
	GetUSDToNPR(ctx context.Context) (float64, error)
	GetMinTopUpUSD(ctx context.Context) (float64, error)
	CreatePayment(ctx context.Context, p store.CreatePaymentParams) (models.Payment, error)
	SetPaymentExternalID(ctx context.Context, id, externalID, paymentURL string) error
	ExpirePendingPayment(ctx context.Context, id string) error
	GetPaymentByID(ctx context.Context, id string) (models.Payment, error)
	GetUserPayment(ctx context.Context, userID, id string) (models.Payment, error)
	ListUserPayments(ctx context.Context, userID string, limit, offset int) ([]models.Payment, error)
	ListPayments(ctx context.Context, limit, offset int) ([]models.Payment, error)
	CountPayments(ctx context.Context) (int64, error)
	RecordPaymentEvent(ctx context.Context, paymentID, providerEventID, eventType string, payload json.RawMessage) (bool, error)
	SettlePayment(ctx context.Context, paymentID string) (bool, error)

	// Referrals
	RecordReferral(ctx context.Context, referrerCode, referredUserID string) error
	RewardReferralOnFirstTopUp(ctx context.Context, referredUserID string, reward float64) (bool, error)
	ReferralOverview(ctx context.Context, userID string) (models.ReferralOverview, error)
	AdminReferralInfo(ctx context.Context, userID string) (models.AdminReferralInfo, error)
	GetReferralReward(ctx context.Context) (float64, error)

	// Support tickets
	CreateTicket(ctx context.Context, userID, subject, body string) (models.Ticket, error)
	ListUserTickets(ctx context.Context, userID string) ([]models.Ticket, error)
	ListAllTickets(ctx context.Context, limit, offset int) ([]models.Ticket, error)
	GetTicket(ctx context.Context, ticketID, userID string) (models.Ticket, error)
	AddTicketMessage(ctx context.Context, ticketID, authorID, body string, isStaff bool) error
	UpdateTicketStatus(ctx context.Context, ticketID, status string) error
}
