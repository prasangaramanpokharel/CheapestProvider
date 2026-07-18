-- +goose Up
-- Redeem codes may also grant a plan (membership) on claim; credit-only cards
-- keep plan_id NULL, plan-only cards may carry zero credit.
ALTER TABLE redeem_codes ADD COLUMN IF NOT EXISTS plan_id uuid NULL REFERENCES plans(id) ON DELETE SET NULL;
ALTER TABLE redeem_codes DROP CONSTRAINT IF EXISTS redeem_codes_credit_check;
ALTER TABLE redeem_codes ADD CONSTRAINT redeem_codes_credit_check CHECK (credit >= 0);

-- +goose Down
ALTER TABLE redeem_codes DROP CONSTRAINT IF EXISTS redeem_codes_credit_check;
ALTER TABLE redeem_codes ADD CONSTRAINT redeem_codes_credit_check CHECK (credit > 0);
ALTER TABLE redeem_codes DROP COLUMN IF EXISTS plan_id;

