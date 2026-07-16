-- 000019_khalti_provider (up)
-- Register Khalti as a payment provider (wallet/NPR; adapter in internal/payment/khalti).
INSERT INTO payment_providers (slug, display_name, enabled, configuration) VALUES
    ('khalti', 'Khalti', true, '{"kind":"wallet"}'::jsonb)
ON CONFLICT (slug) DO NOTHING;
