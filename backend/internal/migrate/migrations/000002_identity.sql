-- +goose Up
-- 000002_identity (up)
-- Users and their API keys.

CREATE TABLE users (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    email             text NOT NULL UNIQUE,
    name              text,
    status            text NOT NULL DEFAULT 'active'
                          CHECK (status IN ('active', 'suspended', 'deleted')),
    email_verified_at timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Key kinds. New values are added with ALTER TYPE ... ADD VALUE (non-breaking).
CREATE TYPE api_key_type AS ENUM (
    'personal',
    'project',
    'temporary',
    'read_only',
    'admin'
);

CREATE TABLE api_keys (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id        uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name           text,
    key_prefix     text NOT NULL,               -- shown in UI, e.g. "sk-gw-a1b2"
    key_hash       text NOT NULL UNIQUE,         -- SHA-256 of the full secret
    type           api_key_type NOT NULL DEFAULT 'personal',
    permissions    jsonb NOT NULL DEFAULT '{}'::jsonb,
    rate_limit_rpm integer CHECK (rate_limit_rpm IS NULL OR rate_limit_rpm >= 0),
    rate_limit_rpd integer CHECK (rate_limit_rpd IS NULL OR rate_limit_rpd >= 0),
    expires_at     timestamptz,
    last_used_at   timestamptz,
    revoked_at     timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
-- Fast lookup of live keys during authentication.
CREATE INDEX idx_api_keys_active ON api_keys(key_hash)
    WHERE revoked_at IS NULL;

CREATE TRIGGER trg_api_keys_updated_at
    BEFORE UPDATE ON api_keys
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- +goose Down
-- 000002_identity (down)
DROP TABLE IF EXISTS api_keys;
DROP TYPE IF EXISTS api_key_type;
DROP TABLE IF EXISTS users;

