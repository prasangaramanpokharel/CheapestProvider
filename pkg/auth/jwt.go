package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/prasanga/ai-gateway/pkg/crypto"
)

// ErrInvalidToken is returned when an access token cannot be validated.
var ErrInvalidToken = errors.New("invalid token")

// TokenManager issues and validates stateless access JWTs.
type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewTokenManager creates a TokenManager.
func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration) *TokenManager {
	return &TokenManager{secret: []byte(secret), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

// RefreshTTL exposes the configured refresh-token lifetime.
func (m *TokenManager) RefreshTTL() time.Duration { return m.refreshTTL }

// PasswordResetTTL is how long a password-reset link stays valid.
func (m *TokenManager) PasswordResetTTL() time.Duration { return time.Hour }

// IssueAccess returns a signed access token for userID and its expiry.
func (m *TokenManager) IssueAccess(userID string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(m.accessTTL)
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

// ParseAccess validates a token and returns its subject (user ID).
func (m *TokenManager) ParseAccess(token string) (string, error) {
	claims := &jwt.RegisteredClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	})
	if err != nil || !parsed.Valid || claims.Subject == "" {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}

// GenerateRefreshToken returns a new opaque refresh token (raw, to hand to the
// client) and its SHA-256 hash (to store).
func GenerateRefreshToken() (raw, hash string, err error) {
	raw, err = crypto.RandomURLToken(32)
	if err != nil {
		return "", "", err
	}
	return raw, HashToken(raw), nil
}

// GeneratePasswordResetToken returns a new opaque reset token and its hash. Same
// construction as refresh tokens: only the hash is ever stored.
func GeneratePasswordResetToken() (raw, hash string, err error) {
	return GenerateRefreshToken()
}

// HashToken returns the hex SHA-256 of a token (refresh tokens, etc.).
func HashToken(raw string) string {
	return crypto.SHA256Hex(raw)
}
