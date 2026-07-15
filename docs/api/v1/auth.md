# Auth

Email + password → JWT (access + refresh). Access tokens are short-lived (1h); refresh tokens
(30d) are revocable and rotated on use.

## POST /api/v1/auth/register
Public. Creates a user + wallet and returns tokens.
**Body:** `{ "email": string, "password": string(≥8), "name"?: string }`
**201 →**
```json
{
  "user": { "id":"uuid","email":"user@x.com","name":"Jane","status":"active",
            "created_at":"…","updated_at":"…" },
  "access_token": "eyJ…",
  "refresh_token": "…",
  "expires_at": "2026-07-14T13:00:00Z"
}
```
**Errors:** `400 bad_request` (missing email / password < 8), `409 email_taken`.

## POST /api/v1/auth/login
Public. **Body:** `{ "email", "password" }` → same `tokenResponse` as register (**200**).
**Errors:** `401 invalid_credentials` (uniform — never reveals which field failed).

## POST /api/v1/auth/refresh
Public. **Body:** `{ "refresh_token": string }`. Rotates: the presented token is revoked and a
fresh pair is issued. **200 →** `tokenResponse`. **Errors:** `401 invalid_token` (expired/revoked).

## POST /api/v1/auth/logout
Public. **Body:** `{ "refresh_token": string }` → **200** `{ "status":"logged_out" }` (revokes it).

## GET /api/v1/auth/me
JWT. Returns the current user **including roles**:
```json
{ "id":"…","email":"…","name":"…","status":"active","roles":["admin"],
  "created_at":"…","updated_at":"…" }
```

## PATCH /api/v1/auth/profile · GET/PATCH/DELETE /api/v1/user
JWT. `PATCH` body `{ "name": string }` → updated user (**200**). `DELETE` soft-deletes the
account (**200** `{ "status":"deleted" }`). `/user` mirrors `/auth/profile` + `/auth/account`.

## Stubbed (501)
`POST /auth/forgot-password`, `/auth/reset-password`, `/auth/verify-email`,
`/auth/resend-verification` — registered, return `501 not_implemented`.
