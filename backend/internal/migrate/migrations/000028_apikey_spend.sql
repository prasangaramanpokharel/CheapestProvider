-- +goose Up
-- Optional lifetime spend cap per API key (USD credits). NULL = unlimited.
ALTER TABLE api_keys
    ADD COLUMN IF NOT EXISTS spend_limit_usd numeric(20,8)
        CHECK (spend_limit_usd IS NULL OR spend_limit_usd >= 0);

-- Attribute each usage row to the API key that made the request, so spend can
-- be aggregated per key. NULL for pre-existing rows and JWT-plane requests.
ALTER TABLE usage_logs
    ADD COLUMN IF NOT EXISTS api_key_id uuid REFERENCES api_keys(id) ON DELETE SET NULL;

-- Fast per-key spend SUM during list + enforcement.
CREATE INDEX IF NOT EXISTS idx_usage_logs_api_key_id ON usage_logs(api_key_id);

-- +goose Down
DROP INDEX IF EXISTS idx_usage_logs_api_key_id;
ALTER TABLE usage_logs DROP COLUMN IF EXISTS api_key_id;
ALTER TABLE api_keys DROP COLUMN IF EXISTS spend_limit_usd;

