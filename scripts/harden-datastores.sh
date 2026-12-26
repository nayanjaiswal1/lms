#!/usr/bin/env bash
# scripts/harden-datastores.sh <stage|ideapad> <users|tls> — give the app its own database user, or move it to encrypted
# connections, by rewriting k8s/secrets.<env>.env. Nothing running changes until the next deploy (docs/server-hardening.md).
#   users  creates mindforge_app (reads and writes rows, cannot change the schema) and lets labproxy sign in; keeps the
#          owner's URL as MIGRATE_DATABASE_URL, which only the migration step reads.
#   tls    switches the URLs to verified TLS. Run it only when a release with datastoreTLS.enabled=true is already live.
# Safe to run again: existing passwords are kept. The previous secrets file is saved beside it (same permissions).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

export KUBECONFIG="${KUBECONFIG:-$HOME/.kube/config}"
ENV_NAME="${1:-}" STEP="${2:-}"
[[ "$ENV_NAME" =~ ^(stage|ideapad)$ && "$STEP" =~ ^(users|tls)$ ]] || { echo "usage: $0 <stage|ideapad> <users|tls>" >&2; exit 1; }
NS=mindforge; [[ "$ENV_NAME" != stage ]] || NS=mindforge-stage
SECRETS="k8s/secrets.${ENV_NAME}.env"
[[ -f "$SECRETS" ]] || { echo "$SECRETS not found" >&2; exit 1; }

get() { grep -m1 "^$1=" "$SECRETS" | cut -d= -f2- || true; }
password_of() { sed -nE 's#^[a-z]+://[^:@/]*:([^@]*)@.*#\1#p' <<<"$1"; }
new="$(mktemp k8s/secrets.XXXXXX.env)"; trap 'rm -f "$new"' EXIT   # every name here matches .gitignore's k8s/secrets.*.env
cat "$SECRETS" > "$new"
put() {
  local rest; rest="$(grep -v "^$1=" "$new")"
  printf '%s\n%s=%s\n' "$rest" "$1" "$2" > "$new"
}

app_url="$(get DATABASE_URL)"
[[ "$app_url" == *@postgres:5432/* ]] || { echo "DATABASE_URL does not point at the in-cluster Postgres; nothing to do" >&2; exit 1; }

if [[ "$STEP" == users ]]; then
  owner_url="$(get MIGRATE_DATABASE_URL)"; owner_url="${owner_url:-$app_url}"
  [[ "$owner_url" != *://mindforge_app:* ]] || { echo "MIGRATE_DATABASE_URL must be the schema owner's URL" >&2; exit 1; }
  tail="${app_url#*@}"
  app_pw=""; [[ "$app_url" != *://mindforge_app:* ]] || app_pw="$(password_of "$app_url")"
  lab_url="$(get LABPROXY_DB_URL)"
  lab_pw=""; [[ "$lab_url" != *://labproxy:* ]] || lab_pw="$(password_of "$lab_url")"
  app_pw="${app_pw:-$(openssl rand -hex 24)}"; lab_pw="${lab_pw:-$(openssl rand -hex 24)}"
  # stdin, not arguments: the passwords must not show up in a process list.
  kubectl -n "$NS" exec -i postgres-0 -- sh -c 'psql -q -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<SQL
BEGIN;
SET LOCAL log_statement = 'none';
SET LOCAL log_min_duration_statement = -1;
SET LOCAL log_min_error_statement = 'panic';
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'mindforge_app') THEN CREATE ROLE mindforge_app; END IF;
END \$\$;
ALTER ROLE mindforge_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '${app_pw}';
ALTER ROLE labproxy LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '${lab_pw}';
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO mindforge_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO mindforge_app;
GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO mindforge_app;
REVOKE INSERT, UPDATE, DELETE ON schema_migrations FROM mindforge_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO mindforge_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT, UPDATE ON SEQUENCES TO mindforge_app;
COMMIT;
SQL
  put MIGRATE_DATABASE_URL "$owner_url"
  put DATABASE_URL "postgres://mindforge_app:${app_pw}@${tail}"
  put LABPROXY_DB_URL "postgres://labproxy:${lab_pw}@${tail}"
else
  kubectl -n "$NS" get secret datastore-ca >/dev/null 2>&1 || { echo "no datastore-ca in $NS: deploy with datastoreTLS.enabled=true first" >&2; exit 1; }
  for key in DATABASE_URL MIGRATE_DATABASE_URL LABPROXY_DB_URL; do
    url="$(get "$key")"; [[ -z "$url" ]] || put "$key" "$(sed 's/sslmode=[a-z-]*/sslmode=verify-full/' <<<"$url")"
    [[ -z "$url" || "$url" == *sslmode=* ]] || { echo "$key has no sslmode parameter" >&2; exit 1; }
  done
  for key in REDIS_URL LABPROXY_REDIS_URL; do
    put "$key" "$(sed -E 's#^redis://#rediss://#; s#@redis:6379#@redis:6380#' <<<"$(get "$key")")"
  done
fi

if cmp -s <(sort "$SECRETS") <(sort "$new"); then echo "$SECRETS is already up to date"; exit 0; fi
cp -p "$SECRETS" "${SECRETS%.env}.before-$STEP-$(date +%Y%m%d-%H%M%S).env"
mv "$new" "$SECRETS"
echo "$SECRETS updated ($STEP). Deploy to apply it; the previous file is beside it."
