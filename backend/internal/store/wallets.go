package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

// GetWalletByUser returns a user's wallet.
func (s *Store) GetWalletByUser(ctx context.Context, userID string) (models.Wallet, error) {
	var w models.Wallet
	err := s.pool.QueryRow(ctx,
		`SELECT id, user_id, balance, lifetime_earned, lifetime_spent, created_at, updated_at
		   FROM wallets WHERE user_id = $1`, userID).
		Scan(&w.ID, &w.UserID, &w.Balance, &w.LifetimeEarned, &w.LifetimeSpent, &w.CreatedAt, &w.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Wallet{}, ErrNotFound
	}
	return w, err
}

// ListWalletTransactions returns a user's ledger entries, newest first. AI
// usage debits are excluded — those belong on the usage/logs view, so the
// wallet history shows only credit and non-usage movements.
func (s *Store) ListWalletTransactions(ctx context.Context, userID string, limit, offset int) ([]models.WalletTransaction, error) {
	limit, offset = clampPage(limit, offset)
	rows, err := s.pool.Query(ctx,
		`SELECT t.id, t.wallet_id, t.transaction_type, t.amount, t.balance_after,
		        t.reference_type, t.reference_id, t.description, t.metadata, t.created_at
		   FROM wallet_transactions t
		   JOIN wallets w ON w.id = t.wallet_id
		  WHERE w.user_id = $1
		    AND t.transaction_type <> 'usage'
		  ORDER BY t.created_at DESC
		  LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.WalletTransaction, 0)
	for rows.Next() {
		var t models.WalletTransaction
		if err := rows.Scan(&t.ID, &t.WalletID, &t.TransactionType, &t.Amount, &t.BalanceAfter,
			&t.ReferenceType, &t.ReferenceID, &t.Description, &t.Metadata, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreditParams describes a wallet credit and its ledger entry.
type CreditParams struct {
	UserID        string
	Amount        float64 // positive amount to add
	Type          string  // ledger transaction_type, e.g. "admin_credit", "promotion", "deposit"
	ReferenceType *string
	ReferenceID   *string
	Description   string
}

// CreditWallet adds credits and appends a ledger row atomically. The wallet row
// is locked for update; balance and lifetime_earned both increase.
func (s *Store) CreditWallet(ctx context.Context, p CreditParams) (models.WalletTransaction, error) {
	if p.Amount <= 0 {
		return models.WalletTransaction{}, errors.New("credit amount must be positive")
	}
	return s.applyMovement(ctx, movement{
		userID: p.UserID, delta: p.Amount, lifetimeCol: "lifetime_earned",
		txType: p.Type, refType: p.ReferenceType, refID: p.ReferenceID, description: p.Description,
	})
}

// DebitParams describes a wallet debit and its ledger entry.
type DebitParams struct {
	UserID        string
	Amount        float64 // positive amount to deduct
	Type          string  // ledger transaction_type, e.g. "usage"
	ReferenceType *string
	ReferenceID   *string
	Description   string
}

// DebitWallet deducts credits and appends a ledger row atomically. The wallet
// row is locked for update; ErrInsufficientFunds is returned if the balance is
// too low. The ledger amount is stored negative (a debit).
func (s *Store) DebitWallet(ctx context.Context, p DebitParams) (models.WalletTransaction, error) {
	if p.Amount <= 0 {
		return models.WalletTransaction{}, errors.New("debit amount must be positive")
	}
	return s.applyMovement(ctx, movement{
		userID: p.UserID, delta: -p.Amount, lifetimeCol: "lifetime_spent", requireFunds: true,
		txType: p.Type, refType: p.ReferenceType, refID: p.ReferenceID, description: p.Description,
	})
}

// movement is a single signed wallet change plus its ledger metadata. delta is
// positive for a credit and negative for a debit; lifetimeCol receives the
// absolute amount.
type movement struct {
	userID       string
	delta        float64
	lifetimeCol  string // "lifetime_earned" or "lifetime_spent"
	requireFunds bool   // reject if the balance would go negative
	txType       string
	refType      *string
	refID        *string
	description  string
}

// applyMovement locks the wallet row, applies the signed delta, and appends the
// ledger entry in one transaction. Both CreditWallet and DebitWallet route
// through here so the lock/update/log/commit sequence lives in one place.
func (s *Store) applyMovement(ctx context.Context, m movement) (models.WalletTransaction, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.WalletTransaction{}, err
	}
	defer tx.Rollback(ctx)

	var walletID string
	var balance float64
	err = tx.QueryRow(ctx,
		`SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, m.userID).
		Scan(&walletID, &balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.WalletTransaction{}, ErrNotFound
	}
	if err != nil {
		return models.WalletTransaction{}, err
	}

	if m.requireFunds && balance+m.delta < 0 {
		return models.WalletTransaction{}, ErrInsufficientFunds
	}
	newBalance := balance + m.delta

	if _, err := tx.Exec(ctx,
		`UPDATE wallets SET balance = $2, `+m.lifetimeCol+` = `+m.lifetimeCol+` + $3 WHERE id = $1`,
		walletID, newBalance, abs(m.delta)); err != nil {
		return models.WalletTransaction{}, err
	}

	t := models.WalletTransaction{
		WalletID: walletID, TransactionType: m.txType,
		Amount: m.delta, BalanceAfter: newBalance,
		ReferenceType: m.refType, ReferenceID: m.refID,
	}
	if m.description != "" {
		t.Description = &m.description
	}
	err = tx.QueryRow(ctx,
		`INSERT INTO wallet_transactions
		   (wallet_id, transaction_type, amount, balance_after, reference_type, reference_id, description)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 RETURNING id, created_at`,
		walletID, m.txType, m.delta, newBalance, m.refType, m.refID, t.Description,
	).Scan(&t.ID, &t.CreatedAt)
	if err != nil {
		return models.WalletTransaction{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.WalletTransaction{}, err
	}
	return t, nil
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
