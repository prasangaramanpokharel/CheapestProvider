-- +goose Up
-- 000018_seed_usd_to_npr (up)
-- USD->NPR exchange rate so admins can set 1 USD = N NPR (e.g. 152) for Khalti
-- NPR pricing without a code change.

INSERT INTO platform_settings (key, value, description) VALUES
    ('usd_to_npr', '152'::jsonb,
     'Nepali rupees per 1 USD. Used to price NPR payments (e.g. Khalti).')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- 000018_seed_usd_to_npr (down)

DELETE FROM platform_settings WHERE key = 'usd_to_npr';

