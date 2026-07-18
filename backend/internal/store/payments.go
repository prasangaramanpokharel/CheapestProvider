package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

const paymentCols = `p.id, u_provider.slug, p.external_payment_id, p.amount, p.currency,
	p.credits_awarded, p.status, p.paid_at, p.created_at, p.user_id`

func scanPayment(row pgx.Row) (models.Payment, error) {
	var pm models.Payment
	err := row.Scan(&pm.ID, &pm.Provider, &pm.ExternalPaymentID, &pm.Amount, &pm.Currency,
		&pm.CreditsAwarded, &pm.Status, &pm.PaidAt, &pm.CreatedAt, &pm.UserID)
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
}

// CreatePayment inserts a pending payment linked to a provider.
func (s *Store) CreatePayment(ctx context.Context, p CreatePaymentParams) (models.Payment, error) {
	var pm models.Payment
	err := s.pool.QueryRow(ctx,
		`INSERT INTO payments (user_id, payment_provider_id, amount, currency, credits_awarded, exchange_rate, status)
		 SELECT $1, pp.id, $3, $4, $5, $6, 'pending' FROM payment_providers pp WHERE pp.slug = $2
		 RETURNING id, status, created_at, user_id, amount, currency, credits_awarded`,
		p.UserID, p.ProviderSlug, p.Amount, p.Currency, p.CreditsAwarded, p.ExchangeRate).
		Scan(&pm.ID, &pm.Status, &pm.CreatedAt, &pm.UserID, &pm.Amount, &pm.Currency, &pm.CreditsAwarded)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Payment{}, ErrNotFound // unknown provider slug
	}
	pm.Provider = p.ProviderSlug
	return pm, err
}

// SetPaymentExternalID records the gateway's track id on a payment.
func (s *Store) SetPaymentExternalID(ctx context.Context, id, externalID string) error {
	return s.execOwned(ctx,
		`UPDATE payments SET external_payment_id = $2 WHERE id = $1`, id, externalID)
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
	err = tx.QueryRow(ctx,
		`SELECT user_id, status, credits_awarded FROM payments WHERE id = $1 FOR UPDATE`, paymentID).
		Scan(&userID, &status, &credits)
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

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
