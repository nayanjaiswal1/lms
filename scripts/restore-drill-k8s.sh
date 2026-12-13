#!/usr/bin/env bash
# Prove the newest scripts/backup-db.sh dump restores, without touching production data: load it into a
# throwaway database (mindforge_drill) on the in-cluster Postgres, check that every table in DRILL_TABLES is
# non-empty wherever production is, drop the scratch database, and record the outcome in backup_runs
# (kind=drill), which /platform shows as "Last restore drill" and ops.health alerts on when it fails.
# Run weekly by deploy/host/mindforge-db-restore-drill.timer; by hand on the k3s host:
#   bash scripts/restore-drill-k8s.sh               # newest dump in BACKUP_DIR
#   bash scripts/restore-drill-k8s.sh <dump file>   # a specific dump
# An encrypted dump (.sql.gz.age) needs BACKUP_AGE_IDENTITY (the age private key file). See docs/backup-dr.md.
set -euo pipefail
# shellcheck source=lib-backup-k8s.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib-backup-k8s.sh"

dir="${BACKUP_DIR:-${JENKINS_HOME:-$HOME}/mindforge-db-backups}"
scratch="mindforge_drill"
tables="${DRILL_TABLES:-users organizations org_members}"
step="starting"
pg_present=false

info() { echo "[drill] $*"; }
fail() { echo "[drill] $*" >&2; exit 1; }

cleanup() {
  local code=$?
  if $pg_present; then
    k8s_psql postgres -c "DROP DATABASE IF EXISTS ${scratch}" </dev/null >/dev/null 2>&1 || true
    if [[ $code -ne 0 ]]; then
      record_run_k8s drill failed "failed at: ${step}" || echo "[drill] could not record the failed drill in backup_runs" >&2
    fi
  fi
}
trap cleanup EXIT

step="find postgres"
kubectl -n "$K8S_NS" get pod "$K8S_PG_POD" >/dev/null 2>&1 || fail "no in-cluster $K8S_PG_POD in namespace $K8S_NS; nothing to drill."
pg_present=true

step="select dump"
file="${1:-$(newest_dump "$dir")}"
[[ -n "$file" ]] || fail "no dump found in $dir (scripts/backup-db.sh writes them)."
[[ -s "$file" ]] || fail "$file is missing or empty."
info "Drilling $file"

decompress() {
  if [[ "$file" == *.age ]]; then
    [[ -n "${BACKUP_AGE_IDENTITY:-}" ]] || fail "$file is encrypted; set BACKUP_AGE_IDENTITY to the age private key file."
    age -d -i "$BACKUP_AGE_IDENTITY" "$file" | gunzip -c
  else
    gunzip -c "$file"
  fi
}

step="restore to scratch database"
k8s_psql postgres -c "DROP DATABASE IF EXISTS ${scratch}" </dev/null
k8s_psql postgres -c "CREATE DATABASE ${scratch}" </dev/null
decompress | k8s_psql "$scratch" --single-transaction >/dev/null

step="row-count smoke checks"
for t in $tables; do
  [[ "$t" =~ ^[a-z_][a-z0-9_]*$ ]] || fail "invalid table name in DRILL_TABLES: $t"
  live="$(k8s_psql - -c "SELECT count(*) FROM ${t}" </dev/null)"
  restored="$(k8s_psql "$scratch" -c "SELECT count(*) FROM ${t}" </dev/null)"
  info "${t}: live=${live} restored=${restored}"
  if [[ "$live" -gt 0 && "$restored" -eq 0 ]]; then
    fail "${t} is empty in the restore but has ${live} rows in production."
  fi
done

step="record"
record_run_k8s drill ok "$(basename "$file")"
info "Drill passed for $(basename "$file")."
