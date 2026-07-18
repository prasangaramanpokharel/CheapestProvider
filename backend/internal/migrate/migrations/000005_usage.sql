-- +goose Up
-- 000005_usage (up)
-- One record per AI request. Credits are charged only after a successful (or
-- partial) provider response; the charge links back to a ledger entry.

CREATE TYPE usage_request_status AS ENUM (
    'success',
    'partial',   -- streaming interrupted; charge for actual usage only
    'error',
    'timeout',
    'cancelled'
);

CREATE TABLE usage_logs (
    id                    uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id               uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- Null when nothing was charged (e.g. provider failed before responding).
    wallet_transaction_id uuid REFERENCES wallet_transactions(id) ON DELETE SET NULL,
    -- Null when the request failed before a provider/model was selected.
    provider_id           uuid REFERENCES providers(id) ON DELETE SET NULL,
    model_id              uuid REFERENCES models(id) ON DELETE SET NULL,
    prompt_tokens         integer NOT NULL DEFAULT 0 CHECK (prompt_tokens >= 0),
    completion_tokens     integer NOT NULL DEFAULT 0 CHECK (completion_tokens >= 0),
    -- Derived, never stored redundantly.
    total_tokens          integer GENERATED ALWAYS AS (prompt_tokens + completion_tokens) STORED,
    estimated_cost        numeric(20,10) NOT NULL DEFAULT 0 CHECK (estimated_cost >= 0),
    credits_charged       numeric(20,8) NOT NULL DEFAULT 0 CHECK (credits_charged >= 0),
    latency_ms            integer CHECK (latency_ms IS NULL OR latency_ms >= 0),
    request_status        usage_request_status NOT NULL,
    created_at            timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_usage_user_created ON usage_logs(user_id, created_at DESC);
CREATE INDEX idx_usage_provider_created ON usage_logs(provider_id, created_at DESC);
CREATE INDEX idx_usage_model ON usage_logs(model_id);
CREATE INDEX idx_usage_status ON usage_logs(request_status);

-- +goose Down
-- 000005_usage (down)
DROP TABLE IF EXISTS usage_logs;
DROP TYPE IF EXISTS usage_request_status;

