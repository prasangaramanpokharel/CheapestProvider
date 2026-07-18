-- +goose Up
-- 000003_wallets_and_ledger (up)
-- Ledger-based accounting. Balances are a cached projection of an immutable,
-- append-only transaction log. Every balance change writes both.

-- One wallet per user. Balance is maintained transactionally alongside the
-- ledger; the ledger remains the source of truth.
CREATE TABLE wallets (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id         uuid NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    balance         numeric(20,8) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    lifetime_earned numeric(20,8) NOT NULL DEFAULT 0 CHECK (lifetime_earned >= 0),
    lifetime_spent  numeric(20,8) NOT NULL DEFAULT 0 CHECK (lifetime_spent >= 0),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_wallets_updated_at
    BEFORE UPDATE ON wallets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Movement kinds. Extend with ALTER TYPE ... ADD VALUE (non-breaking).
CREATE TYPE wallet_transaction_type AS ENUM (
    'deposit',
    'purchase',
    'usage',
    'refund',
    'adjustment',
    'promotion',
    'subscription',
    'referral_bonus',
    'admin_credit',
    'admin_debit'
);

-- Immutable ledger. `amount` is signed (+credit / -debit); `balance_after`
-- snapshots the wallet balance for audit. reference_type/reference_id form a
-- polymorphic pointer to the originating entity (payment, usage_log, ...).
CREATE TABLE wallet_transactions (
    id               uuid PRIMARY KEY DEFAULT uuidv7(),
    wallet_id        uuid NOT NULL REFERENCES wallets(id) ON DELETE RESTRICT,
    transaction_type wallet_transaction_type NOT NULL,
    amount           numeric(20,8) NOT NULL,
    balance_after    numeric(20,8) NOT NULL,
    reference_type   text,
    reference_id     uuid,
    description      text,
    metadata         jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at       timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_wallet_tx_wallet_created ON wallet_transactions(wallet_id, created_at DESC);
CREATE INDEX idx_wallet_tx_type ON wallet_transactions(transaction_type);
CREATE INDEX idx_wallet_tx_reference ON wallet_transactions(reference_type, reference_id)
    WHERE reference_type IS NOT NULL;

-- Ledger rows are never updated or deleted.
CREATE TRIGGER trg_wallet_tx_immutable
    BEFORE UPDATE OR DELETE ON wallet_transactions
    FOR EACH ROW EXECUTE FUNCTION prevent_mutation();

-- +goose Down
-- 000003_wallets_and_ledger (down)
DROP TABLE IF EXISTS wallet_transactions;
DROP TYPE IF EXISTS wallet_transaction_type;
DROP TABLE IF EXISTS wallets;

