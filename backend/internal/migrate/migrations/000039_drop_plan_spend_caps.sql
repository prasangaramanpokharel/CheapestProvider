-- +goose Up
-- 000039_drop_plan_spend_caps (up)
--
-- Plans are now pure wallet-credit top-ups (see 000038): buying a plan credits
-- the wallet, and normal pay-as-you-go billing debits it. The wallet balance is
-- therefore the only real limit — when it hits zero the billing debit already
-- fails closed with 402 insufficient_funds.
--
-- The old per-window dollar caps (limit_5h_usd / limit_7d_usd) predate that model
-- and now actively break paid users: a caller with real balance is 429'd once
-- their rolling retail usage crosses a plan cap. OpenAI-compatible clients treat
-- 429 as retryable and retry-storm to death ("exceeded retry limit, last status:
-- 429"). Zeroing the caps disables the window check (limit <= 0 = unlimited in
-- CheckSpendLimitForPlan) for every plan, leaving the wallet as the single gate.
-- The cap columns and machinery stay in place so an admin can re-arm a per-window
-- throttle later without a schema change.
UPDATE plans SET limit_5h_usd = 0, limit_7d_usd = 0;

-- +goose Down
-- 000039_drop_plan_spend_caps (down)
-- Restore the historical seed caps (free / pro / max). Any admin-tuned values are
-- not preserved.
UPDATE plans SET limit_5h_usd = 0.50, limit_7d_usd = 2.00   WHERE name = 'free';
UPDATE plans SET limit_5h_usd = 8.00, limit_7d_usd = 50.00  WHERE name = 'pro';
UPDATE plans SET limit_5h_usd = 25.00, limit_7d_usd = 150.00 WHERE name = 'max';
