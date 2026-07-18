-- +goose Up
-- 000013_oxapay_provider (up)
-- Register OxaPay as a payment provider (adding a provider = a row + adapter).
INSERT INTO payment_providers (slug, display_name, enabled, configuration) VALUES
    ('oxapay', 'OxaPay', true, '{"kind":"crypto"}'::jsonb)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
-- 000013_oxapay_provider (down)
DELETE FROM payment_providers WHERE slug = 'oxapay';

