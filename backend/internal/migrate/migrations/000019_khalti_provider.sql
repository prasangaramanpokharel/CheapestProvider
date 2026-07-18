-- +goose Up
-- 000019_khalti_provider (up)
-- Register Khalti as a payment provider (wallet/NPR; adapter in internal/payment/khalti).
INSERT INTO payment_providers (slug, display_name, enabled, configuration) VALUES
    ('khalti', 'Khalti', true, '{"kind":"wallet"}'::jsonb)
ON CONFLICT (slug) DO NOTHING;

-- +goose Down
-- 000019_khalti_provider (down)
DELETE FROM payment_providers WHERE slug = 'khalti';

