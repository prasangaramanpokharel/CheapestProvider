-- +goose Up
-- Persist the provider's hosted checkout URL so a pending payment can be
-- resumed after the creation response is gone (the URL is not reconstructable).
ALTER TABLE payments ADD COLUMN IF NOT EXISTS payment_url text;

-- +goose Down
ALTER TABLE payments DROP COLUMN IF EXISTS payment_url;
