# Skill: Billing & ledger

Ledger-based accounting. Balances are a cached projection of an immutable transaction log.

## Tables (see [[database]], [[migrations]])
- `wallets` — one per user; `balance`, `lifetime_earned`, `lifetime_spent`. CHECK `balance >= 0`.
- `wallet_transactions` — **immutable** ledger (UPDATE/DELETE blocked by trigger). Signed `amount` (+credit/−debit), `balance_after` snapshot, polymorphic `reference_type`/`reference_id`, 10 enum types.
- `usage_logs` — one per AI request; `total_tokens` is GENERATED; links `wallet_transaction_id`.
- `payments`, `payment_events` (idempotent), `payment_providers`, `model_pricing`.

## Rules
- **Never** mutate a wallet outside `store.DebitWallet` (locks row `FOR UPDATE`, checks funds, writes balance + ledger atomically). Insufficient → `store.ErrInsufficientFunds` → HTTP 402.
- **Never** UPDATE/DELETE ledger rows (DB trigger enforces; to clean test data disable `trg_wallet_tx_immutable`).
- Currency = credits; `1 USD = 1 credit` but rate is configurable in `platform_settings` (key `usd_to_credit_rate`) — never hardcode.
- Pricing is time-versioned (`model_pricing.effective_from/to`, one active row per model). Costs = credits per 1,000,000 tokens.
- Cost calc (in `/messages`): `prompt/1e6*input + completion/1e6*output`. Charge **only after** a successful/partial provider response.

## Money in Go
Go layer uses `float64`; authoritative math (debit) happens in SQL `numeric`. Pricing precision `numeric(20,10)`, balances `numeric(20,8)`.

## Related
[[database]] [[api]] [[provider]] [[testing]]
