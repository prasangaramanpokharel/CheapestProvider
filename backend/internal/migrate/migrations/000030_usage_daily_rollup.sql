-- +goose Up
-- Pre-aggregated daily usage per user, refreshed by a background worker so
-- dashboards read one small row per day instead of scanning usage_logs.
CREATE TABLE IF NOT EXISTS usage_daily (
    id                 uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id            uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    day                date NOT NULL,
    requests           bigint NOT NULL DEFAULT 0,
    prompt_tokens      bigint NOT NULL DEFAULT 0,
    completion_tokens  bigint NOT NULL DEFAULT 0,
    total_tokens       bigint NOT NULL DEFAULT 0,
    credits_charged    numeric(20,8) NOT NULL DEFAULT 0,
    estimated_cost     numeric(20,8) NOT NULL DEFAULT 0,
    success_count      bigint NOT NULL DEFAULT 0,
    error_count        bigint NOT NULL DEFAULT 0,
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, day)
);

CREATE INDEX IF NOT EXISTS idx_usage_daily_day ON usage_daily(day);

-- +goose Down
DROP TABLE IF EXISTS usage_daily;

