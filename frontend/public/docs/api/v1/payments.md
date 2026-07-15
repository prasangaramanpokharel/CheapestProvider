# Payments (credit top-ups)

Buy credits with crypto via **OxaPay**. Purchase endpoints are JWT-authenticated; the webhook is
public and HMAC-verified. See `.skills/oxapay/skill.md` for provider details.

## POST /api/v1/payments
Create a pending payment and get a hosted payment URL.
**Body:** `{ "amount": 10 }` (USD)
**201 →**
```json
{ "id":"uuid","user_id":"uuid","provider":"oxapay","external_payment_id":"<track_id>",
  "amount":10,"currency":"USD","credits_awarded":10,"status":"pending",
  "payment_url":"https://pay.oxapay.com/…","created_at":"…" }
```
Send the user to `payment_url`. `credits_awarded = amount × usd_to_credit_rate`.
**Errors:** `400 bad_request` (amount ≤ 0), `503 payments_unavailable` (no provider configured),
`502 provider_error`.

## GET /api/v1/payments
**200 →** `{ "data": [ Payment, … ], "limit":50, "offset":0 }`.

## GET /api/v1/payments/{id}
**200 →** `Payment` (owned by caller). Status: `pending → completed` (or `failed`/`cancelled`).

## POST /api/v1/payments/webhook  (public, HMAC)
OxaPay IPN. Verified via header `HMAC = HMAC_SHA512(rawBody, OXAPAY_API_KEY)`.
On `status:"Paid"`, the payment is marked `completed` and the wallet is **credited once**
(idempotent via a unique payment-event key). Always returns **`200 "OK"`** on success so OxaPay
stops retrying; **401 invalid_signature** on HMAC mismatch.
Payload: `{ "track_id","order_id":"<payment id>","status":"Paid","type":"invoice","amount","currency" }`.
