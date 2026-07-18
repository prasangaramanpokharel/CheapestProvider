-- +goose Up
-- 000010_margin (up)
-- Global markup multiplier: users are charged provider cost × this value.
-- Revenue = customer payment − provider cost. Admin-editable, never hardcoded.
-- 1.30 = 30% markup. Exchange rate (usd_to_credit_rate) stays 1:1 — margin is
-- applied to usage price only.
INSERT INTO platform_settings (key, value, description) VALUES
    ('margin_multiplier', '1.3'::jsonb,
     'Markup applied to provider cost when charging users. 1.0 = at cost (no profit).')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- 000010_margin (down)
DELETE FROM platform_settings WHERE key = 'margin_multiplier';

