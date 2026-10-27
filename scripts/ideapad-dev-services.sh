#!/usr/bin/env bash
# Runs ON the dev box (piped over ssh by scripts/start-dev-ideapad.ps1) to start what a Windows-native
# backend cannot run itself: a dev Postgres database, a throwaway Redis, port-forwards to the cluster's
# MinIO/Piston, and labproxy (it must sit on the cluster network to reach lab Pods and it reads the same
# database as the backend, so it cannot be the in-cluster one that serves production).
#
# Idempotent: re-running restarts the forwards and labproxy and rewrites ~/.mindforge-dev-ideapad/env
# (mode 600), which the Windows script reads over ssh. Nothing here touches the live release.
#
# Expects ~/.mindforge-dev-ideapad/labproxy (linux binary copied by the Windows script).
set -euo pipefail

export KUBECONFIG="$HOME/.kube/config"
state="$HOME/.mindforge-dev-ideapad"
DEV_DB=mindforge_dev
PG_PORT=15432
REDIS_PORT=16379
MINIO_PORT=19000
PISTON_PORT=2000
LABPROXY_PORT=18081
APP_ORIGIN="${APP_ORIGIN:-http://localhost:3000}"

mkdir -p "$state" && chmod 700 "$state"
[ -x "$state/labproxy" ] || { echo "missing $state/labproxy" >&2; exit 1; }

secret() { kubectl get secret -n mindforge mindforge-secrets -o "jsonpath={.data.$1}" | base64 -d; }

stop_pidfile() { [ -f "$state/$1.pid" ] && kill "$(cat "$state/$1.pid")" 2>/dev/null || true; rm -f "$state/$1.pid"; }

# ── throwaway Redis (the cluster's own Redis is shared with the live site) ──────
docker inspect mf-dev-redis >/dev/null 2>&1 \
  || docker run -d --name mf-dev-redis --restart unless-stopped -p "127.0.0.1:${REDIS_PORT}:6379" redis:7-alpine >/dev/null
docker start mf-dev-redis >/dev/null 2>&1 || true

# ── dev database on the cluster's Postgres (same shape as scripts/setup-dev-box.sh) ──
pw="$(cat "$state/db_password" 2>/dev/null || openssl rand -hex 16)"
kubectl exec -i -n mindforge postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d postgres -v ON_ERROR_STOP=1 -q' <<SQL
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = '${DEV_DB}') THEN
    CREATE ROLE ${DEV_DB} LOGIN PASSWORD '${pw}';
  ELSE
    ALTER ROLE ${DEV_DB} PASSWORD '${pw}';
  END IF;
END \$\$;
SELECT 'CREATE DATABASE ${DEV_DB} OWNER ${DEV_DB}' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '${DEV_DB}')\gexec
SQL
umask 077
printf '%s' "$pw" > "$state/db_password"

# ── port-forwards: each in its own restart loop, killed by pidfile on re-run ─────
forward() { # name namespace svc local:remote
  stop_pidfile "fwd-$1"
  setsid nohup bash -c 'while true; do kubectl port-forward -n "$0" "$1" "$2" || true; sleep 2; done' "$2" "$3" "$4" \
    >"$state/fwd-$1.log" 2>&1 < /dev/null &
  echo $! > "$state/fwd-$1.pid"
}
forward postgres mindforge svc/postgres "${PG_PORT}:5432"
forward minio mindforge svc/minio "${MINIO_PORT}:9000"
forward piston mindforge-piston svc/piston "${PISTON_PORT}:2000"

# ── env handed to the Windows backend (only on this box and over ssh, never in the repo) ──
db_url="postgres://${DEV_DB}:${pw}@127.0.0.1:${PG_PORT}/${DEV_DB}?sslmode=disable"
{
  echo "DATABASE_URL=$db_url"
  echo "REDIS_URL=redis://127.0.0.1:${REDIS_PORT}/0"
  echo "MINIO_ENDPOINT=127.0.0.1:${MINIO_PORT}"
  echo "MINIO_PUBLIC_ENDPOINT=127.0.0.1:${MINIO_PORT}"
  echo "MINIO_USE_SSL=false"
  echo "MINIO_PUBLIC_USE_SSL=false"
  echo "MINIO_ACCESS_KEY=$(secret MINIO_ACCESS_KEY)"
  echo "MINIO_SECRET_KEY=$(secret MINIO_SECRET_KEY)"
  echo "LAB_TOKEN_SECRET=$(secret LAB_TOKEN_SECRET)"
  echo "PISTON_URL=http://127.0.0.1:${PISTON_PORT}"
  # Lab image registry, profiles and runtime classes: whatever the live release uses, so Pods pull the same images.
  kubectl get cm -n mindforge mindforge-config -o go-template='{{range $k,$v := .data}}{{$k}}={{$v}}{{"\n"}}{{end}}' | grep -E '^LABS_'
} > "$state/env"

# ── labproxy against the dev database ───────────────────────────────────────────
stop_pidfile labproxy
(
  while IFS= read -r line; do export "$line"; done < "$state/env"
  export LABPROXY_PORT="$LABPROXY_PORT" LABPROXY_DB_URL="$DATABASE_URL" LABPROXY_REDIS_URL="$REDIS_URL" \
         LABPROXY_JWT_ISSUER=mindforge-labproxy LABPROXY_PREVIEW_DOMAIN=localhost \
         LABPROXY_IDE_PATH_MODE=true LABPROXY_ALLOWED_ORIGINS="$APP_ORIGIN"
  setsid nohup "$state/labproxy" >"$state/labproxy.log" 2>&1 < /dev/null &
  echo $! > "$state/labproxy.pid"
)
echo "services started"
