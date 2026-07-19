-- +goose Up
-- Unpaid invoices (OxaPay ~60 min lifetime) must not sit 'pending' forever; a
-- sweeper flips them to 'expired' so the billing history reads truthfully.
-- The value must be committed before any statement can use it (Postgres rule),
-- so the backfill + index live in the next migration.
ALTER TYPE payment_status ADD VALUE IF NOT EXISTS 'expired';

-- +goose Down
-- Enum values cannot be dropped in Postgres; the rollback that reverts data
-- lives in the paired migration. This is a no-op.
SELECT 1;
