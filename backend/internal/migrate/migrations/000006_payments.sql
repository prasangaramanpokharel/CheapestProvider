-- +goose Up
-- 000006_payments (up)
-- Pluggable payment providers, payments, and idempotent webhook events.

CREATE TABLE payment_providers (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    slug          text NOT NULL UNIQUE,           -- e.g. "stripe", "binance_pay"
    display_name  text NOT NULL,
    enabled       boolean NOT NULL DEFAULT true,
    configuration jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_payment_providers_updated_at
    BEFORE UPDATE ON payment_providers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TYPE payment_status AS ENUM (
    'pending',
    'processing',
    'completed',
    'failed',
    'cancelled',
    'refunded',
    'disputed'
);

CREATE TABLE payments (
    id                  uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id             uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    payment_provider_id uuid NOT NULL REFERENCES payment_providers(id) ON DELETE RESTRICT,
    external_payment_id text,                       -- provider's id, set async
    amount              numeric(20,8) NOT NULL CHECK (amount >= 0),
    currency            text NOT NULL DEFAULT 'USD',
    credits_awarded     numeric(20,8) NOT NULL DEFAULT 0 CHECK (credits_awarded >= 0),
    exchange_rate       numeric(20,8) NOT NULL CHECK (exchange_rate > 0), -- credits per currency unit
    status              payment_status NOT NULL DEFAULT 'pending',
    metadata            jsonb NOT NULL DEFAULT '{}'::jsonb,
    paid_at             timestamptz,
    created_at          timestamptz NOT NULL DEFAULT now(),
    updated_at          timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_payments_user_created ON payments(user_id, created_at DESC);
CREATE INDEX idx_payments_status ON payments(status);
-- Prevent duplicate provider payments once the external id is known.
CREATE UNIQUE INDEX uq_payments_provider_external
    ON payments(payment_provider_id, external_payment_id)
    WHERE external_payment_id IS NOT NULL;

CREATE TRIGGER trg_payments_updated_at
    BEFORE UPDATE ON payments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Raw webhook deliveries. The unique (payment_id, provider_event_id) makes
-- webhook processing idempotent: a redelivered event cannot be inserted twice.
CREATE TABLE payment_events (
    id                uuid PRIMARY KEY DEFAULT uuidv7(),
    payment_id        uuid NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
    provider_event_id text NOT NULL,
    event_type        text NOT NULL,
    payload           jsonb NOT NULL DEFAULT '{}'::jsonb,
    processed         boolean NOT NULL DEFAULT false,
    processed_at      timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (payment_id, provider_event_id)
);

CREATE INDEX idx_payment_events_unprocessed ON payment_events(payment_id)
    WHERE processed = false;

-- +goose Down
-- 000006_payments (down)
DROP TABLE IF EXISTS payment_events;
DROP TABLE IF EXISTS payments;
DROP TYPE IF EXISTS payment_status;
DROP TABLE IF EXISTS payment_providers;

