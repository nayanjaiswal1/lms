#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/lib-backup.sh — shared helpers for backup/restore/drill scripts.
# Sourced after .env.prod is loaded; expects PG_CONTAINER to be set.
# See docs/backup-dr.md.
# ══════════════════════════════════════════════════════════════════════════════

BACKEND_CONTAINER="${BACKEND_CONTAINER:-mindforge_backend_prod}"

# record_run <backup|drill> <ok|failed> [detail]
# Appends to backup_runs, which feeds backup_last_success_timestamp_seconds and
# the ops.health stale-backup / failed-drill alerts. Values go in as psql
# variables so detail text can never break out of the statement; the statement
# is read from stdin because psql -c does not expand :'var'.
record_run() {
  printf '%s\n' "INSERT INTO backup_runs (kind, status, detail) VALUES (:'kind', :'status', :'detail');" \
    | docker exec -i "$PG_CONTAINER" psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
      -v kind="$1" -v status="$2" -v detail="${3:-}" >/dev/null
}

# live_erased_ids prints the ids of accounts erased in the running database,
# one per line, sorted. Needs the backend container to be up.
live_erased_ids() {
  docker exec "$BACKEND_CONTAINER" /app/server erased-ids 2>/dev/null | sort -u
}
