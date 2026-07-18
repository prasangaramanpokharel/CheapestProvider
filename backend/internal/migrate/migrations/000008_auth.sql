-- +goose Up
-- 000008_auth (up)
-- Password-based auth for the dashboard. API keys (000002) remain the data-plane
-- credential; these support register/login/refresh with JWTs.

-- Nullable: users created via OAuth / managed auth (e.g. Neon Auth) have no local password.
ALTER TABLE users ADD COLUMN password_hash text;

-- Opaque refresh tokens (only the SHA-256 hash is stored). Access tokens are
-- stateless JWTs; refresh tokens are revocable (logout, rotation).
CREATE TABLE refresh_tokens (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_refresh_tokens_user ON refresh_tokens(user_id);
-- Fast lookup of live tokens during refresh.
CREATE INDEX idx_refresh_tokens_live ON refresh_tokens(token_hash)
    WHERE revoked_at IS NULL;

-- +goose Down
-- 000008_auth (down)
DROP TABLE IF EXISTS refresh_tokens;
ALTER TABLE users DROP COLUMN IF EXISTS password_hash;

