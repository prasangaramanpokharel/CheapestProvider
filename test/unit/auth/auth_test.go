// Package unit holds fast, dependency-free unit tests (no DB, no network).
package auth

import (
	"testing"
	"time"

	"github.com/prasanga/ai-gateway/internal/auth"
)

func TestPasswordHashAndCheck(t *testing.T) {
	hash, err := auth.HashPassword("s3cret-password")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if hash == "s3cret-password" {
		t.Fatal("password stored in plaintext")
	}
	if !auth.CheckPassword(hash, "s3cret-password") {
		t.Fatal("correct password rejected")
	}
	if auth.CheckPassword(hash, "wrong") {
		t.Fatal("wrong password accepted")
	}
}

func TestJWTIssueAndParse(t *testing.T) {
	tm := auth.NewTokenManager("test-secret", time.Hour, 24*time.Hour)
	token, exp, err := tm.IssueAccess("user-123")
	if err != nil {
		t.Fatalf("issue: %v", err)
	}
	if !exp.After(time.Now()) {
		t.Fatal("expiry not in the future")
	}
	got, err := tm.ParseAccess(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got != "user-123" {
		t.Fatalf("subject = %q, want user-123", got)
	}
}

func TestJWTWrongSecretRejected(t *testing.T) {
	tm := auth.NewTokenManager("secret-a", time.Hour, time.Hour)
	token, _, _ := tm.IssueAccess("u1")
	other := auth.NewTokenManager("secret-b", time.Hour, time.Hour)
	if _, err := other.ParseAccess(token); err == nil {
		t.Fatal("token validated under wrong secret")
	}
}

func TestJWTExpiredRejected(t *testing.T) {
	tm := auth.NewTokenManager("secret", -time.Minute, time.Hour) // already expired
	token, _, _ := tm.IssueAccess("u1")
	if _, err := tm.ParseAccess(token); err == nil {
		t.Fatal("expired token accepted")
	}
}

func TestGenerateAPIKey(t *testing.T) {
	k, err := auth.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(k.Full) < len(auth.APIKeyPrefix)+16 {
		t.Fatalf("key too short: %q", k.Full)
	}
	if k.Prefix == "" || len(k.Prefix) > len(k.Full) {
		t.Fatalf("bad prefix: %q", k.Prefix)
	}
	if auth.HashAPIKey(k.Full) != k.Hash {
		t.Fatal("hash does not match key")
	}

	k2, _ := auth.GenerateAPIKey()
	if k2.Full == k.Full {
		t.Fatal("two generated keys collided")
	}
}

func TestRefreshTokenHashDeterministic(t *testing.T) {
	raw, hash, err := auth.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if auth.HashToken(raw) != hash {
		t.Fatal("refresh token hash not reproducible")
	}
}
