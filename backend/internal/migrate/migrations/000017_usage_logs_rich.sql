-- +goose Up
-- 000017_usage_logs_rich (up)
-- Richer per-request logs for the dashboard "Logs" view: HTTP method/endpoint,
-- a client-facing request id, and prompt-cache token counts.

ALTER TABLE usage_logs
    ADD COLUMN request_method   text,
    ADD COLUMN request_path     text,
    ADD COLUMN request_ref      text,   -- short client-facing id (e.g. req_xxx)
    ADD COLUMN cache_read_tokens  integer NOT NULL DEFAULT 0 CHECK (cache_read_tokens >= 0),
    ADD COLUMN cache_write_tokens integer NOT NULL DEFAULT 0 CHECK (cache_write_tokens >= 0);

CREATE INDEX idx_usage_ref ON usage_logs(request_ref);

-- +goose Down
-- 000017_usage_logs_rich (down)
DROP INDEX IF EXISTS idx_usage_ref;
ALTER TABLE usage_logs
    DROP COLUMN IF EXISTS request_method,
    DROP COLUMN IF EXISTS request_path,
    DROP COLUMN IF EXISTS request_ref,
    DROP COLUMN IF EXISTS cache_read_tokens,
    DROP COLUMN IF EXISTS cache_write_tokens;

