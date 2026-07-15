# Skill: Auth (`internal/auth`)

Two credential systems: **JWT** for the dashboard, **API keys** for the data plane.

## Files
- `password.go` — `HashPassword` / `CheckPassword` (bcrypt, DefaultCost).
- `jwt.go` — `TokenManager`: `IssueAccess(userID)` (HS256), `ParseAccess`, `GenerateRefreshToken` (random + `HashToken` sha256), `RefreshTTL`.
- `apikey.go` — `GenerateAPIKey()` → `{Full, Prefix, Hash}`; `HashAPIKey(full)` sha256. Prefix `sk-gw-`.

## Rules
- Store only **hashes**: `password_hash` (bcrypt), `key_hash` (sha256), `token_hash` (sha256). Never persist plaintext.
- API key plaintext returned to the user **exactly once** (on create/rotate) via `models.APIKey.Plain`.
- Access token: short TTL (1h). Refresh: long (30d), revocable, **rotated** on use (old one revoked).
- Login/errors are uniform (`invalid_credentials`) — never leak which field failed.

## Flow
register → user+wallet → issue access+refresh. login → verify bcrypt → issue. refresh → validate hash in `refresh_tokens` (not revoked, not expired) → rotate. `x-api-key` → `HashAPIKey` → `store.AuthenticateAPIKey` (checks revoked/expired/active).

## Middleware
`middleware.RequireJWT(tm)` sets user id in ctx (`middleware.UserID(ctx)`). `middleware.RequireAPIKey(store)` same.

## Related
[[api]] [[security]] [[database]] [[middleware-notes]] [[testing]]
