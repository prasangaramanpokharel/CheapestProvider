package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

const paymentCols = `p.id, u_provider.slug, p.external_payment_id, p.amount, p.currency,
	p.credits_awarded, p.status, p.paid_at, p.created_at, p.user_id, COALESCE(p.payment_url, '')`

func scanPayment(row pgx.Row) (models.Payment, error) {
	var pm models.Payment
	err := row.Scan(&pm.ID, &pm.Provider, &pm.ExternalPaymentID, &pm.Amount, &pm.Currency,
		&pm.CreditsAwarded, &pm.Status, &pm.PaidAt, &pm.CreatedAt, &pm.UserID, &pm.PaymentURL)
	return pm, err
}

// CreatePaymentParams describes a new pending payment.
type CreatePaymentParams struct {
	UserID         string
	ProviderSlug   string
	Amount         float64
	Currency       string
	CreditsAwarded float64
	ExchangeRate   float64
	PlanID         *string // set when this payment buys a plan (enrolls on settle)
}

// CreatePayment inserts a pending payment linked to a provider.
func (s *Store) CreatePayment(ctx context.Context, p CreatePaymentParams) (models.Payment, error) {
	var pm models.Payment
	err := s.pool.QueryRow(ctx,
		`INSERT INTO payments (user_id, payment_provider_id, amount, currency, credits_awarded, exchange_rate, plan_id, status)
		 SELECT $1, pp.id, $3, $4, $5, $6, $7, 'pending' FROM payment_providers pp WHERE pp.slug = $2
		 RETURNING id, status, created_at, user_id, amount, currency, credits_awarded`,
		p.UserID, p.ProviderSlug, p.Amount, p.Currency, p.CreditsAwarded, p.ExchangeRate, p.PlanID).
		Scan(&pm.ID, &pm.Status, &pm.CreatedAt, &pm.UserID, &pm.Amount, &pm.Currency, &pm.CreditsAwarded)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Payment{}, ErrNotFound // unknown provider slug
	}
	pm.Provider = p.ProviderSlug
	return pm, err
}

// SetPaymentExternalID records the gateway's track id and hosted checkout URL
// on a payment, so a pending invoice can be resumed later.
func (s *Store) SetPaymentExternalID(ctx context.Context, id, externalID, paymentURL string) error {
	return s.execOwned(ctx,
		`UPDATE payments SET external_payment_id = $2, payment_url = $3 WHERE id = $1`,
		id, externalID, paymentURL)
}

// ExpirePendingPayment marks a single pending payment expired (e.g. on an
// OxaPay "Expired" webhook). No-op if it already settled or expired.
func (s *Store) ExpirePendingPayment(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE payments SET status = 'expired', updated_at = now()
		  WHERE id = $1 AND status = 'pending'`, id)
	return err
}

// ExpireStalePayments flips pending payments past their invoice lifetime to
// 'expired' so history stops showing dead top-ups as pending. Returns the count.
func (s *Store) ExpireStalePayments(ctx context.Context, olderThan time.Duration) (int64, error) {
	ct, err := s.pool.Exec(ctx,
		`UPDATE payments SET status = 'expired', updated_at = now()
		  WHERE status = 'pending' AND created_at < now() - $1::interval`,
		olderThan.String())
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}

// GetPaymentByID loads a payment by its id (used by the webhook via order_id).
func (s *Store) GetPaymentByID(ctx context.Context, id string) (models.Payment, error) {
	pm, err := scanPayment(s.pool.QueryRow(ctx,
		`SELECT `+paymentCols+` FROM payments p
		   JOIN payment_providers u_provider ON u_provider.id = p.payment_provider_id
		  WHERE p.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Payment{}, ErrNotFound
	}
	return pm, err
}

// GetUserPayment loads a payment owned by a specific user.
func (s *Store) GetUserPayment(ctx context.Context, userID, id string) (models.Payment, error) {
	pm, err := scanPayment(s.pool.QueryRow(ctx,
		`SELECT `+paymentCols+` FROM payments p
		   JOIN payment_providers u_provider ON u_provider.id = p.payment_provider_id
		  WHERE p.id = $1 AND p.user_id = $2`, id, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Payment{}, ErrNotFound
	}
	return pm, err
}

// ListUserPayments returns a user's payments, newest first.
func (s *Store) ListUserPayments(ctx context.Context, userID string, limit, offset int) ([]models.Payment, error) {
	limit, offset = clampPage(limit, offset)
	return s.queryPayments(ctx,
		`SELECT `+paymentCols+` FROM payments p
		   JOIN payment_providers u_provider ON u_provider.id = p.payment_provider_id
		  WHERE p.user_id = $1 ORDER BY p.created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
}

// ListPayments returns all payments (admin), newest first.
// CountPayments returns the total payment count, for admin pagination.
func (s *Store) CountPayments(ctx context.Context) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM payments`).Scan(&n)
	return n, err
}

func (s *Store) ListPayments(ctx context.Context, limit, offset int) ([]models.Payment, error) {
	limit, offset = clampPage(limit, offset)
	return s.queryPayments(ctx,
		`SELECT `+paymentCols+` FROM payments p
		   JOIN payment_providers u_provider ON u_provider.id = p.payment_provider_id
		  ORDER BY p.created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
}

func (s *Store) queryPayments(ctx context.Context, sql string, args ...any) ([]models.Payment, error) {
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.Payment, 0)
	for rows.Next() {
		pm, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, pm)
	}
	return out, rows.Err()
}

// RecordPaymentEvent stores a webhook event idempotently. Returns false if this
// (payment, provider_event_id) was already recorded.
func (s *Store) RecordPaymentEvent(ctx context.Context, paymentID, providerEventID, eventType string, payload json.RawMessage) (bool, error) {
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	ct, err := s.pool.Exec(ctx,
		`INSERT INTO payment_events (payment_id, provider_event_id, event_type, payload, processed, processed_at)
		 VALUES ($1, $2, $3, $4, true, now())
		 ON CONFLICT (payment_id, provider_event_id) DO NOTHING`,
		paymentID, providerEventID, eventType, payload)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() == 1, nil
}

// SettlePayment atomically marks a payment completed and credits the wallet
// exactly once. Returns true if it credited, false if already settled.
func (s *Store) SettlePayment(ctx context.Context, paymentID string) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var userID, status string
	var credits float64
	var planID *string
	err = tx.QueryRow(ctx,
		`SELECT user_id, status, credits_awarded, plan_id FROM payments WHERE id = $1 FOR UPDATE`, paymentID).
		Scan(&userID, &status, &credits, &planID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrNotFound
	}
	if err != nil {
		return false, err
	}
	if status == "completed" {
		return false, nil // already settled — idempotent
	}

	if _, err := tx.Exec(ctx,
		`UPDATE payments SET status = 'completed', paid_at = now() WHERE id = $1`, paymentID); err != nil {
		return false, err
	}

	// Credit the wallet + ledger (mirror of CreditWallet, in this tx).
	var walletID string
	var balance float64
	if err := tx.QueryRow(ctx, `SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&walletID, &balance); err != nil {
		return false, err
	}
	newBalance := balance + credits
	if _, err := tx.Exec(ctx,
		`UPDATE wallets SET balance = $2, lifetime_earned = lifetime_earned + $3 WHERE id = $1`,
		walletID, newBalance, credits); err != nil {
		return false, err
	}
	refType := "payment"
	if _, err := tx.Exec(ctx,
		`INSERT INTO wallet_transactions
		   (wallet_id, transaction_type, amount, balance_after, reference_type, reference_id, description)
		 VALUES ($1, 'deposit', $2, $3, $4, $5, 'Credit top-up')`,
		walletID, credits, newBalance, refType, paymentID); err != nil {
		return false, err
	}

	// A plan-linked payment enrolls the plan in the same transaction that credits
	// the wallet, so premium access unlocks only once money has settled. Cancel any
	// prior active enrollment first (a user holds at most one plan), then activate
	// for the plan's duration.
	if planID != nil {
		var duration int
		if err := tx.QueryRow(ctx,
			`SELECT duration_days FROM plans WHERE id = $1 AND status = 'active'`, *planID).
			Scan(&duration); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE plan_enrollments SET status = 'cancelled' WHERE user_id = $1 AND status = 'active'`,
			userID); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO plan_enrollments (user_id, plan_id, expiry_date, status)
			 VALUES ($1, $2, now() + make_interval(days => $3), 'active')`,
			userID, *planID, duration); err != nil {
			return false, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
