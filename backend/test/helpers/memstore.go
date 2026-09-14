// Package helpers provides reusable test fixtures and an in-memory datastore so
// handler/middleware unit tests run with no database or network.
package helpers

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/internal/store"
)

// paginate returns the [offset, offset+limit) slice window, clamped to bounds.
func paginate[T any](s []T, limit, offset int) []T {
	if offset >= len(s) {
		return []T{}
	}
	end := offset + limit
	if limit <= 0 || end > len(s) {
		end = len(s)
	}
	return s[offset:end]
}

// MemStore is an in-memory implementation of the api/v1 Datastore interface.
// It is safe for concurrent use and supports fault injection for negative tests.
type MemStore struct {
	mu sync.Mutex

	seq      int
	users    map[string]models.User // id -> user
	emailIdx map[string]string      // email -> id
	wallets  map[string]models.Wallet
	ledger   []models.WalletTransaction
	keys     map[string]models.APIKey // id -> key
	keyHash  map[string]string        // key_hash -> id
	refresh  map[string]refreshRow    // token_hash -> row
	reset    map[string]resetRow      // token_hash -> reset token row
	catalog  map[string]store.ModelRoute
	catCaps  map[string]models.Model // model id -> catalog metadata (capabilities)
	catOpen  map[string]bool         // model slug -> provider is_open (auto pool eligibility)
	usage    []store.UsageParams
	roles    map[string]map[string]bool // userID -> set of role slugs
	audit    []store.AuditParams
	settings map[string]string // key -> raw JSON value
	payments map[string]models.Payment
	payEvent map[string]bool // paymentID+":"+eventID -> recorded
	rate     float64         // usd_to_credit_rate
	tickets  map[string]models.Ticket

	codeToUser map[string]string   // referral_code -> userID
	referrals  map[string]referral // referredUserID -> referral
	refReward  float64             // referral_reward_credits

	plans       map[string]models.Plan           // id -> plan
	creditPkgs  map[string]models.CreditPackage  // id -> credit package
	enrollments map[string]models.PlanEnrollment // id -> enrollment
	planModels  map[string]map[string]bool       // planID -> set of allowed model IDs
	paymentPlan map[string]string                // paymentID -> plan id (plan purchases)
	redeemCodes map[string]redeemCode            // code -> row

	// Fault injection.
	FailPing bool  // Ping returns an error
	ForceErr error // if set, most methods return it

	MinTopUp float64 // minimum plain top-up USD (0 = no minimum)

	// Aggregators serve any catalog model (like CometAPI), so ProviderHostsModel
	// reports true for them regardless of the model's native provider.
	Aggregators map[string]bool

	margin float64 // markup multiplier; defaults to 1.0
}

type refreshRow struct {
	userID  string
	expires time.Time
	revoked bool
}

type resetRow struct {
	userID  string
	expires time.Time
	used    bool
}

// NewMemStore returns an empty in-memory store.
func NewMemStore() *MemStore {
	return &MemStore{
		users:       map[string]models.User{},
		emailIdx:    map[string]string{},
		wallets:     map[string]models.Wallet{},
		keys:        map[string]models.APIKey{},
		keyHash:     map[string]string{},
		refresh:     map[string]refreshRow{},
		reset:       map[string]resetRow{},
		catalog:     map[string]store.ModelRoute{},
		catCaps:     map[string]models.Model{},
		catOpen:     map[string]bool{},
		roles:       map[string]map[string]bool{},
		settings:    map[string]string{},
		payments:    map[string]models.Payment{},
		payEvent:    map[string]bool{},
		tickets:     map[string]models.Ticket{},
		codeToUser:  map[string]string{},
		referrals:   map[string]referral{},
		plans:       map[string]models.Plan{},
		creditPkgs:  map[string]models.CreditPackage{},
		enrollments: map[string]models.PlanEnrollment{},
		planModels:  map[string]map[string]bool{},
		paymentPlan: map[string]string{},
		redeemCodes: map[string]redeemCode{},
		margin:      1.0,
		rate:        1.0,
		refReward:   5.0,
	}
}

type referral struct {
	referrerID string
	status     string
	reward     float64
}

func (m *MemStore) id(prefix string) string {
	m.seq++
	return fmt.Sprintf("%s-%08d", prefix, m.seq)
}

// guard checks context + injected error before an operation.
func (m *MemStore) guard(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return m.ForceErr
}

func (m *MemStore) Ping(ctx context.Context) error {
	if m.FailPing {
		return fmt.Errorf("ping failed")
	}
	return ctx.Err()
}

// --- users ---

func (m *MemStore) CreateUser(ctx context.Context, email, passwordHash string, name *string) (models.User, error) {
	if err := m.guard(ctx); err != nil {
		return models.User{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.emailIdx[email]; ok {
		return models.User{}, store.ErrDuplicate
	}
	now := time.Now()
	code := "FRE-" + m.id("ref")
	u := models.User{ID: m.id("user"), Email: email, Name: name, Status: "active", PasswordHash: passwordHash, ReferralCode: code, CreatedAt: now, UpdatedAt: now}
	m.users[u.ID] = u
	m.emailIdx[email] = u.ID
	m.codeToUser[code] = u.ID
	m.wallets[u.ID] = models.Wallet{ID: m.id("wallet"), UserID: u.ID, CreatedAt: now, UpdatedAt: now}
	return u, nil
}

func (m *MemStore) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	if err := m.guard(ctx); err != nil {
		return models.User{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.emailIdx[email]
	if !ok {
		return models.User{}, store.ErrNotFound
	}
	return m.users[id], nil
}

func (m *MemStore) GetUserByID(ctx context.Context, id string) (models.User, error) {
	if err := m.guard(ctx); err != nil {
		return models.User{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok || u.Status == "deleted" {
		return models.User{}, store.ErrNotFound
	}
	return u, nil
}

func (m *MemStore) UpdateUserName(ctx context.Context, id string, name *string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return store.ErrNotFound
	}
	u.Name = name
	u.UpdatedAt = time.Now()
	m.users[id] = u
	return nil
}

func (m *MemStore) DeleteUser(ctx context.Context, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok || u.Status == "deleted" {
		return store.ErrNotFound
	}
	u.Status = "deleted"
	m.users[id] = u
	return nil
}

// --- refresh tokens ---

func (m *MemStore) SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refresh[tokenHash] = refreshRow{userID: userID, expires: expiresAt}
	return nil
}

func (m *MemStore) GetValidRefreshToken(ctx context.Context, tokenHash string) (string, error) {
	if err := m.guard(ctx); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.refresh[tokenHash]
	if !ok || row.revoked || time.Now().After(row.expires) {
		return "", store.ErrNotFound
	}
	return row.userID, nil
}

func (m *MemStore) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if row, ok := m.refresh[tokenHash]; ok {
		row.revoked = true
		m.refresh[tokenHash] = row
	}
	return nil
}

// --- password reset tokens ---

func (m *MemStore) SavePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reset[tokenHash] = resetRow{userID: userID, expires: expiresAt}
	return nil
}

func (m *MemStore) ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error) {
	if err := m.guard(ctx); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	row, ok := m.reset[tokenHash]
	if !ok || row.used || time.Now().After(row.expires) {
		return "", store.ErrNotFound
	}
	row.used = true
	m.reset[tokenHash] = row
	return row.userID, nil
}

func (m *MemStore) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok || u.Status == "deleted" {
		return store.ErrNotFound
	}
	u.PasswordHash = passwordHash
	m.users[userID] = u
	for h, row := range m.refresh {
		if row.userID == userID {
			row.revoked = true
			m.refresh[h] = row
		}
	}
	return nil
}

// --- api keys ---

func (m *MemStore) CreateAPIKey(ctx context.Context, userID string, name *string, keyType, prefix, hash string, spendLimit *float64, expiresAt *time.Time) (models.APIKey, error) {
	if err := m.guard(ctx); err != nil {
		return models.APIKey{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	k := models.APIKey{ID: m.id("key"), UserID: userID, Name: name, KeyPrefix: prefix, Type: keyType, SpendLimit: spendLimit, ExpiresAt: expiresAt, CreatedAt: now, UpdatedAt: now}
	m.keys[k.ID] = k
	m.keyHash[hash] = k.ID
	return k, nil
}

func (m *MemStore) ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.APIKey{}
	for _, k := range m.keys {
		if k.UserID == userID {
			for _, p := range m.usage {
				if p.APIKeyID != nil && *p.APIKeyID == k.ID {
					k.Spent += p.CreditsCharged
				}
			}
			out = append(out, k)
		}
	}
	return out, nil
}

func (m *MemStore) GetAPIKey(ctx context.Context, userID, id string) (models.APIKey, error) {
	if err := m.guard(ctx); err != nil {
		return models.APIKey{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return models.APIKey{}, store.ErrNotFound
	}
	return k, nil
}

func (m *MemStore) UpdateAPIKeyName(ctx context.Context, userID, id string, name *string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return store.ErrNotFound
	}
	k.Name = name
	m.keys[id] = k
	return nil
}

func (m *MemStore) UpdateAPIKeySpendLimit(ctx context.Context, userID, id string, limit *float64) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return store.ErrNotFound
	}
	k.SpendLimit = limit
	m.keys[id] = k
	return nil
}

func (m *MemStore) SetAPIKeyRevoked(ctx context.Context, userID, id string, revoked bool) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return store.ErrNotFound
	}
	if revoked {
		now := time.Now()
		k.RevokedAt = &now
	} else {
		k.RevokedAt = nil
	}
	m.keys[id] = k
	return nil
}

func (m *MemStore) RotateAPIKeySecret(ctx context.Context, userID, id, prefix, hash string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return store.ErrNotFound
	}
	// Drop the old hash mapping.
	for h, kid := range m.keyHash {
		if kid == id {
			delete(m.keyHash, h)
		}
	}
	k.KeyPrefix = prefix
	k.RevokedAt = nil
	m.keys[id] = k
	m.keyHash[hash] = id
	return nil
}

func (m *MemStore) DeleteAPIKey(ctx context.Context, userID, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.keys[id]
	if !ok || k.UserID != userID {
		return store.ErrNotFound
	}
	delete(m.keys, id)
	return nil
}

func (m *MemStore) AuthenticateAPIKey(ctx context.Context, keyHash string) (models.User, models.APIKey, error) {
	if err := m.guard(ctx); err != nil {
		return models.User{}, models.APIKey{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.keyHash[keyHash]
	if !ok {
		return models.User{}, models.APIKey{}, store.ErrNotFound
	}
	k := m.keys[id]
	if k.RevokedAt != nil {
		return models.User{}, models.APIKey{}, store.ErrNotFound
	}
	if k.ExpiresAt != nil && time.Now().After(*k.ExpiresAt) {
		return models.User{}, models.APIKey{}, store.ErrNotFound
	}
	u := m.users[k.UserID]
	if u.Status != "active" {
		return models.User{}, models.APIKey{}, store.ErrNotFound
	}
	return u, k, nil
}

func (m *MemStore) APIKeySpend(ctx context.Context, apiKeyID string) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var spent float64
	for _, p := range m.usage {
		if p.APIKeyID != nil && *p.APIKeyID == apiKeyID {
			spent += p.CreditsCharged
		}
	}
	return spent, nil
}

// --- wallet / ledger ---

func (m *MemStore) GetWalletByUser(ctx context.Context, userID string) (models.Wallet, error) {
	if err := m.guard(ctx); err != nil {
		return models.Wallet{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wallets[userID]
	if !ok {
		return models.Wallet{}, store.ErrNotFound
	}
	return w, nil
}

func (m *MemStore) ListWalletTransactions(ctx context.Context, userID string, limit, offset int) ([]models.WalletTransaction, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wallets[userID]
	if !ok {
		return nil, store.ErrNotFound
	}
	var all []models.WalletTransaction
	for i := len(m.ledger) - 1; i >= 0; i-- { // newest first
		if m.ledger[i].WalletID == w.ID {
			all = append(all, m.ledger[i])
		}
	}
	if offset >= len(all) {
		return []models.WalletTransaction{}, nil
	}
	end := offset + limit
	if end > len(all) {
		end = len(all)
	}
	return all[offset:end], nil
}

func (m *MemStore) DebitWallet(ctx context.Context, p store.DebitParams) (models.WalletTransaction, error) {
	if err := m.guard(ctx); err != nil {
		return models.WalletTransaction{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wallets[p.UserID]
	if !ok {
		return models.WalletTransaction{}, store.ErrNotFound
	}
	if w.Balance < p.Amount {
		return models.WalletTransaction{}, store.ErrInsufficientFunds
	}
	w.Balance -= p.Amount
	w.LifetimeSpent += p.Amount
	w.UpdatedAt = time.Now()
	m.wallets[p.UserID] = w

	desc := p.Description
	t := models.WalletTransaction{
		ID: m.id("txn"), WalletID: w.ID, TransactionType: p.Type,
		Amount: -p.Amount, BalanceAfter: w.Balance,
		ReferenceType: p.ReferenceType, ReferenceID: p.ReferenceID,
		CreatedAt: time.Now(),
	}
	if desc != "" {
		t.Description = &desc
	}
	m.ledger = append(m.ledger, t)
	return t, nil
}

// --- catalog / usage ---

func (m *MemStore) GetModelBySlug(ctx context.Context, slug string) (store.ModelRoute, error) {
	if err := m.guard(ctx); err != nil {
		return store.ModelRoute{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.catalog[slug]
	if !ok {
		return store.ModelRoute{}, store.ErrNotFound
	}
	return r, nil
}

// ListAutoModels returns priced, enabled candidates for auto routing, cheapest
// (blended input+output) first. Premium (non-open) models are included only when
// includePremium is true. Mirrors the store query used in production.
func (m *MemStore) ProviderHostsModel(ctx context.Context, providerSlug, modelSlug string) (bool, error) {
	if err := m.guard(ctx); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.catalog[modelSlug]
	if !ok || !r.Enabled {
		return false, nil
	}
	return r.ProviderSlug == providerSlug || m.Aggregators[providerSlug], nil
}

func (m *MemStore) ListAutoModels(ctx context.Context, includePremium bool) ([]store.ModelRoute, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []store.ModelRoute
	for slug, r := range m.catalog {
		if !r.Enabled {
			continue
		}
		if !includePremium && !m.catOpen[slug] {
			continue
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		bi, bj := out[i].InputCost+out[i].OutputCost, out[j].InputCost+out[j].OutputCost
		if bi != bj {
			return bi < bj
		}
		return out[i].Slug < out[j].Slug // stable tiebreak
	})
	return out, nil
}

func (m *MemStore) InsertUsageLog(ctx context.Context, p store.UsageParams) (string, error) {
	if err := m.guard(ctx); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.usage = append(m.usage, p)
	return m.id("usage"), nil
}

// GetMarginMultiplier returns the configured markup (default 1.0).
func (m *MemStore) GetMarginMultiplier(ctx context.Context) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.margin, nil
}

// UsageSummary aggregates recorded usage for a user.
func (m *MemStore) UsageSummary(ctx context.Context, userID string) (models.UsageSummary, error) {
	if err := m.guard(ctx); err != nil {
		return models.UsageSummary{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var u models.UsageSummary
	var latSum, latCount int64
	for _, p := range m.usage {
		if p.UserID != userID {
			continue
		}
		u.Requests++
		u.PromptTokens += int64(p.PromptTokens)
		u.CompletionTokens += int64(p.CompletionTokens)
		u.TotalTokens += int64(p.PromptTokens + p.CompletionTokens)
		u.CacheReadTokens += int64(p.CacheReadTokens)
		u.CacheWriteTokens += int64(p.CacheWriteTokens)
		u.CreditsSpent += p.CreditsCharged
		u.EstimatedCost += p.EstimatedCost
		if p.LatencyMs > 0 {
			latSum += int64(p.LatencyMs)
			latCount++
		}
		switch p.RequestStatus {
		case "success":
			u.SuccessCount++
		case "error":
			u.ErrorCount++
		}
	}
	if latCount > 0 {
		u.AvgLatencyMs = float64(latSum) / float64(latCount)
	}
	return u, nil
}

// DailyUsage aggregates recorded usage for a user per day.
func (m *MemStore) DailyUsage(ctx context.Context, userID string, days int) ([]models.DailyUsage, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	byDay := make(map[string]*models.DailyUsage)
	for _, p := range m.usage {
		if p.UserID != userID {
			continue
		}
		day := time.Now().UTC().Format("2006-01-02")
		d, ok := byDay[day]
		if !ok {
			d = &models.DailyUsage{Date: day}
			byDay[day] = d
		}
		d.Requests++
		d.PromptTokens += int64(p.PromptTokens)
		d.CompletionTokens += int64(p.CompletionTokens)
		d.TotalTokens += int64(p.PromptTokens + p.CompletionTokens)
		d.CacheReadTokens += int64(p.CacheReadTokens)
		d.CacheWriteTokens += int64(p.CacheWriteTokens)
		d.CreditsSpent += p.CreditsCharged
		d.EstimatedCost += p.EstimatedCost
		switch p.RequestStatus {
		case "success":
			d.SuccessCount++
		case "error":
			d.ErrorCount++
		}
	}
	out := make([]models.DailyUsage, 0, len(byDay))
	for _, d := range byDay {
		out = append(out, *d)
	}
	return out, nil
}

// --- RBAC ---

func (m *MemStore) HasRole(ctx context.Context, userID, slug string) (bool, error) {
	if err := m.guard(ctx); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.roles[userID][slug], nil
}

func (m *MemStore) UserRoles(ctx context.Context, userID string) ([]string, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []string{}
	for slug, ok := range m.roles[userID] {
		if ok {
			out = append(out, slug)
		}
	}
	return out, nil
}

func (m *MemStore) AssignRole(ctx context.Context, userID, slug string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.roles[userID] == nil {
		m.roles[userID] = map[string]bool{}
	}
	m.roles[userID][slug] = true
	return nil
}

func (m *MemStore) RevokeRole(ctx context.Context, userID, slug string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.roles[userID], slug)
	return nil
}

// --- admin: users ---

func (m *MemStore) ListUsers(ctx context.Context, limit, offset int, search, status string) ([]models.AdminUser, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.AdminUser{}
	for id, u := range m.users {
		if status != "" && u.Status != status {
			continue
		}
		a := models.AdminUser{User: u, Balance: m.wallets[id].Balance}
		for slug, ok := range m.roles[id] {
			if ok {
				a.Roles = append(a.Roles, slug)
			}
		}
		out = append(out, a)
	}
	return paginate(out, limit, offset), nil
}

func (m *MemStore) CountUsers(ctx context.Context, search, status string) (int, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if status == "" {
		return len(m.users), nil
	}
	n := 0
	for _, u := range m.users {
		if u.Status == status {
			n++
		}
	}
	return n, nil
}

func (m *MemStore) CountUsersByStatus(ctx context.Context) (map[string]int, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]int)
	for _, u := range m.users {
		if u.Status == "deleted" {
			continue
		}
		out[u.Status]++
	}
	return out, nil
}

func (m *MemStore) GetUserByIDForAdmin(ctx context.Context, id string) (models.User, error) {
	if err := m.guard(ctx); err != nil {
		return models.User{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return models.User{}, store.ErrNotFound
	}
	return u, nil
}

func (m *MemStore) UpdateUserStatus(ctx context.Context, id, status string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return store.ErrNotFound
	}
	u.Status = status
	m.users[id] = u
	return nil
}

func (m *MemStore) CreditWallet(ctx context.Context, p store.CreditParams) (models.WalletTransaction, error) {
	if err := m.guard(ctx); err != nil {
		return models.WalletTransaction{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wallets[p.UserID]
	if !ok {
		return models.WalletTransaction{}, store.ErrNotFound
	}
	w.Balance += p.Amount
	w.LifetimeEarned += p.Amount
	m.wallets[p.UserID] = w
	t := models.WalletTransaction{
		ID: m.id("txn"), WalletID: w.ID, TransactionType: p.Type,
		Amount: p.Amount, BalanceAfter: w.Balance, CreatedAt: time.Now(),
	}
	m.ledger = append(m.ledger, t)
	return t, nil
}

// --- admin: catalog (minimal stubs — real CRUD is integration-tested) ---

func (m *MemStore) ListProviders(ctx context.Context, limit, offset int) ([]models.Provider, error) {
	return []models.Provider{}, m.guard(ctx)
}
func (m *MemStore) CountProviders(ctx context.Context) (int, error) {
	return 0, m.guard(ctx)
}
func (m *MemStore) UpdateProvider(ctx context.Context, id string, u store.ProviderUpdate) error {
	return m.guard(ctx)
}
func (m *MemStore) ListModels(ctx context.Context, limit, offset int) ([]models.Model, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.Model, 0, len(m.catCaps))
	for _, c := range m.catCaps {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Slug < out[j].Slug })
	return paginate(out, limit, offset), nil
}
func (m *MemStore) CountModels(ctx context.Context) (int, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.catCaps), nil
}
func (m *MemStore) UpdateModel(ctx context.Context, id string, u store.ModelUpdate) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.catCaps[id]
	if !ok {
		return store.ErrNotFound
	}
	// Mirrors the SQL COALESCE: a nil field leaves the column untouched.
	if u.Enabled != nil {
		c.Enabled = *u.Enabled
	}
	if u.DisplayName != nil {
		c.DisplayName = *u.DisplayName
	}
	if u.UpstreamModelID != nil {
		c.UpstreamModelID = u.UpstreamModelID
	}
	if u.SupportsStream != nil {
		c.SupportsStream = *u.SupportsStream
	}
	if u.SupportsTools != nil {
		c.SupportsTools = *u.SupportsTools
	}
	if u.SupportsImages != nil {
		c.SupportsImages = *u.SupportsImages
	}
	if u.SupportsReason != nil {
		c.SupportsReason = *u.SupportsReason
	}
	if u.ContextWindow != nil {
		c.ContextWindow = u.ContextWindow
	}
	m.catCaps[id] = c
	if r, ok := m.catalog[c.Slug]; ok {
		r.Enabled = c.Enabled
		if u.UpstreamModelID != nil {
			r.UpstreamModelID = *u.UpstreamModelID
		}
		m.catalog[c.Slug] = r
	}
	return nil
}

// CreateModel registers a model route so the created slug becomes routable, and
// reports ErrDuplicate on a repeated slug (mirrors the unique (provider, slug)).
func (m *MemStore) CreateModel(ctx context.Context, c store.ModelCreate) (string, error) {
	if err := m.guard(ctx); err != nil {
		return "", err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.catalog[c.Slug]; exists {
		return "", store.ErrDuplicate
	}
	id := m.id("model")
	m.catalog[c.Slug] = store.ModelRoute{
		ModelID: id, Slug: c.Slug, UpstreamModelID: c.UpstreamModelID,
		ProviderID: m.id("provider"), ProviderSlug: c.ProviderSlug, Enabled: c.Enabled,
		InputCost: c.InputCost, OutputCost: c.OutputCost,
	}
	var upstream *string
	if c.UpstreamModelID != "" {
		upstream = &c.UpstreamModelID
	}
	m.catCaps[id] = models.Model{
		ID: id, Slug: c.Slug, ProviderSlug: c.ProviderSlug, DisplayName: c.DisplayName,
		UpstreamModelID: upstream, Enabled: c.Enabled, ProviderEnabled: true,
		SupportsStream: c.SupportsStream, SupportsTools: c.SupportsTools,
		SupportsImages: c.SupportsImages, SupportsReason: c.SupportsReason,
		ContextWindow: c.ContextWindow,
		InputCost:     &c.InputCost, OutputCost: &c.OutputCost,
	}
	return id, nil
}
func (m *MemStore) UpsertModelPricing(ctx context.Context, modelID string, in, out float64) error {
	return m.guard(ctx)
}

// --- admin: settings ---

func (m *MemStore) ListSettings(ctx context.Context) ([]models.Setting, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.Setting{}
	for k, v := range m.settings {
		out = append(out, models.Setting{Key: k, Value: json.RawMessage(v)})
	}
	return out, nil
}

func (m *MemStore) SetSetting(ctx context.Context, key string, value json.RawMessage) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[key] = string(value)
	return nil
}

// --- admin: analytics + audit ---

func (m *MemStore) AdminStats(ctx context.Context) (models.AdminStats, error) {
	if err := m.guard(ctx); err != nil {
		return models.AdminStats{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var a models.AdminStats
	a.TotalUsers = int64(len(m.users))
	for _, u := range m.users {
		if u.Status == "active" {
			a.ActiveUsers++
		}
	}
	for _, p := range m.usage {
		a.Revenue.Requests++
		a.Revenue.TotalCharged += p.CreditsCharged
		a.Revenue.TotalCost += p.EstimatedCost
	}
	a.Revenue.GrossRevenue = a.Revenue.TotalCharged - a.Revenue.TotalCost
	return a, nil
}

func (m *MemStore) PlatformRevenue(ctx context.Context) (models.RevenueStats, error) {
	if err := m.guard(ctx); err != nil {
		return models.RevenueStats{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var r models.RevenueStats
	for _, p := range m.usage {
		r.Requests++
		r.TotalCharged += p.CreditsCharged
		r.TotalCost += p.EstimatedCost
		if p.CacheReadTokens > 0 {
			r.CacheHits++
			r.CacheReadTokens += int64(p.CacheReadTokens)
			if p.EstimatedCost == 0 {
				r.CacheSavings += p.CreditsCharged
			}
		}
	}
	r.GrossRevenue = r.TotalCharged - r.TotalCost
	return r, nil
}

func (m *MemStore) InsertAudit(ctx context.Context, p store.AuditParams) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audit = append(m.audit, p)
	return nil
}

func (m *MemStore) ListAudit(ctx context.Context, limit, offset int) ([]models.AuditLog, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.AuditLog{}
	for i := len(m.audit) - 1; i >= 0; i-- {
		p := m.audit[i]
		out = append(out, models.AuditLog{
			ActorUserID: p.ActorUserID, Action: p.Action,
			TargetType: p.TargetType, TargetID: p.TargetID, CreatedAt: time.Now(),
		})
	}
	return out, nil
}

// --- dashboard ---

func (m *MemStore) CountActiveAPIKeys(ctx context.Context, userID string) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, k := range m.keys {
		if k.UserID == userID && k.RevokedAt == nil {
			n++
		}
	}
	return n, nil
}

func (m *MemStore) RecentUsage(ctx context.Context, userID string, limit int) ([]models.UsageLog, error) {
	return m.ListUsageLogs(ctx, userID, store.UsageLogFilter{Limit: limit})
}

func (m *MemStore) ListUsageLogs(ctx context.Context, userID string, f store.UsageLogFilter) ([]models.UsageLog, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	search := strings.ToLower(f.Search)
	out := []models.UsageLog{}
	skipped := 0
	for i := len(m.usage) - 1; i >= 0 && len(out) < limit; i-- {
		p := m.usage[i]
		if p.UserID != userID {
			continue
		}
		if f.Status != "" && p.RequestStatus != f.Status {
			continue
		}
		model := ""
		if p.ModelID != nil {
			model = *p.ModelID
		}
		if f.Model != "" && model != f.Model {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(model+" "+p.RequestRef+" "+p.RequestPath), search) {
			continue
		}
		if skipped < f.Offset {
			skipped++
			continue
		}
		out = append(out, models.UsageLog{
			Model: p.ModelID, PromptTokens: p.PromptTokens, CompletionTok: p.CompletionTokens,
			TotalTokens: p.PromptTokens + p.CompletionTokens, CacheReadTokens: p.CacheReadTokens,
			CacheWriteTokens: p.CacheWriteTokens, EstimatedCost: p.EstimatedCost, CreditsCharged: p.CreditsCharged,
			RequestStatus: p.RequestStatus, CreatedAt: time.Now(),
		})
	}
	return out, nil
}

func (m *MemStore) CountUsageLogs(ctx context.Context, userID string, f store.UsageLogFilter) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	search := strings.ToLower(f.Search)
	var n int64
	for _, p := range m.usage {
		if p.UserID != userID {
			continue
		}
		if f.Status != "" && p.RequestStatus != f.Status {
			continue
		}
		model := ""
		if p.ModelID != nil {
			model = *p.ModelID
		}
		if f.Model != "" && model != f.Model {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(model+" "+p.RequestRef+" "+p.RequestPath), search) {
			continue
		}
		n++
	}
	return n, nil
}

func (m *MemStore) TopModels(ctx context.Context, userID string, limit int) ([]models.ModelUsage, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	agg := map[string]*models.ModelUsage{}
	for _, p := range m.usage {
		if p.UserID != userID {
			continue
		}
		key := "unknown"
		if p.ModelID != nil {
			key = *p.ModelID
		}
		if agg[key] == nil {
			agg[key] = &models.ModelUsage{Model: key}
		}
		agg[key].Requests++
		agg[key].Tokens += int64(p.PromptTokens + p.CompletionTokens)
		agg[key].Credits += p.CreditsCharged
	}
	out := []models.ModelUsage{}
	for _, v := range agg {
		out = append(out, *v)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// --- payments ---

func (m *MemStore) GetUSDToCreditRate(ctx context.Context) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rate, nil
}

// GetUSDToNPR returns a fixed test rate (Nepali rupees per USD).
func (m *MemStore) GetUSDToNPR(ctx context.Context) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	return 152, nil
}

// GetMinTopUpUSD returns the configurable minimum plain top-up (test default 0).
func (m *MemStore) GetMinTopUpUSD(ctx context.Context) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.MinTopUp, nil
}

func (m *MemStore) CreatePayment(ctx context.Context, p store.CreatePaymentParams) (models.Payment, error) {
	if err := m.guard(ctx); err != nil {
		return models.Payment{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pm := models.Payment{
		ID: m.id("pay"), UserID: p.UserID, Provider: p.ProviderSlug, Amount: p.Amount,
		Currency: p.Currency, CreditsAwarded: p.CreditsAwarded, Status: "pending", CreatedAt: time.Now(),
	}
	m.payments[pm.ID] = pm
	if p.PlanID != nil {
		m.paymentPlan[pm.ID] = *p.PlanID
	}
	return pm, nil
}

func (m *MemStore) SetPaymentExternalID(ctx context.Context, id, externalID, paymentURL string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pm, ok := m.payments[id]
	if !ok {
		return store.ErrNotFound
	}
	pm.ExternalPaymentID = &externalID
	pm.PaymentURL = paymentURL
	m.payments[id] = pm
	return nil
}

func (m *MemStore) ExpirePendingPayment(ctx context.Context, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pm, ok := m.payments[id]
	if ok && pm.Status == "pending" {
		pm.Status = "expired"
		m.payments[id] = pm
	}
	return nil
}

func (m *MemStore) ExpireStalePayments(ctx context.Context, olderThan time.Duration) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	cutoff := time.Now().Add(-olderThan)
	for id, pm := range m.payments {
		if pm.Status == "pending" && pm.CreatedAt.Before(cutoff) {
			pm.Status = "expired"
			m.payments[id] = pm
			n++
		}
	}
	return n, nil
}

func (m *MemStore) GetPaymentByID(ctx context.Context, id string) (models.Payment, error) {
	if err := m.guard(ctx); err != nil {
		return models.Payment{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pm, ok := m.payments[id]
	if !ok {
		return models.Payment{}, store.ErrNotFound
	}
	return pm, nil
}

func (m *MemStore) GetUserPayment(ctx context.Context, userID, id string) (models.Payment, error) {
	pm, err := m.GetPaymentByID(ctx, id)
	if err != nil {
		return pm, err
	}
	if pm.UserID != userID {
		return models.Payment{}, store.ErrNotFound
	}
	return pm, nil
}

func (m *MemStore) ListUserPayments(ctx context.Context, userID string, limit, offset int) ([]models.Payment, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.Payment{}
	for _, pm := range m.payments {
		if pm.UserID == userID {
			out = append(out, pm)
		}
	}
	return out, nil
}

func (m *MemStore) CountPayments(ctx context.Context) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.payments)), nil
}

func (m *MemStore) ListPayments(ctx context.Context, limit, offset int) ([]models.Payment, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.Payment{}
	for _, pm := range m.payments {
		out = append(out, pm)
	}
	return out, nil
}

func (m *MemStore) RecordPaymentEvent(ctx context.Context, paymentID, providerEventID, eventType string, payload json.RawMessage) (bool, error) {
	if err := m.guard(ctx); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := paymentID + ":" + providerEventID
	if m.payEvent[key] {
		return false, nil
	}
	m.payEvent[key] = true
	return true, nil
}

func (m *MemStore) SettlePayment(ctx context.Context, paymentID string) (bool, error) {
	if err := m.guard(ctx); err != nil {
		return false, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pm, ok := m.payments[paymentID]
	if !ok {
		return false, store.ErrNotFound
	}
	if pm.Status == "completed" {
		return false, nil
	}
	pm.Status = "completed"
	m.payments[paymentID] = pm
	if w, ok := m.wallets[pm.UserID]; ok {
		w.Balance += pm.CreditsAwarded
		w.LifetimeEarned += pm.CreditsAwarded
		m.wallets[pm.UserID] = w
		m.ledger = append(m.ledger, models.WalletTransaction{
			ID: m.id("txn"), WalletID: w.ID, TransactionType: "deposit",
			Amount: pm.CreditsAwarded, BalanceAfter: w.Balance, CreatedAt: time.Now(),
		})
	}
	// A plan-linked payment enrolls the plan on settle (mirrors the SQL store).
	if planID, ok := m.paymentPlan[paymentID]; ok {
		if plan, pok := m.plans[planID]; pok && plan.Status == "active" {
			for id, e := range m.enrollments {
				if e.UserID == pm.UserID && e.Status == "active" {
					e.Status = "cancelled"
					m.enrollments[id] = e
				}
			}
			now := time.Now()
			e := models.PlanEnrollment{
				ID: m.id("enroll"), UserID: pm.UserID, PlanID: planID,
				StartedAt: now, ExpiryDate: now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour),
				Status: "active", CreatedAt: now, UpdatedAt: now,
			}
			m.enrollments[e.ID] = e
		}
	}
	return true, nil
}

// --- referrals ---

func (m *MemStore) GetReferralReward(ctx context.Context) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.refReward, nil
}

func (m *MemStore) RecordReferral(ctx context.Context, referrerCode, referredUserID string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if referrerCode == "" {
		return nil
	}
	referrerID, ok := m.codeToUser[referrerCode]
	if !ok || referrerID == referredUserID {
		return nil
	}
	if _, exists := m.referrals[referredUserID]; exists {
		return nil
	}
	m.referrals[referredUserID] = referral{referrerID: referrerID, status: "pending"}
	return nil
}

func (m *MemStore) RewardReferralOnFirstTopUp(ctx context.Context, referredUserID string, reward float64) (bool, error) {
	if err := m.guard(ctx); err != nil {
		return false, err
	}
	if reward <= 0 {
		return false, nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.referrals[referredUserID]
	if !ok || r.status != "pending" {
		return false, nil
	}
	m.creditLocked(r.referrerID, reward)
	m.creditLocked(referredUserID, reward)
	r.status = "rewarded"
	r.reward = reward
	m.referrals[referredUserID] = r
	return true, nil
}

// creditLocked adds credits + a ledger row (caller holds the lock).
func (m *MemStore) creditLocked(userID string, amount float64) {
	w, ok := m.wallets[userID]
	if !ok {
		return
	}
	w.Balance += amount
	w.LifetimeEarned += amount
	m.wallets[userID] = w
	m.ledger = append(m.ledger, models.WalletTransaction{
		ID: m.id("txn"), WalletID: w.ID, TransactionType: "referral_bonus",
		Amount: amount, BalanceAfter: w.Balance, CreatedAt: time.Now(),
	})
}

func (m *MemStore) ReferralOverview(ctx context.Context, userID string) (models.ReferralOverview, error) {
	if err := m.guard(ctx); err != nil {
		return models.ReferralOverview{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return models.ReferralOverview{}, store.ErrNotFound
	}
	o := models.ReferralOverview{Code: u.ReferralCode, Recent: []models.ReferralEntry{}}
	for referredID, r := range m.referrals {
		if r.referrerID != userID {
			continue
		}
		o.FriendsSignedUp++
		if r.status == "pending" {
			o.Pending++
		} else {
			o.CreditsEarned += r.reward
		}
		o.Recent = append(o.Recent, models.ReferralEntry{
			Friend: m.users[referredID].Email, Status: r.status, Credit: r.reward, CreatedAt: time.Now(),
		})
	}
	return o, nil
}

func (m *MemStore) AdminReferralInfo(ctx context.Context, userID string) (models.AdminReferralInfo, error) {
	if err := m.guard(ctx); err != nil {
		return models.AdminReferralInfo{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var info models.AdminReferralInfo
	if r, ok := m.referrals[userID]; ok {
		if ref, ok := m.users[r.referrerID]; ok {
			info.ReferredByEmail = ref.Email
			info.ReferredByCode = ref.ReferralCode
		}
	}
	for _, r := range m.referrals {
		if r.referrerID != userID {
			continue
		}
		info.FriendsReferred++
		if r.status != "pending" {
			info.CreditsEarned += r.reward
		}
	}
	return info, nil
}

// --- support tickets ---

func (m *MemStore) CreateTicket(ctx context.Context, userID, subject, body string) (models.Ticket, error) {
	if err := m.guard(ctx); err != nil {
		return models.Ticket{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	t := models.Ticket{
		ID: m.id("tkt"), UserID: userID, Subject: subject, Status: "open",
		CreatedAt: now, UpdatedAt: now,
		Messages: []models.TicketMessage{{ID: m.id("tmsg"), Body: body, AuthorUserID: &userID, CreatedAt: now}},
	}
	m.tickets[t.ID] = t
	return t, nil
}

func (m *MemStore) ListUserTickets(ctx context.Context, userID string) ([]models.Ticket, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.Ticket{}
	for _, t := range m.tickets {
		if t.UserID == userID {
			// The list query counts messages instead of loading them.
			t.MessageCount = len(t.Messages)
			t.Messages = nil
			out = append(out, t)
		}
	}
	return out, nil
}

func (m *MemStore) ListAllTickets(ctx context.Context, limit, offset int) ([]models.Ticket, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.Ticket{}
	for _, t := range m.tickets {
		out = append(out, t)
	}
	return out, nil
}

func (m *MemStore) GetTicket(ctx context.Context, ticketID, userID string) (models.Ticket, error) {
	if err := m.guard(ctx); err != nil {
		return models.Ticket{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tickets[ticketID]
	if !ok || (userID != "" && t.UserID != userID) {
		return models.Ticket{}, store.ErrNotFound
	}
	return t, nil
}

func (m *MemStore) AddTicketMessage(ctx context.Context, ticketID, authorID, body string, isStaff bool) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tickets[ticketID]
	if !ok {
		return store.ErrNotFound
	}
	aid := authorID
	t.Messages = append(t.Messages, models.TicketMessage{
		ID: m.id("tmsg"), TicketID: ticketID, AuthorUserID: &aid, Body: body, IsStaff: isStaff, CreatedAt: time.Now(),
	})
	t.UpdatedAt = time.Now()
	m.tickets[ticketID] = t
	return nil
}

func (m *MemStore) UpdateTicketStatus(ctx context.Context, ticketID, status string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tickets[ticketID]
	if !ok {
		return store.ErrNotFound
	}
	t.Status = status
	m.tickets[ticketID] = t
	return nil
}

// --- test control helpers ---

// AddModel registers a model route (for /messages routing + pricing).
func (m *MemStore) AddModel(slug, providerSlug string, inputCost, outputCost float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := m.id("model")
	m.catalog[slug] = store.ModelRoute{
		ModelID: id, Slug: slug, ProviderID: m.id("provider"),
		ProviderSlug: providerSlug, Enabled: true,
		InputCost: inputCost, OutputCost: outputCost,
	}
	m.catCaps[id] = models.Model{
		ID: id, Slug: slug, DisplayName: slug, ProviderSlug: providerSlug, Enabled: true,
		CreatedAt: time.Now(),
	}
}

// AddOpenModel adds a model whose provider is open-weight (is_open), so it is
// eligible for the free-tier auto pool. Otherwise identical to AddModel.
func (m *MemStore) AddOpenModel(slug, providerSlug string, inputCost, outputCost float64) {
	m.AddModel(slug, providerSlug, inputCost, outputCost)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.catOpen[slug] = true
}

// SetModelUpstream sets the upstream (wire) name on an existing model route,
// so the slug the user requests can differ from what the provider receives.
func (m *MemStore) SetModelUpstream(slug, upstream string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.catalog[slug]
	r.UpstreamModelID = upstream
	m.catalog[slug] = r
}

// SetModelCacheReadCost sets the provider cache-read rate on an existing model
// route (test helper for the cache-discount billing path).
func (m *MemStore) SetModelCacheReadCost(slug string, cacheReadCost float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.catalog[slug]; ok {
		r.CacheReadCost = cacheReadCost
		r.CacheReadSet = true
		m.catalog[slug] = r
	}
}

// SetModelVision configures the vision-related fields on an existing model route
// (test helper for the vision fallback pipeline).
func (m *MemStore) SetModelVision(slug string, supportsImages bool, fallbackVision string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.catalog[slug]; ok {
		r.SupportsImages = supportsImages
		r.FallbackVision = fallbackVision
		m.catalog[slug] = r
	}
}

// GetModelBySlugForTest returns the raw ModelRoute for a slug from the in-memory
// catalog. Used by tests that need to inspect or mutate the model record.
func (m *MemStore) GetModelBySlugForTest(slug string) store.ModelRoute {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.catalog[slug]
}

// SetModelMarginOverride sets the per-model margin override on an existing model
// route (test helper for the per-model margin path).
func (m *MemStore) SetModelMarginOverride(slug string, margin float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.catalog[slug]; ok {
		r.MarginOverride = &margin
		m.catalog[slug] = r
	}
}

// SetMargin sets the markup multiplier used by GetMarginMultiplier.
func (m *MemStore) SetMargin(f float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.margin = f
}

// LastUsage returns the most recently recorded usage params (for assertions).
func (m *MemStore) LastUsage() (store.UsageParams, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.usage) == 0 {
		return store.UsageParams{}, false
	}
	return m.usage[len(m.usage)-1], true
}

// SetBalance sets a user's wallet balance directly.
func (m *MemStore) SetBalance(userID string, balance float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if w, ok := m.wallets[userID]; ok {
		w.Balance = balance
		m.wallets[userID] = w
	}
}

// UsageCount returns how many usage rows were recorded.
func (m *MemStore) UsageCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.usage)
}

// LedgerCount returns how many ledger rows were recorded.
func (m *MemStore) LedgerCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.ledger)
}

// ---- Plans / subscriptions ----

// SeedPlan inserts a plan directly (test helper).
func (m *MemStore) SeedPlan(p models.Plan) models.Plan {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.ID == "" {
		p.ID = m.id("plan")
	}
	if p.Status == "" {
		p.Status = "active"
	}
	m.plans[p.ID] = p
	return p
}

func (m *MemStore) ListPlans(ctx context.Context, activeOnly bool) ([]models.Plan, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.Plan, 0, len(m.plans))
	for _, p := range m.plans {
		if activeOnly && p.Status != "active" {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *MemStore) GetPlan(ctx context.Context, id string) (models.Plan, error) {
	if err := m.guard(ctx); err != nil {
		return models.Plan{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.plans[id]
	if !ok {
		return models.Plan{}, store.ErrNotFound
	}
	return p, nil
}

func (m *MemStore) GetPlanByName(ctx context.Context, name string) (models.Plan, error) {
	if err := m.guard(ctx); err != nil {
		return models.Plan{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.plans {
		if p.Name == name {
			return p, nil
		}
	}
	return models.Plan{}, store.ErrNotFound
}

func (m *MemStore) CreatePlan(ctx context.Context, p store.PlanParams) (models.Plan, error) {
	if err := m.guard(ctx); err != nil {
		return models.Plan{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ex := range m.plans {
		if ex.Name == p.Name {
			return models.Plan{}, store.ErrDuplicate
		}
	}
	status := p.Status
	if status == "" {
		status = "active"
	}
	now := time.Now()
	plan := models.Plan{
		ID: m.id("plan"), Name: p.Name, Price: p.Price, DurationDays: p.DurationDays,
		Description: p.Description, Limit5hUSD: p.Limit5hUSD, Limit7dUSD: p.Limit7dUSD,
		BonusPercent: p.BonusPercent, Status: status, CreatedAt: now, UpdatedAt: now,
	}
	m.plans[plan.ID] = plan
	return plan, nil
}

func (m *MemStore) UpdatePlan(ctx context.Context, id string, p store.PlanParams) (models.Plan, error) {
	if err := m.guard(ctx); err != nil {
		return models.Plan{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, ok := m.plans[id]
	if !ok {
		return models.Plan{}, store.ErrNotFound
	}
	plan.Name, plan.Price, plan.DurationDays = p.Name, p.Price, p.DurationDays
	plan.Description, plan.Limit5hUSD, plan.Limit7dUSD = p.Description, p.Limit5hUSD, p.Limit7dUSD
	plan.BonusPercent = p.BonusPercent
	if p.Status != "" {
		plan.Status = p.Status
	}
	plan.UpdatedAt = time.Now()
	m.plans[id] = plan
	return plan, nil
}

func (m *MemStore) DeletePlan(ctx context.Context, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.plans[id]; !ok {
		return store.ErrNotFound
	}
	delete(m.plans, id)
	return nil
}

func (m *MemStore) ListCreditPackages(ctx context.Context, activeOnly bool) ([]models.CreditPackage, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.CreditPackage, 0, len(m.creditPkgs))
	for _, p := range m.creditPkgs {
		if activeOnly && p.Status != "active" {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

func (m *MemStore) GetCreditPackage(ctx context.Context, id string) (models.CreditPackage, error) {
	if err := m.guard(ctx); err != nil {
		return models.CreditPackage{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.creditPkgs[id]
	if !ok || p.Status != "active" {
		return models.CreditPackage{}, store.ErrNotFound
	}
	return p, nil
}

func (m *MemStore) CreateCreditPackage(ctx context.Context, p store.CreditPackageParams) (models.CreditPackage, error) {
	if err := m.guard(ctx); err != nil {
		return models.CreditPackage{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	status := p.Status
	if status == "" {
		status = "active"
	}
	now := time.Now()
	pkg := models.CreditPackage{
		ID: m.id("credit_package"), Name: p.Name, Price: p.Price,
		BonusPercent: p.BonusPercent, SortOrder: p.SortOrder,
		Status: status, CreatedAt: now, UpdatedAt: now,
	}
	m.creditPkgs[pkg.ID] = pkg
	return pkg, nil
}

func (m *MemStore) UpdateCreditPackage(ctx context.Context, id string, p store.CreditPackageParams) (models.CreditPackage, error) {
	if err := m.guard(ctx); err != nil {
		return models.CreditPackage{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pkg, ok := m.creditPkgs[id]
	if !ok {
		return models.CreditPackage{}, store.ErrNotFound
	}
	pkg.Name, pkg.Price, pkg.BonusPercent, pkg.SortOrder = p.Name, p.Price, p.BonusPercent, p.SortOrder
	if p.Status != "" {
		pkg.Status = p.Status
	}
	pkg.UpdatedAt = time.Now()
	m.creditPkgs[id] = pkg
	return pkg, nil
}

func (m *MemStore) DeleteCreditPackage(ctx context.Context, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.creditPkgs[id]; !ok {
		return store.ErrNotFound
	}
	delete(m.creditPkgs, id)
	return nil
}

func (m *MemStore) EnrollUser(ctx context.Context, userID, planID string) (models.PlanEnrollment, error) {
	if err := m.guard(ctx); err != nil {
		return models.PlanEnrollment{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	plan, ok := m.plans[planID]
	if !ok || plan.Status != "active" {
		return models.PlanEnrollment{}, store.ErrNotFound
	}
	for id, e := range m.enrollments {
		if e.UserID == userID && e.Status == "active" {
			e.Status = "cancelled"
			m.enrollments[id] = e
		}
	}
	now := time.Now()
	e := models.PlanEnrollment{
		ID: m.id("enroll"), UserID: userID, PlanID: planID,
		StartedAt: now, ExpiryDate: now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour),
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	m.enrollments[e.ID] = e
	return e, nil
}

func (m *MemStore) GetActiveEnrollment(ctx context.Context, userID string) (models.PlanEnrollment, error) {
	if err := m.guard(ctx); err != nil {
		return models.PlanEnrollment{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for _, e := range m.enrollments {
		if e.UserID == userID && e.Status == "active" && e.ExpiryDate.After(now) {
			plan := m.plans[e.PlanID]
			e.Plan = &plan
			return e, nil
		}
	}
	return models.PlanEnrollment{}, store.ErrNotFound
}

func (m *MemStore) PlanModelIDs(ctx context.Context, planID string) ([]string, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0)
	for id, ok := range m.planModels[planID] {
		if ok {
			out = append(out, id)
		}
	}
	return out, nil
}

func (m *MemStore) PlanModelSlugs(ctx context.Context, planID string) ([]string, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0)
	for slug, r := range m.catalog {
		if m.planModels[planID][r.ModelID] {
			out = append(out, slug)
		}
	}
	return out, nil
}

// PlanModelRoutes returns the plan's allowed models cost-ordered, with no
// is_open gate — mirroring the store's explicit-assignment authority.
func (m *MemStore) PlanModelRoutes(ctx context.Context, planID string) ([]store.ModelRoute, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []store.ModelRoute
	for _, r := range m.catalog {
		if r.Enabled && m.planModels[planID][r.ModelID] {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		bi, bj := out[i].InputCost+out[i].OutputCost, out[j].InputCost+out[j].OutputCost
		if bi != bj {
			return bi < bj
		}
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

func (m *MemStore) SetPlanModels(ctx context.Context, planID string, modelIDs []string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	set := make(map[string]bool, len(modelIDs))
	for _, id := range modelIDs {
		set[id] = true
	}
	m.planModels[planID] = set
	return nil
}

// WindowSpendUSD sums recorded usage charges for a user. The in-memory store
// does not timestamp usage rows, so the window is not applied; tests seed only
// the rows relevant to the window under test.
func (m *MemStore) WindowSpendUSD(ctx context.Context, userID string, window time.Duration) (float64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var spent float64
	for _, p := range m.usage {
		if p.UserID == userID {
			spent += p.CreditsCharged
		}
	}
	return spent, nil
}

type redeemCode struct {
	id      string
	credit  float64
	status  string
	planID  string
	expires *time.Time
}

// AddRedeemCode seeds a redeem code (status "active" unless overridden).
func (m *MemStore) AddRedeemCode(code string, credit float64, status string, expires *time.Time) {
	m.AddRedeemCodeWithPlan(code, credit, status, "", expires)
}

// AddRedeemCodeWithPlan seeds a redeem code that also grants planID on claim.
func (m *MemStore) AddRedeemCodeWithPlan(code string, credit float64, status, planID string, expires *time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if status == "" {
		status = "active"
	}
	m.redeemCodes[code] = redeemCode{id: m.id("rc"), credit: credit, status: status, planID: planID, expires: expires}
}

func (m *MemStore) RedeemCode(ctx context.Context, userID, code string) (store.RedeemResult, error) {
	if err := m.guard(ctx); err != nil {
		return store.RedeemResult{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	rc, ok := m.redeemCodes[code]
	if !ok {
		return store.RedeemResult{}, store.ErrNotFound
	}
	switch {
	case rc.status == "claimed":
		return store.RedeemResult{}, store.ErrCodeClaimed
	case rc.status != "active" || (rc.expires != nil && rc.expires.Before(time.Now())):
		return store.RedeemResult{}, store.ErrCodeExpired
	}
	w, ok := m.wallets[userID]
	if !ok {
		return store.RedeemResult{}, store.ErrNotFound
	}
	res := store.RedeemResult{Credited: rc.credit, Balance: w.Balance}
	if rc.credit > 0 {
		w.Balance += rc.credit
		w.LifetimeEarned += rc.credit
		m.wallets[userID] = w
		res.Balance = w.Balance
		t := models.WalletTransaction{
			ID: m.id("txn"), WalletID: w.ID, TransactionType: "redeem_code",
			Amount: rc.credit, BalanceAfter: w.Balance, CreatedAt: time.Now(),
		}
		m.ledger = append(m.ledger, t)
		res.Txn = &t
	}
	if rc.planID != "" {
		plan, ok := m.plans[rc.planID]
		if !ok || plan.Status != "active" {
			return store.RedeemResult{}, store.ErrNotFound
		}
		for id, e := range m.enrollments {
			if e.UserID == userID && e.Status == "active" {
				e.Status = "cancelled"
				m.enrollments[id] = e
			}
		}
		now := time.Now()
		e := models.PlanEnrollment{
			ID: m.id("enroll"), UserID: userID, PlanID: plan.ID,
			StartedAt: now, ExpiryDate: now.Add(time.Duration(plan.DurationDays) * 24 * time.Hour),
			Status: "active", CreatedAt: now, UpdatedAt: now,
		}
		m.enrollments[e.ID] = e
		res.Plan = &plan
	}
	rc.status = "claimed"
	m.redeemCodes[code] = rc
	return res, nil
}

func (m *MemStore) CreateRedeemCodes(ctx context.Context, p store.RedeemCodeParams) ([]models.RedeemCode, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.RedeemCode, 0, p.Count)
	for range p.Count {
		id := m.id("rc")
		code := "GEN-" + id
		planID := ""
		if p.PlanID != nil {
			planID = *p.PlanID
		}
		m.redeemCodes[code] = redeemCode{id: id, credit: p.Credit, status: "active", planID: planID, expires: p.ExpiresAt}
		out = append(out, models.RedeemCode{
			ID: id, Code: code, Credit: p.Credit, Currency: "USD", Status: "active",
			PlanID: p.PlanID, ExpiresAt: p.ExpiresAt, CreatedAt: time.Now(), UpdatedAt: time.Now(),
		})
	}
	return out, nil
}

func (m *MemStore) CountRedeemCodes(ctx context.Context, status string) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, c := range m.redeemCodes {
		if status == "" || c.status == status {
			n++
		}
	}
	return n, nil
}

func (m *MemStore) ListRedeemCodes(ctx context.Context, status string, limit, offset int) ([]models.RedeemCode, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.RedeemCode, 0)
	for code, rc := range m.redeemCodes {
		if status != "" && rc.status != status {
			continue
		}
		c := models.RedeemCode{ID: rc.id, Code: code, Credit: rc.credit, Currency: "USD", Status: rc.status, ExpiresAt: rc.expires}
		if rc.planID != "" {
			c.PlanID = &rc.planID
		}
		out = append(out, c)
	}
	return out, nil
}

func (m *MemStore) SetRedeemCodeStatus(ctx context.Context, id, status string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for code, rc := range m.redeemCodes {
		if rc.id == id && rc.status != "claimed" {
			rc.status = status
			m.redeemCodes[code] = rc
			return nil
		}
	}
	return store.ErrNotFound
}

// --- admin platform-wide lists ---

func (m *MemStore) ListAllUsageLogs(ctx context.Context, f store.AdminLogFilter) ([]models.AdminUsageLog, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	search := strings.ToLower(f.Search)
	out := []models.AdminUsageLog{}
	skipped := 0
	for i := len(m.usage) - 1; i >= 0 && len(out) < limit; i-- {
		p := m.usage[i]
		if f.ErrorsOnly {
			if p.RequestStatus != "error" && p.RequestStatus != "timeout" {
				continue
			}
		} else if f.Status != "" && p.RequestStatus != f.Status {
			continue
		}
		email := m.users[p.UserID].Email
		model := ""
		if p.ModelID != nil {
			model = *p.ModelID
		}
		if search != "" && !strings.Contains(strings.ToLower(email+" "+model+" "+p.RequestRef+" "+p.RequestPath), search) {
			continue
		}
		if skipped < f.Offset {
			skipped++
			continue
		}
		out = append(out, models.AdminUsageLog{
			UsageLog: models.UsageLog{
				Model: p.ModelID, PromptTokens: p.PromptTokens, CompletionTok: p.CompletionTokens,
				TotalTokens: p.PromptTokens + p.CompletionTokens, EstimatedCost: p.EstimatedCost,
				CreditsCharged: p.CreditsCharged, RequestStatus: p.RequestStatus, CreatedAt: time.Now(),
			},
			UserID: p.UserID, UserEmail: email,
		})
	}
	return out, nil
}

func (m *MemStore) CountAllUsageLogs(ctx context.Context, f store.AdminLogFilter) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, p := range m.usage {
		if f.ErrorsOnly && p.RequestStatus != "error" && p.RequestStatus != "timeout" {
			continue
		}
		if !f.ErrorsOnly && f.Status != "" && p.RequestStatus != f.Status {
			continue
		}
		n++
	}
	return n, nil
}

func (m *MemStore) ListAllTransactions(ctx context.Context, txType string, limit, offset int) ([]models.AdminTransaction, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	walletUser := map[string]string{}
	for uid, w := range m.wallets {
		walletUser[w.ID] = uid
	}
	out := []models.AdminTransaction{}
	skipped := 0
	for i := len(m.ledger) - 1; i >= 0 && len(out) < limit; i-- {
		tx := m.ledger[i]
		if txType != "" && tx.TransactionType != txType {
			continue
		}
		if skipped < offset {
			skipped++
			continue
		}
		uid := walletUser[tx.WalletID]
		out = append(out, models.AdminTransaction{WalletTransaction: tx, UserID: uid, UserEmail: m.users[uid].Email})
	}
	return out, nil
}

func (m *MemStore) CountAllTransactions(ctx context.Context, txType string) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, tx := range m.ledger {
		if txType == "" || tx.TransactionType == txType {
			n++
		}
	}
	return n, nil
}

func (m *MemStore) ListAllAPIKeys(ctx context.Context, search string, limit, offset int) ([]models.AdminAPIKey, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	search = strings.ToLower(search)
	out := []models.AdminAPIKey{}
	for _, k := range m.keys {
		email := m.users[k.UserID].Email
		name := ""
		if k.Name != nil {
			name = *k.Name
		}
		if search != "" && !strings.Contains(strings.ToLower(email+" "+name), search) {
			continue
		}
		out = append(out, models.AdminAPIKey{
			ID: k.ID, UserID: k.UserID, UserEmail: email, Name: k.Name, KeyPrefix: k.KeyPrefix,
			Type: k.Type, ExpiresAt: k.ExpiresAt, LastUsedAt: k.LastUsedAt, RevokedAt: k.RevokedAt, CreatedAt: k.CreatedAt,
		})
	}
	return applyPage(out, offset, limit), nil
}

func (m *MemStore) CountAllAPIKeys(ctx context.Context, search string) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.keys)), nil
}

func (m *MemStore) ListReferrals(ctx context.Context, limit, offset int) ([]models.AdminReferral, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := []models.AdminReferral{}
	for referredID, r := range m.referrals {
		out = append(out, models.AdminReferral{
			ReferrerEmail: m.users[r.referrerID].Email, ReferredEmail: m.users[referredID].Email,
			Status: r.status, RewardCredits: r.reward, CreatedAt: time.Now(),
		})
	}
	return applyPage(out, offset, limit), nil
}

func (m *MemStore) CountReferrals(ctx context.Context) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.referrals)), nil
}

func (m *MemStore) ListWebhookEvents(ctx context.Context, limit, offset int) ([]models.AdminWebhookEvent, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := []models.AdminWebhookEvent{}
	for key := range m.payEvent {
		parts := strings.SplitN(key, ":", 2)
		ev := models.AdminWebhookEvent{PaymentID: parts[0], Processed: true, CreatedAt: time.Now()}
		if len(parts) == 2 {
			ev.ProviderEventID = parts[1]
		}
		if pm, ok := m.payments[ev.PaymentID]; ok {
			ev.Provider = pm.Provider
		}
		out = append(out, ev)
	}
	return applyPage(out, offset, limit), nil
}

func (m *MemStore) CountWebhookEvents(ctx context.Context) (int64, error) {
	if err := m.guard(ctx); err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.payEvent)), nil
}

func (m *MemStore) ListRoles(ctx context.Context) ([]models.Role, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := map[string]int{"admin": 0, "user": 0}
	for _, set := range m.roles {
		for slug, ok := range set {
			if ok {
				counts[slug]++
			}
		}
	}
	out := []models.Role{}
	for slug, n := range counts {
		out = append(out, models.Role{Slug: slug, Name: slug, Users: n})
	}
	return out, nil
}

func (m *MemStore) ListMembersByRole(ctx context.Context, slug string) ([]models.AdminMember, error) {
	if err := m.guard(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []models.AdminMember{}
	for uid, set := range m.roles {
		if !set[slug] {
			continue
		}
		roles := []string{}
		for s, ok := range set {
			if ok {
				roles = append(roles, s)
			}
		}
		u := m.users[uid]
		out = append(out, models.AdminMember{UserID: uid, Email: u.Email, Name: u.Name, Roles: roles, CreatedAt: u.CreatedAt})
	}
	return out, nil
}

// applyPage slices out[offset:offset+limit] safely for the in-memory lists.
func applyPage[T any](out []T, offset, limit int) []T {
	if offset >= len(out) {
		return []T{}
	}
	end := offset + limit
	if end > len(out) {
		end = len(out)
	}
	return out[offset:end]
}

func (m *MemStore) DeleteRedeemCode(ctx context.Context, id string) error {
	if err := m.guard(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for code, rc := range m.redeemCodes {
		if rc.id == id && rc.status != "claimed" {
			delete(m.redeemCodes, code)
			return nil
		}
	}
	return store.ErrNotFound
}
