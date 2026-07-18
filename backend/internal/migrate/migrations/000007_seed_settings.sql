-- +goose Up
-- 000007_seed_settings (up)
-- Baseline configurable settings. The USD->credit conversion rate lives here so
-- administrators can change it without a code change or migration.

INSERT INTO platform_settings (key, value, description) VALUES
    ('usd_to_credit_rate', '1'::jsonb,
     'Credits awarded per 1 USD. 1 USD = 1 Credit by default.'),
    ('default_currency', '"USD"'::jsonb,
     'Default fiat currency for payments.'),
    ('min_topup_usd', '5'::jsonb,
     'Minimum top-up amount in USD.')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- 000007_seed_settings (down)
DELETE FROM platform_settings
 WHERE key IN ('usd_to_credit_rate', 'default_currency', 'min_topup_usd');

