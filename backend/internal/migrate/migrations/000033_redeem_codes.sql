-- +goose Up
-- Redeem codes: single-use vouchers that credit a user's wallet on claim.
ALTER TYPE wallet_transaction_type ADD VALUE IF NOT EXISTS 'redeem_code';

CREATE TABLE IF NOT EXISTS redeem_codes (
	id          uuid PRIMARY KEY DEFAULT uuidv7(),
	code        varchar(19) NOT NULL UNIQUE,
	credit      numeric(10,2) NOT NULL CHECK (credit > 0),
	currency    varchar(10) NOT NULL DEFAULT 'USD',
	status      text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'claimed', 'expired', 'disabled')),
	expires_at  timestamptz NULL,
	claimed_by  uuid NULL REFERENCES users(id) ON DELETE SET NULL,
	claimed_at  timestamptz NULL,
	created_by  uuid NULL REFERENCES users(id) ON DELETE SET NULL,
	created_at  timestamptz NOT NULL DEFAULT now(),
	updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_redeem_codes_updated_at
	BEFORE UPDATE ON redeem_codes
	FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE INDEX IF NOT EXISTS idx_redeem_codes_claimed_by ON redeem_codes (claimed_by);
CREATE INDEX IF NOT EXISTS idx_redeem_codes_created_by ON redeem_codes (created_by);

-- +goose Down
DROP TABLE IF EXISTS redeem_codes;

