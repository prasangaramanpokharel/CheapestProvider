-- +goose Up
-- Credit packages: admin-defined top-up bundles that grant bonus credits.
-- A user paying price_usd receives price_usd * (1 + bonus_percent/100) credits
-- (before the platform usd_to_credit_rate). Custom amounts get no bonus.
CREATE TABLE IF NOT EXISTS credit_packages (
	id            uuid PRIMARY KEY DEFAULT uuidv7(),
	name          text NOT NULL,
	price_usd     numeric(20,8) NOT NULL CHECK (price_usd > 0),
	bonus_percent numeric(6,2) NOT NULL DEFAULT 0 CHECK (bonus_percent >= 0),
	sort_order    int NOT NULL DEFAULT 0,
	status        text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
	created_at    timestamptz NOT NULL DEFAULT now(),
	updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_credit_packages_active
	ON credit_packages (sort_order, price_usd) WHERE status = 'active';

-- +goose Down
DROP TABLE IF EXISTS credit_packages;

