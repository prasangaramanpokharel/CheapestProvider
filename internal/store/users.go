package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prasanga/ai-gateway/internal/models"
	"github.com/prasanga/ai-gateway/pkg/crypto"
)

// newReferralCode returns a short unique-ish invite code, e.g. "FRE-a1b2c3d4e5".
func newReferralCode() string {
	token, _ := crypto.RandomHex(5)
	return "FRE-" + token
}

// CreateUser inserts a user and their wallet in a single transaction.
// Returns ErrDuplicate if the email is already taken.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash string, name *string) (models.User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.User{}, err
	}
	defer tx.Rollback(ctx)

	var u models.User
	u.Email = email
	u.Name = name
	u.ReferralCode = newReferralCode()
	err = tx.QueryRow(ctx,
		`INSERT INTO users (email, password_hash, name, referral_code)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, status, created_at, updated_at`,
		email, passwordHash, name, u.ReferralCode,
	).Scan(&u.ID, &u.Status, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return models.User{}, ErrDuplicate
		}
		return models.User{}, err
	}

	if _, err := tx.Exec(ctx, `INSERT INTO wallets (user_id) VALUES ($1)`, u.ID); err != nil {
		return models.User{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.User{}, err
	}
	return u, nil
}

// GetUserByEmail returns an active user (including password hash) by email.
func (s *Store) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	return s.scanUser(ctx,
		`SELECT id, email, name, status, password_hash, email_verified_at, referral_code, created_at, updated_at
		   FROM users WHERE email = $1 AND status <> 'deleted'`, email)
}

// GetUserByID returns an active user by id.
func (s *Store) GetUserByID(ctx context.Context, id string) (models.User, error) {
	return s.scanUser(ctx,
		`SELECT id, email, name, status, password_hash, email_verified_at, referral_code, created_at, updated_at
		   FROM users WHERE id = $1 AND status <> 'deleted'`, id)
}

func (s *Store) scanUser(ctx context.Context, sql string, arg any) (models.User, error) {
	var u models.User
	var pw *string
	var code *string
	err := s.pool.QueryRow(ctx, sql, arg).Scan(
		&u.ID, &u.Email, &u.Name, &u.Status, &pw, &u.EmailVerifiedAt, &code, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	if pw != nil {
		u.PasswordHash = *pw
	}
	if code != nil {
		u.ReferralCode = *code
	}
	return u, nil
}

// UpdateUserName updates a user's display name.
func (s *Store) UpdateUserName(ctx context.Context, id string, name *string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE users SET name = $2 WHERE id = $1 AND status <> 'deleted'`, id, name)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteUser soft-deletes a user (hard delete is blocked by the immutable ledger).
func (s *Store) DeleteUser(ctx context.Context, id string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE users SET status = 'deleted' WHERE id = $1 AND status <> 'deleted'`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// --- refresh tokens ---

// SaveRefreshToken stores a hashed refresh token.
func (s *Store) SaveRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, tokenHash, expiresAt)
	return err
}

// GetValidRefreshToken returns the owning user id for a live refresh token.
func (s *Store) GetValidRefreshToken(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	err := s.pool.QueryRow(ctx,
		`SELECT user_id FROM refresh_tokens
		  WHERE token_hash = $1 AND revoked_at IS NULL AND expires_at > now()`,
		tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return userID, err
}

// RevokeRefreshToken marks a refresh token revoked (idempotent).
func (s *Store) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE token_hash = $1 AND revoked_at IS NULL`,
		tokenHash)
	return err
}

// --- password reset tokens ---

// SavePasswordResetToken stores a hashed single-use reset token.
func (s *Store) SavePasswordResetToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, tokenHash, expiresAt)
	return err
}

// ConsumePasswordResetToken atomically redeems a live reset token, returning the
// owning user id. Marking used_at in the same UPDATE prevents token reuse under
// concurrency. Returns ErrNotFound when the token is missing, expired, or used.
func (s *Store) ConsumePasswordResetToken(ctx context.Context, tokenHash string) (string, error) {
	var userID string
	err := s.pool.QueryRow(ctx,
		`UPDATE password_reset_tokens SET used_at = now()
		  WHERE token_hash = $1 AND used_at IS NULL AND expires_at > now()
		  RETURNING user_id`,
		tokenHash).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return userID, err
}

// UpdatePassword sets a user's password hash. Also revokes their refresh tokens
// so a reset invalidates existing sessions.
func (s *Store) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	ct, err := tx.Exec(ctx,
		`UPDATE users SET password_hash = $2 WHERE id = $1 AND status <> 'deleted'`,
		userID, passwordHash)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = now() WHERE user_id = $1 AND revoked_at IS NULL`,
		userID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
