package upstash

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidSignature means the callback's Upstash-Signature could not be
// verified against either signing key, or its body hash did not match.
var ErrInvalidSignature = errors.New("upstash: invalid signature")

// Verifier authenticates QStash callbacks. QStash signs each delivery with an
// HS256 JWT (Upstash-Signature header) whose "body" claim is the base64url
// SHA-256 of the delivered body; checking it prevents replaying a signature
// against a different body. Two keys are accepted to allow key rotation.
type Verifier struct {
	current string
	next    string
}

// NewVerifier builds a Verifier from the current and next signing keys.
func NewVerifier(current, next string) *Verifier {
	return &Verifier{current: current, next: next}
}

// Verify checks the JWT signature against both keys and that body matches the
// signed hash. Returns ErrInvalidSignature on any mismatch.
func (v *Verifier) Verify(token string, body []byte) error {
	claims, err := v.parse(token, v.current)
	if err != nil && v.next != "" {
		claims, err = v.parse(token, v.next)
	}
	if err != nil {
		return ErrInvalidSignature
	}
	sum := sha256.Sum256(body)
	want := base64.URLEncoding.EncodeToString(sum[:])
	if claims.Body != want {
		return ErrInvalidSignature
	}
	return nil
}

type sigClaims struct {
	Body string `json:"body"`
	jwt.RegisteredClaims
}

func (v *Verifier) parse(token, key string) (*sigClaims, error) {
	claims := &sigClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(key), nil
	}, jwt.WithIssuer("Upstash"))
	if err != nil || !parsed.Valid {
		return nil, ErrInvalidSignature
	}
	return claims, nil
}
