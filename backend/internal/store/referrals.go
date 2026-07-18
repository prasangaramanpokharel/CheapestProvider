package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
)

// RecordReferral links a new user to the referrer identified by an invite code.
// No-op (nil) if the code is unknown, empty, or self-referral — never fails signup.
func (s *Store) RecordReferral(ctx context.Context, referrerCode, referredUserID string) error {
	if referrerCode == "" {
		return nil
	}
	var referrerID string
	err := s.pool.QueryRow(ctx, `SELECT id FROM users WHERE referral_code = $1`, referrerCode).Scan(&referrerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // unknown code — ignore
	}
	if err != nil {
		return err
	}
	if referrerID == referredUserID {
		return nil // self-referral — ignore
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO referrals (referrer_user_id, referred_user_id)
		 VALUES ($1, $2) ON CONFLICT (referred_user_id) DO NOTHING`,
		referrerID, referredUserID)
	return err
}

// RewardReferralOnFirstTopUp credits BOTH sides when a referred user first tops
// up. Idempotent: only a pending referral is rewarded, and only once. Returns
// true if it credited this call.
func (s *Store) RewardReferralOnFirstTopUp(ctx context.Context, referredUserID string, reward float64) (bool, error) {
	if reward <= 0 {
		return false, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var refID, referrerID string
	err = tx.QueryRow(ctx,
		`SELECT id, referrer_user_id FROM referrals
		  WHERE referred_user_id = $1 AND status = 'pending' FOR UPDATE`, referredUserID).
		Scan(&refID, &referrerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil // no pending referral
	}
	if err != nil {
		return false, err
	}

	if err := creditWalletTx(ctx, tx, referrerID, reward, refID); err != nil {
		return false, err
	}
	if err := creditWalletTx(ctx, tx, referredUserID, reward, refID); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE referrals SET status = 'rewarded', reward_credits = $2, rewarded_at = now() WHERE id = $1`,
		refID, reward); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// creditWalletTx adds a referral_bonus credit + ledger row within an existing tx.
func creditWalletTx(ctx context.Context, tx pgx.Tx, userID string, amount float64, referralID string) error {
	var walletID string
	var balance float64
	if err := tx.QueryRow(ctx, `SELECT id, balance FROM wallets WHERE user_id = $1 FOR UPDATE`, userID).
		Scan(&walletID, &balance); err != nil {
		return err
	}
	newBalance := balance + amount
	if _, err := tx.Exec(ctx,
		`UPDATE wallets SET balance = $2, lifetime_earned = lifetime_earned + $3 WHERE id = $1`,
		walletID, newBalance, amount); err != nil {
		return err
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO wallet_transactions
		   (wallet_id, transaction_type, amount, balance_after, reference_type, reference_id, description)
		 VALUES ($1, 'referral_bonus', $2, $3, 'referral', $4, 'Referral bonus')`,
		walletID, amount, newBalance, referralID)
	return err
}

// ReferralOverview returns a user's Refer & Earn summary + recent referrals.
func (s *Store) ReferralOverview(ctx context.Context, userID string) (models.ReferralOverview, error) {
	var o models.ReferralOverview
	if err := s.pool.QueryRow(ctx, `SELECT referral_code FROM users WHERE id = $1`, userID).Scan(&o.Code); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return o, ErrNotFound
		}
		return o, err
	}
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*),
		        count(*) FILTER (WHERE status = 'pending'),
		        COALESCE(sum(reward_credits) FILTER (WHERE status = 'rewarded'), 0)
		   FROM referrals WHERE referrer_user_id = $1`, userID).
		Scan(&o.FriendsSignedUp, &o.Pending, &o.CreditsEarned); err != nil {
		return o, err
	}

	rows, err := s.pool.Query(ctx,
		`SELECT u.email, r.status, COALESCE(r.reward_credits, 0), r.created_at
		   FROM referrals r JOIN users u ON u.id = r.referred_user_id
		  WHERE r.referrer_user_id = $1 ORDER BY r.created_at DESC LIMIT 20`, userID)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	o.Recent = make([]models.ReferralEntry, 0)
	for rows.Next() {
		var e models.ReferralEntry
		var email string
		if err := rows.Scan(&email, &e.Status, &e.Credit, &e.CreatedAt); err != nil {
			return o, err
		}
		e.Friend = maskEmail(email)
		o.Recent = append(o.Recent, e)
	}
	return o, rows.Err()
}

// maskEmail turns "nurax@gmail.com" into "nu*******@gmail.com".
func maskEmail(email string) string {
	at := -1
	for i, c := range email {
		if c == '@' {
			at = i
			break
		}
	}
	if at <= 0 {
		return "***"
	}
	local, domain := email[:at], email[at:]
	keep := 2
	if len(local) < keep {
		keep = len(local)
	}
	stars := len(local) - keep
	if stars < 3 {
		stars = 3
	}
	masked := local[:keep]
	for i := 0; i < stars; i++ {
		masked += "*"
	}
	return masked + domain
}

// AdminReferralInfo returns the referral trace for one user (admin drill-down):
// who invited them (referrer email + code), how many users they have referred,
// and total credits they have earned from referrals. Absence of a referrer is
// not an error — the zero value simply means the user signed up organically.
func (s *Store) AdminReferralInfo(ctx context.Context, userID string) (models.AdminReferralInfo, error) {
	var info models.AdminReferralInfo

	var refEmail, refCode *string
	err := s.pool.QueryRow(ctx,
		`SELECT ref.email, ref.referral_code
		   FROM referrals r
		   JOIN users ref ON ref.id = r.referrer_user_id
		  WHERE r.referred_user_id = $1`, userID).
		Scan(&refEmail, &refCode)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return info, err
	}
	if refEmail != nil {
		info.ReferredByEmail = maskEmail(*refEmail)
	}
	if refCode != nil {
		info.ReferredByCode = *refCode
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*),
		        COALESCE(sum(reward_credits) FILTER (WHERE status = 'rewarded'), 0)
		   FROM referrals WHERE referrer_user_id = $1`, userID).
		Scan(&info.FriendsReferred, &info.CreditsEarned); err != nil {
		return info, err
	}
	return info, nil
}
