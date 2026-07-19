-- +goose Up
-- 000040_plan_purchase (up)
--
-- Make paid plans purchasable and stop them leaking into the generic top-up grid.
--
-- 1. Remove the "Plan Pro" / "Plan Max" rows that 000038 put into credit_packages.
--    credit_packages feeds the Add-Credits grid (generic top-ups); plans belong on
--    the Plans page, not there. This reverts only that half of 000038 (the profit
--    cap on other packages stays).
DELETE FROM credit_packages WHERE name IN ('Plan Pro', 'Plan Max');

-- 2. A plan purchase credits the wallet (price + bonus) exactly like a credit
--    package. Store the bonus on the plan so the same retail math applies: profit%
--    = 1 - (1 + bonus/100)/margin. At margin 1.30 a 4% bonus keeps ~20% profit.
ALTER TABLE plans ADD COLUMN IF NOT EXISTS bonus_percent numeric(6,2) NOT NULL DEFAULT 0
	CHECK (bonus_percent >= 0);
UPDATE plans SET bonus_percent = 4 WHERE name IN ('pro', 'max');

-- 3. Link a payment to the plan it buys. When such a payment settles, the same
--    transaction that credits the wallet also enrolls the plan (see SettlePayment),
--    so premium access unlocks only after money actually arrives. NULL = a plain
--    credit top-up (no enrollment).
ALTER TABLE payments ADD COLUMN IF NOT EXISTS plan_id uuid NULL REFERENCES plans(id) ON DELETE SET NULL;

-- +goose Down
-- 000040_plan_purchase (down)
ALTER TABLE payments DROP COLUMN IF EXISTS plan_id;
ALTER TABLE plans DROP COLUMN IF EXISTS bonus_percent;
INSERT INTO credit_packages (name, price_usd, bonus_percent, sort_order, status)
SELECT v.name, v.price, v.bonus, v.sort, 'active'
  FROM (VALUES
	('Plan Pro', 8::numeric,  4::numeric, 6),
	('Plan Max', 25::numeric, 4::numeric, 7)
  ) AS v(name, price, bonus, sort)
 WHERE NOT EXISTS (SELECT 1 FROM credit_packages c WHERE c.name = v.name);
