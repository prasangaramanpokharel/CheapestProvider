-- +goose Up
-- 000020_plans (up)
-- Subscription plans + per-user enrollments, plus spend-based rate limits.
--
-- Normalization (3NF): a plan's window caps (limit_5h_usd, limit_7d_usd) are
-- functionally dependent on the plan alone, so they live on `plans`. An
-- enrollment records only the user↔plan link and its expiry; the effective
-- limits are always read through the plan, never duplicated per enrollment.
-- All spend is denominated in USD to match the usage ledger (credits_charged).

CREATE TABLE plans (
    id            uuid PRIMARY KEY DEFAULT uuidv7(),
    name          text NOT NULL UNIQUE,
    price         numeric(20,8) NOT NULL DEFAULT 0 CHECK (price >= 0),        -- USD / period
    duration_days integer NOT NULL CHECK (duration_days > 0),                  -- enrollment length
    description   text,
    limit_5h_usd  numeric(20,8) NOT NULL DEFAULT 0 CHECK (limit_5h_usd >= 0),  -- rolling 5-hour spend cap
    limit_7d_usd  numeric(20,8) NOT NULL DEFAULT 0 CHECK (limit_7d_usd >= 0),  -- rolling 7-day spend cap
    status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_plans_updated_at
    BEFORE UPDATE ON plans
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE plan_enrollments (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id     uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id     uuid NOT NULL REFERENCES plans(id) ON DELETE RESTRICT,
    started_at  timestamptz NOT NULL DEFAULT now(),
    expiry_date timestamptz NOT NULL,
    status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled', 'expired')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_plan_enrollments_updated_at
    BEFORE UPDATE ON plan_enrollments
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Fast "current enrollment for a user" lookups (newest-expiring first).
CREATE INDEX idx_plan_enrollments_user ON plan_enrollments(user_id, expiry_date DESC);

-- At most one active enrollment per user; upgrades cancel/replace, never stack.
CREATE UNIQUE INDEX uq_plan_enrollments_active ON plan_enrollments(user_id)
    WHERE status = 'active';

-- Seed a built-in free tier (applied to users with no active enrollment) plus a
-- couple of paid tiers. The 'free' plan name is a stable contract read by the
-- rate limiter as the default; do not rename it without updating the code.
INSERT INTO plans (name, price, duration_days, description, limit_5h_usd, limit_7d_usd) VALUES
    ('free', 0,   36500, 'Default free tier applied to all users.', 0.50, 2.00),
    ('pro',  8,   30,    'For regular use.',                        8.00, 50.00),
    ('max',  25,  30,    'For heavy, sustained use.',               25.00, 150.00)
ON CONFLICT (name) DO NOTHING;

-- +goose Down
-- 000020_plans (down)

DROP INDEX IF EXISTS uq_plan_enrollments_active;
DROP INDEX IF EXISTS idx_plan_enrollments_user;
DROP TABLE IF EXISTS plan_enrollments;
DROP TABLE IF EXISTS plans;

