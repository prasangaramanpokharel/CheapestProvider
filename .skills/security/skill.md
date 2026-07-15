# Skill: Security

Secure by default: deny unless explicitly allowed.

## Credentials & secrets
- Store only hashes: bcrypt password, sha256 api-key/refresh-token. Never log or return plaintext (except api-key once on create). See [[auth]].
- Secrets from env only (`.env` is git-ignored); never commit. Rotate anything pasted in chat (Neon password, provider keys) — tracked in memory.
- `models.User.PasswordHash` has `json:"-"` — verify new sensitive fields never serialize.

## Input handling
- Always parameterize SQL (`$1`) — never string-concatenate. Test probe: `fixtures.SQLInjectionEmail`.
- Decode with `httpx.Decode` (rejects unknown fields). Reject oversized bodies / wrong content-type at the edge (TODO: body-size limit middleware).
- Uniform auth errors — don't reveal which field failed.

## AuthZ
- Dashboard endpoints require JWT (`RequireJWT`); data plane requires `x-api-key` (`RequireAPIKey`).
- Store methods are scoped by `user_id` (e.g. `GetAPIKey(userID,id)`) so users can't touch others' resources — keep this on every new query.
- Admin endpoints (`/admin/*`) are stubbed; must enforce an admin role before implementing.

## TODO (tracked)
Rate limiting, request-size limits, per-key permissions enforcement, audit logging.

## Testing
Cover expired/invalid tokens, missing headers, permission failures, injection, malformed JSON. See [[testing]].

## Related
[[auth]] [[api]] [[database]] [[postgres]]
