package upstash

import (
	"crypto/sha256"
	"encoding/base64"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func sign(t *testing.T, key string, body []byte, iss string) string {
	t.Helper()
	sum := sha256.Sum256(body)
	claims := sigClaims{
		Body:             base64.URLEncoding.EncodeToString(sum[:]),
		RegisteredClaims: jwt.RegisteredClaims{Issuer: iss},
	}
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	return tok
}

func TestVerify(t *testing.T) {
	body := []byte(`{"to":"a@b.com","subject":"hi","html":"<p>x</p>"}`)
	v := NewVerifier("current-key", "next-key")

	// Valid token signed with the current key.
	if err := v.Verify(sign(t, "current-key", body, "Upstash"), body); err != nil {
		t.Fatalf("current key should verify: %v", err)
	}
	// Rotation: token signed with the next key still verifies.
	if err := v.Verify(sign(t, "next-key", body, "Upstash"), body); err != nil {
		t.Fatalf("next key should verify: %v", err)
	}
	// Wrong signing key is rejected.
	if err := v.Verify(sign(t, "attacker-key", body, "Upstash"), body); err == nil {
		t.Fatal("wrong key must fail")
	}
	// Wrong issuer is rejected.
	if err := v.Verify(sign(t, "current-key", body, "Evil"), body); err == nil {
		t.Fatal("wrong issuer must fail")
	}
	// A valid signature replayed against a different body is rejected.
	if err := v.Verify(sign(t, "current-key", body, "Upstash"), []byte("tampered")); err == nil {
		t.Fatal("body mismatch must fail")
	}
	// Garbage token is rejected.
	if err := v.Verify("not-a-jwt", body); err == nil {
		t.Fatal("garbage token must fail")
	}
}
