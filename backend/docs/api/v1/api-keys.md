# API Keys

Gateway credentials for the `/messages` data plane. JWT-authenticated. The plaintext secret is
returned **once** on create/rotate — store it; only its hash is kept.

## POST /api/v1/api-keys
**Body:** `{ "name"?: string, "type"?: "personal"|"project"|"temporary"|"read_only"|"admin" }`
**201 →**
```json
{ "id":"uuid","user_id":"uuid","name":"prod","key_prefix":"sk-gw-a1b2c3",
  "type":"personal","created_at":"…","updated_at":"…","plain":"sk-gw-<secret>" }
```
`plain` appears only here.

## GET /api/v1/api-keys
**200 →** `{ "data": [ APIKey, … ] }` (no `plain`).

## GET /api/v1/api-keys/{id}
**200 →** `APIKey`. **404** if not owned/found.

## PATCH /api/v1/api-keys/{id}
**Body:** `{ "name": string }` → **200** updated `APIKey`.

## DELETE /api/v1/api-keys/{id}
**200 →** `{ "status":"deleted" }`.

## POST /api/v1/api-keys/{id}/rotate
Generates a new secret (old one stops working). **200 →** `APIKey` with a fresh `plain`.

## POST /api/v1/api-keys/{id}/disable · /enable
Revoke / un-revoke. A disabled key is rejected (`401`) on `/messages`. **200 →** `APIKey`.
