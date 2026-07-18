# Skill: Neon Auth (Managed Better Auth)

Credentials live in Neon's Managed Better Auth; the gateway stays the source of
truth for users, wallets, keys, and roles. Neon issues a short-lived EdDSA JWT;
the gateway verifies it against the project JWKS and swaps it for its own tokens.

## Flow
1. Frontend authenticates against Neon via `@neondatabase/auth` (`authClient.signUp.email()` / `signIn.email()`), proxied through `app/api/auth/[...path]/route.ts`.
2. Frontend mints a Neon JWT: `authClient.$fetch("/token")` (~15 min TTL, EdDSA/Ed25519, `iss`/`aud` = auth host).
3. Frontend POSTs it to `POST /api/v1/auth/neon` → gateway verifies (JWKS, issuer, expiry, banned) and returns the normal `tokenResponse`. First sign-in creates the local user + wallet (random bcrypt password, so password login stays uniformly rejected for Neon-born accounts) and records the referral code if given.
4. Everything after (JWT plane, refresh, API keys) is unchanged.

## Pieces
- `pkg/auth/neon.go` — `NeonVerifier` (JWKS cache; refetch once on unknown kid, ≥1 min apart; uses `retry.NewClient`). Built in `cmd/gateway/main.go` from `NEON_AUTH_BASE_URL`; empty env = endpoint answers 501.
- `internal/api/v1/auth/neon.go` — `NeonExchange` handler; route in auth/store.go (public plane).
- `frontend/lib/auth/{server,client}.ts` + `app/api/auth/[...path]/route.ts` — SDK per Neon's Next.js quickstart. Env: `NEON_AUTH_BASE_URL`, `NEON_AUTH_COOKIE_SECRET` in `frontend/.env.local` (gitignored).
- `frontend/services/auth/neon.ts` — `neonSignUp`/`neonSignIn` (Neon → exchange) and `neonSignOut`.
- Login/signup forms try Neon first and fall back to the legacy gateway password endpoints, so pre-Neon accounts keep working.

## Rules
- Never trust Neon claims without full verification: EdDSA only, issuer pinned, `exp` required, `banned` rejected.
- Local user linkage is **by email** (lowercased). Neon owns the password; don't write Neon passwords into `users.password_hash`.
- Auth URL is per-branch — a new Neon branch means a new `NEON_AUTH_BASE_URL`.
- Tests: `test/unit/auth/neon_test.go` signs tokens with a local Ed25519 key against an httptest JWKS; use `helpers.WithNeon(v)`.

## Related
[[auth]] [[api]] [[security]] [[postgres]] [[shared-pkg]]
