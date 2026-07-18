-- +goose Up
-- 000004_ai_catalog (up)
-- Providers, models, and time-versioned pricing. Nothing is hardcoded in the
-- application: the catalog and prices live here.

CREATE TYPE provider_health_status AS ENUM (
    'healthy',
    'degraded',
    'unhealthy',
    'unknown'
);

CREATE TABLE providers (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    slug          text NOT NULL UNIQUE,           -- e.g. "anthropic", "openai"
    display_name  text NOT NULL,
    enabled       boolean NOT NULL DEFAULT true,
    priority      integer NOT NULL DEFAULT 100,   -- lower = preferred
    region        text,
    health_status provider_health_status NOT NULL DEFAULT 'unknown',
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_providers_enabled ON providers(enabled, priority);

CREATE TRIGGER trg_providers_updated_at
    BEFORE UPDATE ON providers
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE models (
    id                 uuid PRIMARY KEY DEFAULT uuidv7(),
    provider_id        uuid NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    slug               text NOT NULL,             -- e.g. "claude-3-5-sonnet"
    display_name       text NOT NULL,
    supports_stream    boolean NOT NULL DEFAULT false,
    supports_tools     boolean NOT NULL DEFAULT false,
    supports_images    boolean NOT NULL DEFAULT false,
    supports_reasoning boolean NOT NULL DEFAULT false,
    supports_thinking  boolean NOT NULL DEFAULT false,
    context_window     integer CHECK (context_window IS NULL OR context_window > 0),
    enabled            boolean NOT NULL DEFAULT true,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (provider_id, slug)
);

CREATE INDEX idx_models_slug ON models(slug);
CREATE INDEX idx_models_enabled ON models(enabled);

CREATE TRIGGER trg_models_updated_at
    BEFORE UPDATE ON models
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Time-versioned pricing. Prices change by inserting a new row and closing the
-- previous one (effective_to), never by migration. Costs are credits per
-- 1,000,000 tokens (per image for image_cost).
CREATE TABLE model_pricing (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    model_id         uuid NOT NULL REFERENCES models(id) ON DELETE CASCADE,
    input_cost       numeric(20,10) NOT NULL CHECK (input_cost >= 0),
    output_cost      numeric(20,10) NOT NULL CHECK (output_cost >= 0),
    cache_read_cost  numeric(20,10) CHECK (cache_read_cost IS NULL OR cache_read_cost >= 0),
    cache_write_cost numeric(20,10) CHECK (cache_write_cost IS NULL OR cache_write_cost >= 0),
    image_cost       numeric(20,10) CHECK (image_cost IS NULL OR image_cost >= 0),
    effective_from   timestamptz NOT NULL DEFAULT now(),
    effective_to     timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    CHECK (effective_to IS NULL OR effective_to > effective_from)
);

CREATE INDEX idx_model_pricing_model ON model_pricing(model_id, effective_from DESC);
-- At most one currently-active price per model.
CREATE UNIQUE INDEX uq_model_pricing_active ON model_pricing(model_id)
    WHERE effective_to IS NULL;

-- +goose Down
-- 000004_ai_catalog (down)
DROP TABLE IF EXISTS model_pricing;
DROP TABLE IF EXISTS models;
DROP TABLE IF EXISTS providers;
DROP TYPE IF EXISTS provider_health_status;

