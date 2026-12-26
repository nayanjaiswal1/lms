#!/usr/bin/env bash
# Dump the in-cluster Postgres to a compressed file and keep the newest few. Every deploy script runs it before the
# rollout, so a bad migration or an accidental reset can be undone: restore with
#   gunzip -c <file> | kubectl -n mindforge exec -i postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
# This is a local safety net on the same machine, not a disaster-recovery backup (docs/rebuild-from-scratch.md).
# Every run is recorded in backup_runs (kind=backup), which /platform shows as "Last backup";
# scripts/restore-drill-k8s.sh proves the newest dump restores (docs/backup-dr.md).
# With BACKUP_AGE_RECIPIENT set (an age public key) the dump is encrypted to <file>.sql.gz.age; restore with
#   age -d -i <identity> <file> | gunzip -c | kubectl ...
set -euo pipefail
# shellcheck source=lib-backup-k8s.sh
source "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lib-backup-k8s.sh"
dir="${BACKUP_DIR:-$HOME/mindforge-db-backups}"
keep="${BACKUP_KEEP:-7}"
mkdir -p "$dir"
ext="sql.gz"; [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]] && ext="sql.gz.age"
out="$dir/pg-$(date +%Y%m%d-%H%M%S).$ext"
tmp="$out.partial"
pg_present=false
finish() {
  local code=$?
  rm -f "$tmp"   # a failed dump never leaves a file that counts as a backup
  if [[ $code -ne 0 ]] && $pg_present; then
    record_run_k8s backup failed "pg_dump to $dir failed" || echo "could not record the failed backup in backup_runs" >&2
  fi
}
trap finish EXIT
if ! kubectl -n "$K8S_NS" get pod "$K8S_PG_POD" >/dev/null 2>&1; then
  echo "no in-cluster $K8S_PG_POD (first deploy or external database); nothing to back up"
  exit 0
fi
pg_present=true
# Compressed inside the pod (-Z): the plain dump is about ten times larger and its stream was cut on most runs.
# kubectl exec streams through the API server and can be reset mid-dump ("connection reset by peer"); a retry is cheap, a failed backup fails the whole deploy.
for attempt in 1 2 3; do
  if kubectl -n "$K8S_NS" exec "$K8S_PG_POD" -- sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner -Z 6' | if [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]]; then age -r "$BACKUP_AGE_RECIPIENT"; else cat; fi > "$tmp"; then break; fi
  # kubectl exec can reset its error stream after the dump already finished; a gzip stream ending in pg_dump's completion line (newer versions add an \unrestrict line after it) is a whole dump
  if [[ -z "${BACKUP_AGE_RECIPIENT:-}" ]] && gzip -t "$tmp" 2>/dev/null && gunzip -c "$tmp" | tail -n 8 | grep -q "PostgreSQL database dump complete"; then echo "pg_dump complete despite exec stream reset" >&2; break; fi
  [[ $attempt -lt 3 ]] || { echo "pg_dump failed after $attempt attempts" >&2; exit 1; }
  echo "pg_dump attempt $attempt failed; retrying" >&2; sleep 5
done
[[ -s "$tmp" ]] || { echo "backup is empty" >&2; exit 1; }
mv "$tmp" "$out"
ls -1t "$dir"/pg-*.sql.gz* | tail -n +$((keep + 1)) | xargs -r rm -f
echo "database backup: $out ($(du -h "$out" | cut -f1))"
# The first deploy backs up before migrations create backup_runs: the dump still counts, only the record is skipped.
record_run_k8s backup ok "$(basename "$out")" || echo "backup taken, but not recorded in backup_runs (table missing before the first migration?)" >&2
