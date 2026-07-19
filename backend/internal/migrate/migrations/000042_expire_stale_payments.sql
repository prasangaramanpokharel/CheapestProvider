-- +goose Up
-- Backfill: any pending payment older than 2h is dead (well past the ~60 min
-- OxaPay invoice lifetime). The partial index keeps the periodic sweeper cheap.
UPDATE payments SET status = 'expired', updated_at = now()
 WHERE status = 'pending' AND created_at < now() - interval '2 hours';

CREATE INDEX IF NOT EXISTS idx_payments_pending_created
    ON payments (created_at) WHERE status = 'pending';

-- +goose Down
DROP INDEX IF EXISTS idx_payments_pending_created;
UPDATE payments SET status = 'pending' WHERE status = 'expired';
