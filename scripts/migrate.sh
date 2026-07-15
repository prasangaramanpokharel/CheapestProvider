#!/usr/bin/env bash
#
# Minimal, dependency-free migration runner for the AI Gateway.
#
# Applies migrations/*.up.sql in order against the DIRECT Neon endpoint
# (DATABASE_URL), tracking applied versions in a schema_migrations table.
# Each migration runs in a single transaction (ON_ERROR_STOP). Rerunning is
# safe: already-applied versions are skipped.
#
# Usage:
#   scripts/migrate.sh up            # apply all pending migrations (default)
#   scripts/migrate.sh down          # roll back the most recently applied one
#   scripts/migrate.sh status        # show applied vs pending
#
# Requires: psql, and DATABASE_URL in the environment (or a .env file).
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MIGRATIONS_DIR="$ROOT_DIR/migrations"

# Load .env if DATABASE_URL isn't already set.
if [[ -z "${DATABASE_URL:-}" && -f "$ROOT_DIR/.env" ]]; then
    set -a; . "$ROOT_DIR/.env"; set +a
fi

if [[ -z "${DATABASE_URL:-}" ]]; then
    echo "error: DATABASE_URL is not set" >&2
    exit 1
fi

PSQL=(psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -tA -q)

ensure_table() {
    "${PSQL[@]}" -c "CREATE TABLE IF NOT EXISTS schema_migrations (
        version    text PRIMARY KEY,
        applied_at timestamptz NOT NULL DEFAULT now()
    );" >/dev/null
}

is_applied() {
    local v="$1"
    local found
    found="$("${PSQL[@]}" -c "SELECT 1 FROM schema_migrations WHERE version = '$v';")"
    [[ "$found" == "1" ]]
}

cmd_up() {
    ensure_table
    local applied=0
    for f in "$MIGRATIONS_DIR"/*.up.sql; do
        local base version
        base="$(basename "$f")"
        version="${base%.up.sql}"
        if is_applied "$version"; then
            continue
        fi
        echo ">> applying $version"
        # DDL is transactional in Postgres; --single-transaction rolls back on error.
        psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q --single-transaction \
            -f "$f" \
            -c "INSERT INTO schema_migrations (version) VALUES ('$version');"
        applied=$((applied + 1))
    done
    if [[ "$applied" -eq 0 ]]; then
        echo "Already up to date."
    else
        echo "Applied $applied migration(s)."
    fi
}

cmd_down() {
    ensure_table
    local last
    last="$("${PSQL[@]}" -c "SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1;")"
    if [[ -z "$last" ]]; then
        echo "Nothing to roll back."
        return
    fi
    local down="$MIGRATIONS_DIR/$last.down.sql"
    if [[ ! -f "$down" ]]; then
        echo "error: missing $down" >&2
        exit 1
    fi
    echo ">> reverting $last"
    psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -q --single-transaction \
        -f "$down" \
        -c "DELETE FROM schema_migrations WHERE version = '$last';"
    echo "Reverted $last."
}

cmd_status() {
    ensure_table
    echo "version                              applied"
    echo "------------------------------------ -------"
    for f in "$MIGRATIONS_DIR"/*.up.sql; do
        local base version mark
        base="$(basename "$f")"
        version="${base%.up.sql}"
        if is_applied "$version"; then mark="yes"; else mark="PENDING"; fi
        printf "%-36s %s\n" "$version" "$mark"
    done
}

case "${1:-up}" in
    up)     cmd_up ;;
    down)   cmd_down ;;
    status) cmd_status ;;
    *) echo "usage: $0 {up|down|status}" >&2; exit 1 ;;
esac
