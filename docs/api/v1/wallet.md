# Wallet

Credit balance backed by an immutable ledger. JWT-authenticated.

## GET /api/v1/wallet
**200 →**
```json
{ "id":"uuid","user_id":"uuid","balance":49.74,
  "lifetime_earned":50,"lifetime_spent":0.26,"created_at":"…","updated_at":"…" }
```

## GET /api/v1/wallet/balance
**200 →** `{ "balance": 49.74 }`

## GET /api/v1/wallet/transactions
Ledger entries, newest first. **Query:** `limit` (≤200, default 50), `offset`.
**200 →**
```json
{ "data": [
    { "id":"uuid","wallet_id":"uuid","transaction_type":"usage",
      "amount":-0.26,"balance_after":49.74,"reference_type":"usage",
      "description":"AI request: gpt-4o-mini","created_at":"…" }
  ], "limit":50, "offset":0 }
```
`amount` is signed (+credit / −debit). Transaction types: `deposit`, `usage`, `refund`,
`promotion`, `adjustment`, `admin_credit`, `admin_debit`, `subscription`, `referral_bonus`,
`purchase`. Ledger rows are never modified or deleted.
