package store

import (
	"context"
	"strconv"
	"strings"

	"github.com/prasanga/ai-gateway/internal/models"
)

// --- platform-wide request logs (admin Requests / Errors) ---

// AdminLogFilter narrows the platform-wide usage-log query. Zero values are
// ignored. ErrorsOnly restricts to failed requests (Errors view).
type AdminLogFilter struct {
	Status     string
	Search     string // matches user email, model slug, request_ref, or path
	ErrorsOnly bool
	Limit      int
	Offset     int
}

// ListAllUsageLogs returns request logs across every user, newest first.
func (s *Store) ListAllUsageLogs(ctx context.Context, f AdminLogFilter) ([]models.AdminUsageLog, error) {
	where, args := adminLogWhere(f)
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	args = append(args, limit)
	limIdx := strconv.Itoa(len(args))
	args = append(args, f.Offset)
	offIdx := strconv.Itoa(len(args))

	q := `SELECT ul.id, m.slug, p.slug, ul.prompt_tokens, ul.completion_tokens, ul.total_tokens,
	             ul.cache_read_tokens, ul.cache_write_tokens, ul.estimated_cost, ul.credits_charged,
	             ul.latency_ms, ul.request_status, ul.request_method, ul.request_path, ul.request_ref, ul.created_at,
	             ul.user_id, u.email
	        FROM usage_logs ul
	        JOIN users u ON u.id = ul.user_id
	        LEFT JOIN models m ON m.id = ul.model_id
	        LEFT JOIN providers p ON p.id = ul.provider_id
	       WHERE ` + strings.Join(where, " AND ") +
		` ORDER BY ul.created_at DESC LIMIT $` + limIdx + ` OFFSET $` + offIdx

	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminUsageLog, 0)
	for rows.Next() {
		var a models.AdminUsageLog
		if err := rows.Scan(&a.ID, &a.Model, &a.Provider, &a.PromptTokens, &a.CompletionTok, &a.TotalTokens,
			&a.CacheReadTokens, &a.CacheWriteTokens, &a.EstimatedCost, &a.CreditsCharged,
			&a.LatencyMs, &a.RequestStatus, &a.RequestMethod, &a.RequestPath, &a.RequestRef, &a.CreatedAt,
			&a.UserID, &a.UserEmail); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountAllUsageLogs returns the total rows matching a platform-wide log filter.
func (s *Store) CountAllUsageLogs(ctx context.Context, f AdminLogFilter) (int64, error) {
	where, args := adminLogWhere(f)
	q := `SELECT count(*) FROM usage_logs ul
	        JOIN users u ON u.id = ul.user_id
	        LEFT JOIN models m ON m.id = ul.model_id
	       WHERE ` + strings.Join(where, " AND ")
	var n int64
	err := s.pool.QueryRow(ctx, q, args...).Scan(&n)
	return n, err
}

func adminLogWhere(f AdminLogFilter) ([]string, []any) {
	args := []any{}
	where := []string{"TRUE"}
	if f.ErrorsOnly {
		where = append(where, "ul.request_status IN ('error','timeout')")
	} else if f.Status != "" {
		args = append(args, f.Status)
		where = append(where, "ul.request_status = $"+strconv.Itoa(len(args)))
	}
	if f.Search != "" {
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		i := strconv.Itoa(len(args))
		where = append(where, "(lower(u.email) LIKE $"+i+" OR lower(coalesce(m.slug,'')) LIKE $"+i+
			" OR lower(coalesce(ul.request_ref,'')) LIKE $"+i+" OR lower(coalesce(ul.request_path,'')) LIKE $"+i+")")
	}
	return where, args
}

// --- platform-wide wallet ledger (admin Transactions) ---

// ListAllTransactions returns wallet-ledger rows across every user, newest
// first. A non-empty txType filters by transaction_type.
func (s *Store) ListAllTransactions(ctx context.Context, txType string, limit, offset int) ([]models.AdminTransaction, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT wt.id, wt.wallet_id, wt.transaction_type, wt.amount, wt.balance_after,
		        wt.reference_type, wt.reference_id, wt.description, wt.metadata, wt.created_at,
		        w.user_id, u.email
		   FROM wallet_transactions wt
		   JOIN wallets w ON w.id = wt.wallet_id
		   JOIN users u ON u.id = w.user_id
		  WHERE ($3 = '' OR wt.transaction_type::text = $3)
		  ORDER BY wt.created_at DESC LIMIT $1 OFFSET $2`, limit, offset, txType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminTransaction, 0)
	for rows.Next() {
		var a models.AdminTransaction
		if err := rows.Scan(&a.ID, &a.WalletID, &a.TransactionType, &a.Amount, &a.BalanceAfter,
			&a.ReferenceType, &a.ReferenceID, &a.Description, &a.Metadata, &a.CreatedAt,
			&a.UserID, &a.UserEmail); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountAllTransactions returns the total ledger rows matching the type filter.
func (s *Store) CountAllTransactions(ctx context.Context, txType string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM wallet_transactions WHERE ($1 = '' OR transaction_type::text = $1)`, txType).Scan(&n)
	return n, err
}

// --- platform-wide API keys (admin API Keys) ---

// ListAllAPIKeys returns API keys across every user, newest first. A non-empty
// search matches the owner email or the key name. The secret is never returned.
func (s *Store) ListAllAPIKeys(ctx context.Context, search string, limit, offset int) ([]models.AdminAPIKey, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT k.id, k.user_id, u.email, k.name, k.key_prefix, k.type,
		        k.expires_at, k.last_used_at, k.revoked_at, k.created_at
		   FROM api_keys k
		   JOIN users u ON u.id = k.user_id
		  WHERE ($3 = '' OR u.email ILIKE '%' || $3 || '%' OR coalesce(k.name,'') ILIKE '%' || $3 || '%')
		  ORDER BY k.created_at DESC LIMIT $1 OFFSET $2`, limit, offset, search)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminAPIKey, 0)
	for rows.Next() {
		var a models.AdminAPIKey
		if err := rows.Scan(&a.ID, &a.UserID, &a.UserEmail, &a.Name, &a.KeyPrefix, &a.Type,
			&a.ExpiresAt, &a.LastUsedAt, &a.RevokedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountAllAPIKeys returns the total API-key count matching the search.
func (s *Store) CountAllAPIKeys(ctx context.Context, search string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM api_keys k JOIN users u ON u.id = k.user_id
		  WHERE ($1 = '' OR u.email ILIKE '%' || $1 || '%' OR coalesce(k.name,'') ILIKE '%' || $1 || '%')`,
		search).Scan(&n)
	return n, err
}

// --- referrals (admin Referrals) ---

// ListReferrals returns referral edges across the platform, newest first.
func (s *Store) ListReferrals(ctx context.Context, limit, offset int) ([]models.AdminReferral, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT rf.id, ru.email, rd.email, rf.status, COALESCE(rf.reward_credits, 0),
		        rf.rewarded_at, rf.created_at
		   FROM referrals rf
		   JOIN users ru ON ru.id = rf.referrer_user_id
		   JOIN users rd ON rd.id = rf.referred_user_id
		  ORDER BY rf.created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminReferral, 0)
	for rows.Next() {
		var a models.AdminReferral
		if err := rows.Scan(&a.ID, &a.ReferrerEmail, &a.ReferredEmail, &a.Status,
			&a.RewardCredits, &a.RewardedAt, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountReferrals returns the total referral count.
func (s *Store) CountReferrals(ctx context.Context) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM referrals`).Scan(&n)
	return n, err
}

// --- payment webhooks (admin Webhooks) ---

// ListWebhookEvents returns payment provider webhook/IPN events, newest first.
func (s *Store) ListWebhookEvents(ctx context.Context, limit, offset int) ([]models.AdminWebhookEvent, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT pe.id, pe.payment_id, pp.slug, pe.provider_event_id, pe.event_type,
		        pe.processed, pe.payload, pe.created_at
		   FROM payment_events pe
		   JOIN payments p ON p.id = pe.payment_id
		   JOIN payment_providers pp ON pp.id = p.payment_provider_id
		  ORDER BY pe.created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminWebhookEvent, 0)
	for rows.Next() {
		var a models.AdminWebhookEvent
		if err := rows.Scan(&a.ID, &a.PaymentID, &a.Provider, &a.ProviderEventID, &a.EventType,
			&a.Processed, &a.Payload, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// CountWebhookEvents returns the total webhook-event count.
func (s *Store) CountWebhookEvents(ctx context.Context) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM payment_events`).Scan(&n)
	return n, err
}

// --- roles & admins (admin System) ---

// ListRoles returns every role with its member count.
func (s *Store) ListRoles(ctx context.Context) ([]models.Role, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT r.id, r.slug, r.name, count(ur.user_id)
		   FROM roles r
		   LEFT JOIN user_roles ur ON ur.role_id = r.id
		  GROUP BY r.id ORDER BY r.slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Role, 0)
	for rows.Next() {
		var r models.Role
		if err := rows.Scan(&r.ID, &r.Slug, &r.Name, &r.Users); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListMembersByRole returns users holding the given role slug (admin Admins
// view when slug='admin'), each with all their roles.
func (s *Store) ListMembersByRole(ctx context.Context, slug string) ([]models.AdminMember, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT u.id, u.email, u.name, u.created_at,
		        COALESCE(array_agg(ar.slug) FILTER (WHERE ar.slug IS NOT NULL), '{}')
		   FROM users u
		   JOIN user_roles ur ON ur.user_id = u.id
		   JOIN roles r ON r.id = ur.role_id AND r.slug = $1
		   LEFT JOIN user_roles aur ON aur.user_id = u.id
		   LEFT JOIN roles ar ON ar.id = aur.role_id
		  GROUP BY u.id ORDER BY u.created_at DESC`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.AdminMember, 0)
	for rows.Next() {
		var m models.AdminMember
		if err := rows.Scan(&m.UserID, &m.Email, &m.Name, &m.CreatedAt, &m.Roles); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
