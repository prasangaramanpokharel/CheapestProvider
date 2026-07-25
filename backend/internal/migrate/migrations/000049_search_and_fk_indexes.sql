-- +goose Up
-- 000049_search_and_fk_indexes (up)
--
-- Two benchmark-backed additions. Nothing else in the schema needed changing:
-- an audit found 0 duplicate indexes across 89, a PK on every table, all 32 FKs
-- but one covered, and (user_id, created_at DESC) already matching the hot
-- usage_logs query. Adding more would be over-indexing.
--
-- 1) Trigram (GIN) indexes for admin search. The admin list endpoints filter with
--    ILIKE '%term%'; a leading wildcard cannot use a B-tree, so those queries
--    seq-scan. Measured on 100k synthetic rows:
--      before: Seq Scan, 31.68 ms
--      after:  Bitmap Index Scan, 1.00 ms   (~31x faster)
--    gin_trgm_ops also serves the lower(col) LIKE variants used by the log search.
--
-- 2) redeem_codes.plan_id had no index but is a LEFT JOIN key in ListRedeemCodes.
--    Indexed so the join stays an index lookup as the table grows. (payments.plan_id
--    is deliberately left alone: it is only ever SELECTed, never filtered/joined,
--    so an index there would be write overhead with no read benefit.)

CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS idx_users_email_trgm
    ON users USING gin (email gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_api_keys_name_trgm
    ON api_keys USING gin (name gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_usage_logs_request_path_trgm
    ON usage_logs USING gin (request_path gin_trgm_ops);

CREATE INDEX IF NOT EXISTS idx_redeem_codes_plan_id
    ON redeem_codes (plan_id);

-- +goose Down
-- 000049_search_and_fk_indexes (down)
DROP INDEX IF EXISTS idx_redeem_codes_plan_id;
DROP INDEX IF EXISTS idx_usage_logs_request_path_trgm;
DROP INDEX IF EXISTS idx_api_keys_name_trgm;
DROP INDEX IF EXISTS idx_users_email_trgm;
-- pg_trgm is left installed: other objects may depend on it.
