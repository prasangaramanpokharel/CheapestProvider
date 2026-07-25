// Package auth provides password hashing, JWTs, and API-key credentials.
package auth

import "golang.org/x/crypto/bcrypt"

// bcryptCost is above bcrypt.DefaultCost (10) to harden against offline cracking.
// The cost is embedded in each hash, so older hashes keep verifying.
const bcryptCost = 12

// HashPassword returns a bcrypt hash of the plaintext password.
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// CheckPassword reports whether password matches the stored bcrypt hash.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
