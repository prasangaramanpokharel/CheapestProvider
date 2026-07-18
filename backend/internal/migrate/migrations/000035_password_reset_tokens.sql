-- +goose Up
-- 000035_password_reset_tokens (up)
-- Opaque password-reset tokens (only the SHA-256 hash is stored). Single-use:
-- used_at is stamped on redemption; expiry is short. Mirrors refresh_tokens.
CREATE TABLE password_reset_tokens (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_password_reset_tokens_user ON password_reset_tokens(user_id);
-- Fast lookup of live tokens during redemption.
CREATE INDEX idx_password_reset_tokens_live ON password_reset_tokens(token_hash)
    WHERE used_at IS NULL;

-- +goose Down
-- 000035_password_reset_tokens (down)
DROP TABLE IF EXISTS password_reset_tokens;

