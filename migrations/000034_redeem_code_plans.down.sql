ALTER TABLE redeem_codes DROP CONSTRAINT IF EXISTS redeem_codes_credit_check;
ALTER TABLE redeem_codes ADD CONSTRAINT redeem_codes_credit_check CHECK (credit > 0);
ALTER TABLE redeem_codes DROP COLUMN IF EXISTS plan_id;
