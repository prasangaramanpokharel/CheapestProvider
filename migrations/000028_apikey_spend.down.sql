DROP INDEX IF EXISTS idx_usage_logs_api_key_id;
ALTER TABLE usage_logs DROP COLUMN IF EXISTS api_key_id;
ALTER TABLE api_keys DROP COLUMN IF EXISTS spend_limit_usd;
