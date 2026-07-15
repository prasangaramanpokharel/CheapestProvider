-- 000017_usage_logs_rich (down)
DROP INDEX IF EXISTS idx_usage_ref;
ALTER TABLE usage_logs
    DROP COLUMN IF EXISTS request_method,
    DROP COLUMN IF EXISTS request_path,
    DROP COLUMN IF EXISTS request_ref,
    DROP COLUMN IF EXISTS cache_read_tokens,
    DROP COLUMN IF EXISTS cache_write_tokens;
