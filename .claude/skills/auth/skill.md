# Skill: Auth (`pkg/auth`)

Two credential systems: **JWT** for the dashboard, **API keys** for the data plane.
Generic and reusable — lives in `pkg/`, imports `pkg/crypto` for hashing/random,
never imports `internal/`.

## Files
- `password.go` — `HashPassword` / `CheckPassword` (bcrypt, DefaultCost).
- `jwt.go` — `TokenManager`: `IssueAccess(userID)` (HS256), `ParseAccess`, `GenerateRefreshToken` (`crypto.RandomURLToken` + `HashToken` → `crypto.SHA256Hex`), `RefreshTTL`.
- `apikey.go` — `GenerateAPIKey()` → `{Full, Prefix, Hash}` (`crypto.RandomHex`); `HashAPIKey(full)` → `crypto.SHA256Hex`. Prefix `sk-gw-`.
- `neon.go` — `NeonVerifier` (Managed Better Auth JWKS); uses `retry.NewClient`. See [[neon-auth]].

## Rules
- Store only **hashes**: `password_hash` (bcrypt), `key_hash` (sha256), `token_hash` (sha256). Never persist plaintext.
- API key plaintext returned to the user **exactly once** (on create/rotate) via `models.APIKey.Plain`.
- Access token: short TTL (1h). Refresh: long (30d), revocable, **rotated** on use (old one revoked).
- Login/errors are uniform (`invalid_credentials`) — never leak which field failed.
- All hashing/random goes through `pkg/crypto` — never import `crypto/sha256`/`crypto/rand` directly here.

## Flow
register → user+wallet → issue access+refresh. login → verify bcrypt → issue. refresh → validate hash in `refresh_tokens` (not revoked, not expired) → rotate. `x-api-key` → `HashAPIKey` → `store.AuthenticateAPIKey` (checks revoked/expired/active).

## Middleware
`middleware.RequireJWT(tm)` sets user id in ctx (`middleware.UserID(ctx)`). `middleware.RequireAPIKey(store)` same.

## Related
[[api]] [[security]] [[database]] [[neon-auth]] [[testing]] [[shared-pkg]]
