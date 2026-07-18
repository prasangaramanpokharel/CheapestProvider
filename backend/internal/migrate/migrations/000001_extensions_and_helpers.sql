-- +goose Up
-- 000001_extensions_and_helpers (up)
-- Foundational helpers + configurable platform settings.
--
-- PostgreSQL 18 provides uuidv7() and gen_random_uuid() natively, so no
-- extensions are required for UUID primary keys. uuidv7() is used everywhere
-- for time-ordered keys with good B-tree index locality under high write load.

-- Auto-maintain updated_at on mutable tables.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Enforce append-only (immutable) tables such as the wallet ledger.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION prevent_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'table % is append-only: % is not permitted', TG_TABLE_NAME, TG_OP;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Configurable, code-free platform settings (e.g. USD->credit conversion rate).
CREATE TABLE platform_settings (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    key         text NOT NULL UNIQUE,
    value       jsonb NOT NULL,
    description text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_platform_settings_updated_at
    BEFORE UPDATE ON platform_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
-- 000001_extensions_and_helpers (down)
DROP TABLE IF EXISTS platform_settings;
DROP FUNCTION IF EXISTS prevent_mutation();
DROP FUNCTION IF EXISTS set_updated_at();

