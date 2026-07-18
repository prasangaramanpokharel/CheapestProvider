-- +goose Up
-- 000015_referrals (up)
-- Refer & Earn. Each user has an invite code; a referred friend's first top-up
-- releases a configurable bonus to BOTH sides. 3NF, minimal.

ALTER TABLE users ADD COLUMN referral_code text UNIQUE;

-- Backfill existing users with a code.
UPDATE users
   SET referral_code = 'FRE-' || left(replace(gen_random_uuid()::text, '-', ''), 8)
 WHERE referral_code IS NULL;

CREATE TABLE referrals (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    referrer_user_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    referred_user_id  uuid NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    status            text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'rewarded')),
    reward_credits    numeric(20,8),
    rewarded_at       timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    CHECK (referrer_user_id <> referred_user_id)
);

CREATE INDEX idx_referrals_referrer ON referrals(referrer_user_id, created_at DESC);

-- Bonus credited to each side on the referred friend's first top-up (admin-editable).
INSERT INTO platform_settings (key, value, description) VALUES
    ('referral_reward_credits', '5'::jsonb,
     'Credits awarded to each side (referrer + friend) on the friend''s first top-up.')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- 000015_referrals (down)
DELETE FROM platform_settings WHERE key = 'referral_reward_credits';
DROP TABLE IF EXISTS referrals;
ALTER TABLE users DROP COLUMN IF EXISTS referral_code;

