#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/content-publish.sh — the one path first-party course content takes into a database:
# `mf publish --all --bootstrap --yes` over content/bundles, run inside the backend (dev container or k8s pod),
# which holds the DB and blob-storage credentials. Fails closed: a bundle without a passing verify result
# for its exact digest is refused (unless the course already serves that digest).
#
# Env:
#   TARGET            docker (default: dev compose backend) | k8s (current kubectl context, namespace mindforge)
#   VERIFY_DIR        dir of <slug>.json from scripts/ci-bundle-verify.sh; unset = run that script now
#   BLOCKS_VERIFIED   1 = attest that `coursegen blocks verify` passed for the recipe/code labs the verifier skips
#                     (set it after `import-lab-artifacts.sh --assemble-only` passed; the dev Makefile targets set it for a CI-verified checkout)
#   SERVED_IMAGES     file of "<image> <id>" lines naming the lab images the registry serves (the verified-images
#                     record push-lab-images.sh pushed from); results from other images are refused
#   BACKFILL_LEGACY   1 = first move courses still on the legacy tables onto release #1 (`mf backfill --all --pending --adopt-bundle`: the bundle wins
#                     over a stale legacy seed; a course already on a bundle or absent is skipped). For the one-time cutover rollout.
#   DRY_RUN           1 = rehearse: everything runs, nothing persists
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$PROJECT_ROOT"
TARGET="${TARGET:-docker}"
STAGE=/tmp/mf-publish

die() { echo "[content-publish] $*" >&2; exit 1; }

verify_dir="${VERIFY_DIR:-}"
tmp_verify=""
if [[ -z "$verify_dir" ]]; then
  verify_dir="$(mktemp -d)"
  tmp_verify="$verify_dir"
  trap 'rm -rf "$tmp_verify"' EXIT
  bash scripts/ci-bundle-verify.sh "$verify_dir"
fi
[[ -d "$verify_dir" ]] || die "VERIFY_DIR '$verify_dir' is not a directory"

# Read single settings from the project-root .env with grep, never `source` it (an unquoted '&' would background the line).
env_get() { grep -m1 "^$1=" "${PROJECT_ROOT}/.env" 2>/dev/null | cut -d= -f2- || true; }
urlenc() {
  local s="$1" o="" c h i
  for ((i = 0; i < ${#s}; i++)); do
    c="${s:i:1}"
    case "$c" in
      [a-zA-Z0-9.~_-]) o+="$c" ;;
      *) printf -v h '%%%02X' "'$c"; o+="$h" ;;
    esac
  done
  printf %s "$o"
}

# in_backend runs a command in the backend; mf runs mf there.
if [[ "$TARGET" == "k8s" ]]; then
  in_backend() { ${KUBECTL:-kubectl} -n mindforge exec -i deploy/backend -- "$@"; }
  mf() { in_backend /app/mf "$@"; }
else
  CONTAINER="mindforge_backend_dev"
  docker inspect "$CONTAINER" &>/dev/null || die "Container '$CONTAINER' is not running. Start it with: make dev-up"
  pg_user="${POSTGRES_USER:-$(env_get POSTGRES_USER)}"; pg_user="${pg_user:-mindforge}"
  pg_db="${POSTGRES_DB:-$(env_get POSTGRES_DB)}"; pg_db="${pg_db:-mindforge_dev}"
  pg_pass="${POSTGRES_PASSWORD:-$(env_get POSTGRES_PASSWORD)}"
  # The same database db-seed.sh/db-migrate.sh use (the postgres service), not whatever DATABASE_URL the backend env holds.
  db_url="postgres://$(urlenc "$pg_user"):$(urlenc "$pg_pass")@postgres:5432/$(urlenc "$pg_db")?sslmode=disable"
  in_backend() { docker exec -i -e DATABASE_URL="$db_url" "$CONTAINER" "$@"; }
  mf() { in_backend sh -c 'cd /app && go run ./cmd/mf "$@"' _ "$@"; }
fi

# put DIR DEST: replace DEST in the backend with the contents of DIR.
put() {
  in_backend sh -c 'rm -rf "$1" && mkdir -p "$1"' _ "$2"
  tar -C "$1" -cf - . | in_backend tar -xf - -C "$2"
}
cleanup() {
  in_backend rm -rf "$STAGE" >/dev/null 2>&1 || true
  if [[ -n "$tmp_verify" ]]; then rm -rf "$tmp_verify"; fi
}
trap cleanup EXIT

put content/bundles "$STAGE/bundles"
put "$verify_dir" "$STAGE/results"
if [[ "${BACKFILL_LEGACY:-}" == 1 ]]; then
  bf=(backfill --bundles "$STAGE/bundles" --all --pending --adopt-bundle)
  if [[ "${DRY_RUN:-}" == 1 ]]; then bf+=(--dry-run); else bf+=(--yes); fi
  mf "${bf[@]}"
fi
args=(publish --bundles "$STAGE/bundles" --all --bootstrap --verify-result "$STAGE/results")
[[ "${BLOCKS_VERIFIED:-}" == 1 ]] && args+=(--blocks-verified)
if [[ -n "${SERVED_IMAGES:-}" ]]; then
  in_backend sh -c 'cat >"$1"' _ "$STAGE/served-images" <"$SERVED_IMAGES"
  args+=(--served-images "$STAGE/served-images")
fi
if [[ "${DRY_RUN:-}" == 1 ]]; then args+=(--dry-run); else args+=(--yes); fi
mf "${args[@]}"
