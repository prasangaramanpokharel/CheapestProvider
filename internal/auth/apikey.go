package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
)

// APIKeyPrefix is the human-visible prefix for gateway API keys.
const APIKeyPrefix = "sk-gw-"

// prefixDisplayLen is how many leading characters of the full key are stored
// (unhashed) for display in the dashboard, e.g. "sk-gw-a1b2c3".
const prefixDisplayLen = 12

// GeneratedKey is the result of minting a new API key.
type GeneratedKey struct {
	Full   string // full secret, shown to the user exactly once
	Prefix string // leading chars, safe to store/display
	Hash   string // SHA-256 hex of Full, stored for verification
}

// GenerateAPIKey mints a new random API key.
func GenerateAPIKey() (GeneratedKey, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return GeneratedKey{}, err
	}
	full := APIKeyPrefix + hex.EncodeToString(b)
	prefix := full
	if len(full) > prefixDisplayLen {
		prefix = full[:prefixDisplayLen]
	}
	return GeneratedKey{Full: full, Prefix: prefix, Hash: HashAPIKey(full)}, nil
}

// HashAPIKey returns the hex SHA-256 of a full API key. Lookups compare hashes,
// so the plaintext key is never stored.
func HashAPIKey(full string) string {
	sum := sha256.Sum256([]byte(full))
	return hex.EncodeToString(sum[:])
}
