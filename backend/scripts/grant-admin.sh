#!/usr/bin/env bash
#
# Grant the 'admin' role to an existing user by email. Idempotent.
# The first admin is bootstrapped this way; everyone else is managed via the
# admin API (POST /api/v1/admin/users/{id}/roles).
#
# Usage: scripts/grant-admin.sh <email>
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
if [[ -z "${DATABASE_URL:-}" && -f "$ROOT_DIR/.env" ]]; then
    set -a; . "$ROOT_DIR/.env"; set +a
fi
if [[ -z "${DATABASE_URL:-}" ]]; then
    echo "error: DATABASE_URL is not set" >&2; exit 1
fi
if [[ $# -lt 1 ]]; then
    echo "usage: $0 <email>" >&2; exit 1
fi
EMAIL="$1"

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -v email="$EMAIL" <<'SQL'
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
  FROM users u, roles r
 WHERE u.email = :'email' AND r.slug = 'admin'
ON CONFLICT (user_id, role_id) DO NOTHING;

SELECT CASE
    WHEN EXISTS (
        SELECT 1 FROM user_roles ur
        JOIN users u ON u.id = ur.user_id
        JOIN roles r ON r.id = ur.role_id
        WHERE u.email = :'email' AND r.slug = 'admin')
    THEN :'email' || ' is now an admin.'
    ELSE 'No user found with email ' || :'email'
END AS result;
SQL
