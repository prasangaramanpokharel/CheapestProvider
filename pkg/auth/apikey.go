package auth

import "github.com/prasanga/ai-gateway/pkg/crypto"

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
	token, err := crypto.RandomHex(32)
	if err != nil {
		return GeneratedKey{}, err
	}
	full := APIKeyPrefix + token
	prefix := full
	if len(full) > prefixDisplayLen {
		prefix = full[:prefixDisplayLen]
	}
	return GeneratedKey{Full: full, Prefix: prefix, Hash: HashAPIKey(full)}, nil
}

// HashAPIKey returns the hex SHA-256 of a full API key. Lookups compare hashes,
// so the plaintext key is never stored.
func HashAPIKey(full string) string {
	return crypto.SHA256Hex(full)
}
