-- +goose Up
-- 000038_plan_credit_packages (up)
--
-- Paid "plans" are modeled as credit packages: a user pays price_usd and, after
-- the payment settles, receives price_usd * (1 + bonus_percent/100) in wallet
-- credit. Normal pay-as-you-go billing then handles usage, auto-fallback, and
-- premium access — no separate plan-coverage code path.
--
-- Profit rule: credit is retail value; real provider cost = credit / margin
-- (margin_multiplier = 1.30). Profit% = 1 - (1 + bonus/100)/1.30. So break-even
-- is a 30% bonus, and a 4% bonus preserves ~20% profit. These packages use 4%
-- (the chosen 20%-profit floor). Names are distinct from the existing top-up
-- ladder (which already has a $100 'Pro') to avoid confusion.
INSERT INTO credit_packages (name, price_usd, bonus_percent, sort_order, status)
SELECT v.name, v.price, v.bonus, v.sort, 'active'
  FROM (VALUES
	('Plan Pro', 8::numeric,  4::numeric, 6),   -- pay $8  -> $8.32 credit,  ~20% profit
	('Plan Max', 25::numeric, 4::numeric, 7)    -- pay $25 -> $26.00 credit, ~20% profit
  ) AS v(name, price, bonus, sort)
 WHERE NOT EXISTS (SELECT 1 FROM credit_packages c WHERE c.name = v.name);

-- Fix a pre-existing money leak, name-independently: any bonus >= 30% is sold at
-- a loss (see rule above). Cap every package at 20% so none can ever lose money
-- (>=7.7% profit floor) while preserving the "bigger buy, bigger bonus" ladder.
UPDATE credit_packages SET bonus_percent = 20 WHERE bonus_percent > 20;

-- +goose Down
-- 000038_plan_credit_packages (down)
-- Note: the bonus cap is not reversible per-package (prior values aren't stored);
-- only the seeded plan packages are removed on rollback.
DELETE FROM credit_packages WHERE name IN ('Plan Pro', 'Plan Max');
