# Skill: OxaPay (crypto payments)

Crypto payment gateway for buying credits. Docs: https://docs.oxapay.com/api-reference/payment

## Config
- `OXAPAY_API_KEY` (.env) — merchant API key. Sent as header `merchant_api_key` on API calls **and** used as the HMAC secret to verify webhooks.
- `PUBLIC_BASE_URL` — where the gateway is reachable, used to build `callback_url`/`return_url`.
- Code: `internal/payment/oxapay` (client), `internal/payment` (Provider interface). Base API URL `https://api.oxapay.com/v1`, injectable for tests.

## API (v1)
All requests: header `merchant_api_key: <key>` + `Content-Type: application/json`. Envelope: `{data, message, error, status, version}`.

**Create invoice** — `POST https://api.oxapay.com/v1/payment/invoice`
```json
// request
{ "amount": 10, "currency": "USD", "lifetime": 60,
  "callback_url": "<PUBLIC_BASE_URL>/api/v1/payments/webhook",
  "return_url": "<app>/payments/return", "order_id": "<our payment id>",
  "description": "Credit top-up", "email": "user@x.com" }
// response.data
{ "track_id": "abc123", "payment_url": "https://pay.oxapay.com/abc123", "expired_at": 1710000000, "date": 1709996400 }
```
- `amount` is in USD when `currency: "USD"`. `lifetime` minutes (15–2880, default 60).
- Send the user to `payment_url`. Store `track_id` as the payment's external id.

**Payment info** — `GET https://api.oxapay.com/v1/payment/{track_id}` → `data.status`, `data.amount`, `data.txs[]` (`tx_hash`, `amount`).

**Accepted currencies** — `GET .../v1/payment/accepted-currencies` → `data.list` (crypto symbols).

## Statuses (`data.status`)
`new` → `waiting` → `paying` → **`paid`** (fully paid ✅) / `manual_accept` (✅) / `underpaid` (partial) / `expired` / `refunding` / `refunded`.
**Only `paid`/`manual_accept` means funds received — credit the wallet then.**

## Webhook (IPN) — the money path
OxaPay `POST`s JSON to `callback_url`. You get `"Paying"` first, then `"Paid"`. **Must return HTTP 200 body `"OK"`** or OxaPay retries (up to 5×).

**Verify signature (mandatory):** header `HMAC` = `HMAC_SHA512(rawRequestBody, merchant_api_key)` (hex). Reject if mismatch. Hash the **raw** body bytes, not re-serialized JSON.

Payload (Paid): `{ "track_id", "status": "Paid", "type": "invoice", "amount", "currency", "order_id", "txs":[...] }`.

## Integration rules in this repo
- `POST /api/v1/payments` (JWT): create a pending `payments` row → OxaPay invoice → return `payment_url`. `order_id = payments.id`, `track_id → external_payment_id`.
- `POST /api/v1/payments/webhook` (public, HMAC-verified): idempotent via `payment_events` UNIQUE(payment_id, provider_event_id). On `Paid`, `SettlePayment` marks the payment `completed` and **credits the wallet once** (ledger type `deposit`). See [[billing]].
- Credits = `amount × usd_to_credit_rate` (from `platform_settings`; see [[billing]]). Never double-credit — guard on payment status + event uniqueness.
- Provider is pluggable behind `payment.Provider`; adding another gateway = implement the interface (see [[architecture]]).

## Related
[[billing]] [[api]] [[security]] [[database]] [[testing]]
