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

// RedeemCode atomically claims a code for userID and credits their wallet.
// The code row is locked for update so concurrent claims serialize; exactly
// one wins, the rest see ErrCodeClaimed.
func (s *Store) RedeemCode(ctx context.Context, userID, code string) (models.WalletTransaction, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.WalletTransaction{}, err
	}
	defer tx.Rollback(ctx)

	var id, status string
	var credit float64
	var lapsed bool
	err = tx.QueryRow(ctx,
		`SELECT id, status, credit, expires_at IS NOT NULL AND expires_at < now()
		   FROM redeem_codes WHERE code = $1 FOR UPDATE`, code).
		Scan(&id, &status, &credit, &lapsed)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.WalletTransaction{}, ErrNotFound
	}
	if err != nil {
		return models.WalletTransaction{}, err
	}
	switch {
	case status == "claimed":
		return models.WalletTransaction{}, ErrCodeClaimed
	case status != "active" || lapsed:
		return models.WalletTransaction{}, ErrCodeExpired
	}

	var walletID string
	var balance float64
	err = tx.QueryRow(ctx,
		`SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&walletID, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.WalletTransaction{}, ErrNotFound
	}
	if err != nil {
		return models.WalletTransaction{}, err
	}

	newBalance := balance + credit
	if _, err := tx.Exec(ctx,
		`UPDATE wallets SET balance = $2, lifetime_earned = lifetime_earned + $3 WHERE id = $1`,
		walletID, newBalance, credit); err != nil {
		return models.WalletTransaction{}, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE redeem_codes SET status = 'claimed', claimed_by = $2, claimed_at = now() WHERE id = $1`,
		id, userID); err != nil {
		return models.WalletTransaction{}, err
	}

	refType, desc := "redeem_code", "Redeem code: "+code
	t := models.WalletTransaction{
		WalletID: walletID, TransactionType: "redeem_code",
		Amount: credit, BalanceAfter: newBalance,
		ReferenceType: &refType, ReferenceID: &id, Description: &desc,
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO wallet_transactions
		   (wallet_id, transaction_type, amount, balance_after, reference_type, reference_id, description)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		walletID, t.TransactionType, credit, newBalance, t.ReferenceType, t.ReferenceID, t.Description,
	).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return models.WalletTransaction{}, err
	}
	return t, tx.Commit(ctx)
}
