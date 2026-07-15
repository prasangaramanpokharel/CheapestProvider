-- 000015_referrals (down)
DELETE FROM platform_settings WHERE key = 'referral_reward_credits';
DROP TABLE IF EXISTS referrals;
ALTER TABLE users DROP COLUMN IF EXISTS referral_code;
