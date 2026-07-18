-- +goose Up
-- 000011_rbac (up)
-- Role-based access control. 3NF, minimal: a role catalog and a user↔role join.
-- The admin role gates every /api/v1/admin/* route.

CREATE TABLE roles (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    slug       text NOT NULL UNIQUE,   -- 'admin', 'user'
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO roles (slug, name) VALUES
    ('admin', 'Administrator'),
    ('user',  'User')
ON CONFLICT (slug) DO NOTHING;

-- user_roles = the role enrollment join (user_id, role_id). Pure FKs, no derived data.
CREATE TABLE user_roles (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id    uuid NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, role_id)
);

CREATE INDEX idx_user_roles_user ON user_roles(user_id);

-- +goose Down
-- 000011_rbac (down)
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS roles;

