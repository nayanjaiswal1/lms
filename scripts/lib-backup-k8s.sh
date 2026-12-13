#!/usr/bin/env bash
# Shared helpers for the k3s backup and restore-drill scripts (scripts/backup-db.sh,
# scripts/restore-drill-k8s.sh). Sourced, not executed. See docs/backup-dr.md.

K8S_NS="${K8S_NS:-mindforge}"
K8S_PG_POD="${K8S_PG_POD:-postgres-0}"

# k8s_psql <database> [psql args...] runs psql inside the Postgres pod as $POSTGRES_USER, reading stdin.
# A database of "-" means the app database ($POSTGRES_DB in the pod).
k8s_psql() {
  local db="$1"; shift
  kubectl -n "$K8S_NS" exec -i "$K8S_PG_POD" -- sh -c \
    'db="$1"; shift; [ "$db" = - ] && db="$POSTGRES_DB"; exec psql -q -At -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$db" "$@"' \
    sh "$db" "$@"
}

# record_run_k8s <backup|drill> <ok|failed> [detail]
# Appends to backup_runs, which /platform ("Last backup", "Last restore drill"), the
# backup_last_success_timestamp_seconds metric and the ops.health alerts read. The values go in as
# psql variables over stdin (psql -c does not expand :'var'), so detail text cannot break the statement.
record_run_k8s() {
  printf '%s\n' "INSERT INTO backup_runs (kind, status, detail) VALUES (:'kind', :'status', :'detail');" \
    | k8s_psql - -v kind="$1" -v status="$2" -v detail="${3:-}" >/dev/null
}

# newest_dump <dir> prints the newest finished dump written by scripts/backup-db.sh (never a .partial).
newest_dump() {
  find "$1" -maxdepth 1 -type f \( -name 'pg-*.sql.gz' -o -name 'pg-*.sql.gz.age' \) -printf '%f\n' 2>/dev/null \
    | sort | tail -1 | sed "s|^|$1/|"
}
