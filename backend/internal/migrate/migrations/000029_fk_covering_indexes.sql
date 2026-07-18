-- +goose Up
-- Covering indexes for foreign keys that lacked one, so joins/lookups on these
-- columns use an index instead of a sequential scan as the tables grow.
CREATE INDEX IF NOT EXISTS idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX IF NOT EXISTS idx_ticket_messages_author ON ticket_messages(author_user_id);
CREATE INDEX IF NOT EXISTS idx_plan_enrollments_plan_id ON plan_enrollments(plan_id);
CREATE INDEX IF NOT EXISTS idx_usage_logs_wallet_transaction_id ON usage_logs(wallet_transaction_id);

-- +goose Down
DROP INDEX IF EXISTS idx_usage_logs_wallet_transaction_id;
DROP INDEX IF EXISTS idx_plan_enrollments_plan_id;
DROP INDEX IF EXISTS idx_ticket_messages_author;
DROP INDEX IF EXISTS idx_user_roles_role_id;

