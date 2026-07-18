-- +goose Up
-- 000012_audit (up)
-- Audit trail for admin actions (accountability / enterprise control).
-- Append-only in practice; target_id is text to reference any entity (uuid or slug).

CREATE TABLE audit_logs (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action        text NOT NULL,          -- e.g. 'credit_wallet', 'update_model'
    target_type   text,                   -- e.g. 'user', 'model', 'setting'
    target_id     text,
    metadata      jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_actor ON audit_logs(actor_user_id);
CREATE INDEX idx_audit_created ON audit_logs(created_at DESC);

-- +goose Down
-- 000012_audit (down)
DROP TABLE IF EXISTS audit_logs;

