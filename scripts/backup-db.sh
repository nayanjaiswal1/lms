#!/usr/bin/env bash
# Dump the in-cluster Postgres to a compressed file and keep the newest few. Jenkins runs it before every
# deploy, so a bad migration or an accidental reset can be undone: restore with
#   gunzip -c <file> | kubectl -n mindforge exec -i postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
# This is a local safety net on the same machine, not a disaster-recovery backup (docs/rebuild-from-scratch.md).
# With BACKUP_AGE_RECIPIENT set (an age public key) the dump is encrypted to <file>.sql.gz.age; restore with
#   age -d -i <identity> <file> | gunzip -c | kubectl ...
set -euo pipefail
dir="${BACKUP_DIR:-${JENKINS_HOME:-$HOME}/mindforge-db-backups}"
keep="${BACKUP_KEEP:-7}"
mkdir -p "$dir"
ext="sql.gz"; [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]] && ext="sql.gz.age"
out="$dir/pg-$(date +%Y%m%d-%H%M%S).$ext"
tmp="$out.partial"
trap 'rm -f "$tmp"' EXIT   # a failed dump never leaves a file that counts as a backup
if ! kubectl -n mindforge get pod postgres-0 >/dev/null 2>&1; then
  echo "no in-cluster postgres-0 (first deploy or external database); nothing to back up"
  exit 0
fi
# kubectl exec streams through the API server and can be reset mid-dump ("connection reset by peer"); a retry is cheap, a failed backup fails the whole deploy.
for attempt in 1 2 3; do
  kubectl -n mindforge exec postgres-0 -- sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner' | gzip | if [[ -n "${BACKUP_AGE_RECIPIENT:-}" ]]; then age -r "$BACKUP_AGE_RECIPIENT"; else cat; fi > "$tmp" && break
  [[ $attempt -lt 3 ]] || { echo "pg_dump failed after $attempt attempts" >&2; exit 1; }
  echo "pg_dump attempt $attempt failed; retrying" >&2; sleep 5
done
[[ -s "$tmp" ]] || { echo "backup is empty" >&2; exit 1; }
mv "$tmp" "$out"
ls -1t "$dir"/pg-*.sql.gz* | tail -n +$((keep + 1)) | xargs -r rm -f
echo "database backup: $out ($(du -h "$out" | cut -f1))"
