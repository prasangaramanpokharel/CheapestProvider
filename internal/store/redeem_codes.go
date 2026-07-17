package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

var (
	ErrCodeExpired = errors.New("redeem code expired")
	ErrCodeClaimed = errors.New("redeem code already claimed")
)

// RedeemResult is what a claimed code granted: a wallet credit (Txn set when
// Credited > 0) and/or a plan enrollment (Plan set when the code carried one).
type RedeemResult struct {
	Credited float64                   `json:"credited"`
	Balance  float64                   `json:"balance"`
	Txn      *models.WalletTransaction `json:"transaction,omitempty"`
	Plan     *models.Plan              `json:"plan,omitempty"`
}

// RedeemCode atomically claims a code for userID, crediting their wallet and
// activating the attached plan, if any. The code row is locked for update so
// concurrent claims serialize; exactly one wins, the rest see ErrCodeClaimed.
func (s *Store) RedeemCode(ctx context.Context, userID, code string) (RedeemResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return RedeemResult{}, err
	}
	defer tx.Rollback(ctx)

	var id, status string
	var planID *string
	var credit float64
	var lapsed bool
	err = tx.QueryRow(ctx,
		`SELECT id, status, credit, plan_id, expires_at IS NOT NULL AND expires_at < now()
		   FROM redeem_codes WHERE code = $1 FOR UPDATE`, code).
		Scan(&id, &status, &credit, &planID, &lapsed)
	if errors.Is(err, pgx.ErrNoRows) {
		return RedeemResult{}, ErrNotFound
	}
	if err != nil {
		return RedeemResult{}, err
	}
	switch {
	case status == "claimed":
		return RedeemResult{}, ErrCodeClaimed
	case status != "active" || lapsed:
		return RedeemResult{}, ErrCodeExpired
	}

	var walletID string
	var balance float64
	err = tx.QueryRow(ctx,
		`SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&walletID, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return RedeemResult{}, ErrNotFound
	}
	if err != nil {
		return RedeemResult{}, err
	}

	res := RedeemResult{Credited: credit, Balance: balance}
	if credit > 0 {
		res.Balance = balance + credit
		if _, err := tx.Exec(ctx,
			`UPDATE wallets SET balance = $2, lifetime_earned = lifetime_earned + $3 WHERE id = $1`,
			walletID, res.Balance, credit); err != nil {
			return RedeemResult{}, err
		}
		refType, desc := "redeem_code", "Redeem code: "+code
		t := models.WalletTransaction{
			WalletID: walletID, TransactionType: "redeem_code",
			Amount: credit, BalanceAfter: res.Balance,
			ReferenceType: &refType, ReferenceID: &id, Description: &desc,
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO wallet_transactions
			   (wallet_id, transaction_type, amount, balance_after, reference_type, reference_id, description)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id, created_at`,
			walletID, t.TransactionType, credit, res.Balance, t.ReferenceType, t.ReferenceID, t.Description,
		).Scan(&t.ID, &t.CreatedAt)
		if err != nil {
			return RedeemResult{}, err
		}
		res.Txn = &t
	}

	// Plan grant: cancel any active enrollment and start the code's plan, same
	// semantics as EnrollUser but inside this transaction.
	if planID != nil {
		var p models.Plan
		err = tx.QueryRow(ctx,
			`SELECT id, name, price, duration_days FROM plans WHERE id = $1 AND status = 'active'`,
			*planID).Scan(&p.ID, &p.Name, &p.Price, &p.DurationDays)
		if errors.Is(err, pgx.ErrNoRows) {
			return RedeemResult{}, ErrNotFound
		}
		if err != nil {
			return RedeemResult{}, err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE plan_enrollments SET status = 'cancelled' WHERE user_id = $1 AND status = 'active'`,
			userID); err != nil {
			return RedeemResult{}, err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO plan_enrollments (user_id, plan_id, expiry_date, status)
			 VALUES ($1, $2, now() + make_interval(days => $3), 'active')`,
			userID, p.ID, p.DurationDays); err != nil {
			return RedeemResult{}, err
		}
		res.Plan = &p
	}

	if _, err := tx.Exec(ctx,
		`UPDATE redeem_codes SET status = 'claimed', claimed_by = $2, claimed_at = now() WHERE id = $1`,
		id, userID); err != nil {
		return RedeemResult{}, err
	}
	return res, tx.Commit(ctx)
}
