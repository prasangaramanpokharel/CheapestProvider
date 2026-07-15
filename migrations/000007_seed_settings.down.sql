-- 000007_seed_settings (down)
DELETE FROM platform_settings
 WHERE key IN ('usd_to_credit_rate', 'default_currency', 'min_topup_usd');
