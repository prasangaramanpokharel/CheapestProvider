#!/usr/bin/env bash
#
# Print platform gross revenue: Σ(credits_charged − estimated_cost) over usage_logs.
# Revenue = what users paid − what providers cost us.
#
# Usage: scripts/revenue.sh   (loads .env for DATABASE_URL)
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ -z "${DATABASE_URL:-}" && -f "$ROOT_DIR/.env" ]]; then
    set -a; . "$ROOT_DIR/.env"; set +a
fi
if [[ -z "${DATABASE_URL:-}" ]]; then
    echo "error: DATABASE_URL is not set" >&2
    exit 1
fi

psql "$DATABASE_URL" -P pager=off -c "
SELECT
    count(*)                                        AS requests,
    round(COALESCE(sum(credits_charged), 0), 6)     AS total_charged,
    round(COALESCE(sum(estimated_cost), 0), 6)      AS provider_cost,
    round(COALESCE(sum(credits_charged - estimated_cost), 0), 6) AS gross_revenue,
    CASE WHEN COALESCE(sum(estimated_cost),0) > 0
         THEN round(100 * sum(credits_charged - estimated_cost) / sum(estimated_cost), 1)
         ELSE 0 END                                 AS margin_pct
FROM usage_logs
WHERE request_status = 'success';
"
