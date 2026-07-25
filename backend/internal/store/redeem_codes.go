package store

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"
	"time"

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

// RedeemCodeParams describes an admin-created code batch.
type RedeemCodeParams struct {
	Credit    float64
	PlanID    *string
	ExpiresAt *time.Time
	CreatedBy string
	Count     int
}

const redeemCodeCols = `rc.id, rc.code, rc.credit, rc.currency, rc.status, rc.plan_id, p.name,
	rc.expires_at, u.email, rc.claimed_at, rc.created_at, rc.updated_at`

func scanRedeemCode(row pgx.Row) (models.RedeemCode, error) {
	var c models.RedeemCode
	err := row.Scan(&c.ID, &c.Code, &c.Credit, &c.Currency, &c.Status, &c.PlanID, &c.PlanName,
		&c.ExpiresAt, &c.ClaimedBy, &c.ClaimedAt, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

// CreateRedeemCodes generates Count random codes with the given grant.
func (s *Store) CreateRedeemCodes(ctx context.Context, p RedeemCodeParams) ([]models.RedeemCode, error) {
	out := make([]models.RedeemCode, 0, p.Count)
	for range p.Count {
		code, err := generateCode()
		if err != nil {
			return nil, err
		}
		var c models.RedeemCode
		err = s.pool.QueryRow(ctx,
			`INSERT INTO redeem_codes (code, credit, plan_id, expires_at, created_by)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING id, code, credit, currency, status, plan_id, expires_at, created_at, updated_at`,
			code, p.Credit, p.PlanID, p.ExpiresAt, p.CreatedBy).
			Scan(&c.ID, &c.Code, &c.Credit, &c.Currency, &c.Status, &c.PlanID, &c.ExpiresAt, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// ListRedeemCodes returns codes newest first, optionally filtered by status.
// CountRedeemCodes returns the total matching the optional status filter.
func (s *Store) CountRedeemCodes(ctx context.Context, status string) (int64, error) {
	var n int64
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM redeem_codes WHERE ($1 = '' OR status::text = $1)`, status).Scan(&n)
	return n, err
}

func (s *Store) ListRedeemCodes(ctx context.Context, status string, limit, offset int) ([]models.RedeemCode, error) {
	limit, offset = clampPage(limit, offset)
	sql := `SELECT ` + redeemCodeCols + `
	          FROM redeem_codes rc
	          LEFT JOIN plans p ON p.id = rc.plan_id
	          LEFT JOIN users u ON u.id = rc.claimed_by`
	args := []any{limit, offset}
	if status != "" {
		sql += ` WHERE rc.status = $3`
		args = append(args, status)
	}
	sql += ` ORDER BY rc.created_at DESC LIMIT $1 OFFSET $2`
	rows, err := s.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]models.RedeemCode, 0)
	for rows.Next() {
		c, err := scanRedeemCode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetRedeemCodeStatus flips an unclaimed code between active and disabled.
// Claimed codes are immutable.
func (s *Store) SetRedeemCodeStatus(ctx context.Context, id, status string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE redeem_codes SET status = $2 WHERE id = $1 AND status <> 'claimed'`, id, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteRedeemCode removes an unclaimed code; claimed codes are kept for audit.
func (s *Store) DeleteRedeemCode(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM redeem_codes WHERE id = $1 AND status <> 'claimed'`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// generateCode returns a XXXX-XXXX-XXXX-XXXX code from an unambiguous
// alphabet (no 0/O/1/I).
func generateCode() (string, error) {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	var b strings.Builder
	for i, r := range raw {
		if i > 0 && i%4 == 0 {
			b.WriteByte('-')
		}
		b.WriteByte(alphabet[int(r)%len(alphabet)])
	}
	return b.String(), nil
}
