# AI Gateway API — v1

Base URL: `/api/v1` · JSON in/out · Anthropic-compatible messages surface.

## Authentication
| Credential | Header | Used by |
|---|---|---|
| **JWT access token** | `Authorization: Bearer <token>` | Dashboard endpoints (auth, user, wallet, usage, dashboard, payments, support, admin) |
| **API key** | `x-api-key: sk-gw-…` | `POST /messages` (the data plane) |
| **Admin role** | JWT + the `admin` role | `/admin/*` |

Get a JWT from `POST /auth/register` or `POST /auth/login`. Create an API key at `POST /api-keys`.

## Error envelope
Every error returns:
```json
{ "error": { "code": "insufficient_funds", "message": "Your credit balance is too low to complete this request. Please top up your account to continue." } }
```
Common codes: `bad_request` (400), `unauthorized` (401), `forbidden` (403), `not_found` (404),
`insufficient_funds` (402), `email_taken`/`conflict` (409), `provider_error` (502),
`not_implemented` (501), `internal_error` (500).

## Resources
- [auth.md](auth.md) — register, login, refresh, logout, me, profile
- [api-keys.md](api-keys.md) — create/rotate/enable/disable keys
- [messages.md](messages.md) — the AI data plane (Anthropic Messages)
- [wallet.md](wallet.md) — balance + ledger
- [usage.md](usage.md) — usage summary
- [dashboard.md](dashboard.md) — home overview
- [payments.md](payments.md) — OxaPay credit top-ups + webhook
- [referrals.md](referrals.md) — Refer & Earn (both sides on first top-up)
- [support.md](support.md) — tickets
- [admin.md](admin.md) — enterprise control plane
- [health.md](health.md) — health/ready/live/metrics

Postman collection with every endpoint: [`docs/postman/collection.json`](../../postman/collection.json).

System map (folder layout, request flow, skills index): [`docs/README.md`](../../README.md).

## Money model
1 credit = 1 USD (configurable). Usage is charged `provider_cost × margin_multiplier`;
the spread is platform revenue. Credits are bought via [payments](payments.md) and can be
granted by [admins](admin.md). Plans do not sell credit — they gate which models a caller
may reach and cap rolling spend. No `plan_models` rows means unrestricted; a request for a
model outside the plan is transparently downgraded rather than rejected.
