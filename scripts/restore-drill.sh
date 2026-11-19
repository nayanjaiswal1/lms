#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/restore-drill.sh — prove the newest backup restores, without touching
# production data. Restores its Postgres dump into a throwaway database on the
# prod Postgres container, runs smoke checks, drops it, and records the outcome
# in backup_runs (kind=drill). A failed drill raises the ops.health alert and
# posts to BACKUP_ALERT_WEBHOOK. Schedule weekly — see docs/backup-dr.md.
#
# Usage (from the mindforge/ directory on the prod server):
#   bash scripts/restore-drill.sh                 # newest backup
#   bash scripts/restore-drill.sh 20260726_120000 # a specific backup
#
# Needs BACKUP_AGE_IDENTITY (age private key file) to decrypt. Smoke checks:
#   - every table in DRILL_TABLES (default: users organizations org_members) is
#     non-empty in the restore whenever it is non-empty in production
#   - no account on the backup's erasure ledger is un-erased in the dump
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$PROJECT_ROOT"

info() { echo "[drill] $*"; }
fail() { echo "[drill] $*" >&2; exit 1; }

[[ -f .env.prod ]] || fail ".env.prod not found. Run this from the mindforge/ directory on the prod server."
set -a
# shellcheck disable=SC1091
source .env.prod
set +a

PG_CONTAINER="mindforge_postgres_prod"
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/lib-alert.sh"
# shellcheck disable=SC1091
source "${SCRIPT_DIR}/lib-backup.sh"

BACKUP_ROOT="${PROJECT_ROOT}/backups"
SCRATCH_DB="mindforge_drill"
TABLES="${DRILL_TABLES:-users organizations org_members}"
PLAIN="$(mktemp -d)"
STEP="starting"

psql_db() { docker exec -i "$PG_CONTAINER" psql -q -At -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$1" "${@:2}"; }

cleanup() {
  local code=$?
  rm -rf "$PLAIN"
  docker exec "$PG_CONTAINER" rm -f /tmp/drill.dump 2>/dev/null || true
  psql_db postgres -c "DROP DATABASE IF EXISTS ${SCRATCH_DB}" >/dev/null 2>&1 || true
  if [[ $code -ne 0 ]]; then
    record_run drill failed "failed at: ${STEP}" || true
    (exit "$code") || alert_on_failure "restore-drill.sh (${STEP})"
  fi
}
trap cleanup EXIT

STEP="select backup"
TARGET="${1:-latest}"
if [[ "$TARGET" == "latest" ]]; then
  NAME="$(find "$BACKUP_ROOT" -maxdepth 1 -type d -name "20*" -printf '%f\n' | sort | tail -1)"
else
  NAME="$(find "$BACKUP_ROOT" -maxdepth 1 -type d -name "${TARGET}_*" -printf '%f\n' | sort | tail -1)"
fi
[[ -n "$NAME" ]] || fail "No backup found matching '${TARGET}'."
SRC="${BACKUP_ROOT}/${NAME}"
info "Drilling ${NAME}"

STEP="decrypt"
[[ -n "${BACKUP_AGE_IDENTITY:-}" ]] || fail "Set BACKUP_AGE_IDENTITY to the age private key file."
age -d -i "$BACKUP_AGE_IDENTITY" -o "${PLAIN}/postgres.dump" "${SRC}/postgres.dump.age"
if [[ -f "${SRC}/erased_ids.age" ]]; then
  age -d -i "$BACKUP_AGE_IDENTITY" -o "${PLAIN}/erased_ids" "${SRC}/erased_ids.age"
else
  : > "${PLAIN}/erased_ids"
fi

STEP="restore to scratch database"
psql_db postgres -c "DROP DATABASE IF EXISTS ${SCRATCH_DB}"
psql_db postgres -c "CREATE DATABASE ${SCRATCH_DB}"
docker cp "${PLAIN}/postgres.dump" "${PG_CONTAINER}:/tmp/drill.dump"
docker exec "$PG_CONTAINER" pg_restore -U "$POSTGRES_USER" -d "$SCRATCH_DB" --no-owner -1 /tmp/drill.dump

STEP="row-count smoke checks"
for t in $TABLES; do
  [[ "$t" =~ ^[a-z_][a-z0-9_]*$ ]] || fail "Invalid table name in DRILL_TABLES: $t"
  live="$(psql_db "$POSTGRES_DB" -c "SELECT count(*) FROM ${t}")"
  restored="$(psql_db "$SCRATCH_DB" -c "SELECT count(*) FROM ${t}")"
  info "${t}: live=${live} restored=${restored}"
  if [[ "$live" -gt 0 && "$restored" -eq 0 ]]; then
    fail "${t} is empty in the restore but has ${live} rows in production."
  fi
done

STEP="erasure ledger check"
# Ledger ids were erased before the dump was taken, so none may be un-erased in it.
leaked="$({
  echo 'CREATE TEMP TABLE ledger (id uuid);'
  echo '\copy ledger FROM STDIN'
  grep . "${PLAIN}/erased_ids" || true
  echo '\.'
  echo 'SELECT count(*) FROM users u JOIN ledger l ON l.id = u.id WHERE u.status_reason IS NULL;'
} | psql_db "$SCRATCH_DB")"
[[ "${leaked:-0}" -eq 0 ]] || fail "${leaked} ledger account(s) are not erased in the dump."

STEP="record"
record_run drill ok "${NAME}"
info "Drill passed for ${NAME}."
