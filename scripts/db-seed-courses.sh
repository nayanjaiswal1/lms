#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/db-seed-courses.sh — Load course-content fixtures
# Runs every backend/db/fixtures/*.generated.sql, then the hand-written
# system-design-roadmaps / leetcode-150-roadmap / course-post-seed / path_icons fixtures, inside the Postgres
# container. Idempotent — the SQL uses ON CONFLICT ... DO UPDATE/NOTHING
# throughout, so re-running after `coursegen generate` produces updates, not
# duplicates. Regenerate a course's fixture first with:
#   cd backend && go run ./cmd/coursegen generate --in ../content/courses/<slug> --out db/fixtures/<slug>.generated.sql
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
FIXTURES_DIR="${PROJECT_ROOT}/backend/db/fixtures"
CONTAINER="mindforge_postgres_dev"

RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

info()    { echo -e "${BLUE}[seed-courses]${NC}   $*"; }
success() { echo -e "${GREEN}[seed-courses]${NC}   $*"; }
error()   { echo -e "${RED}[seed-courses]${NC}   $*" >&2; exit 1; }

# Read the two DB settings from the project-root .env with grep, never `source` it: an unquoted '&' in a value would background the line.
env_get() { grep -m1 "^$1=" "${PROJECT_ROOT}/.env" 2>/dev/null | cut -d= -f2- || true; }
POSTGRES_USER="${POSTGRES_USER:-$(env_get POSTGRES_USER)}"; POSTGRES_USER="${POSTGRES_USER:-mindforge}"
POSTGRES_DB="${POSTGRES_DB:-$(env_get POSTGRES_DB)}"; POSTGRES_DB="${POSTGRES_DB:-mindforge_dev}"

# psql_load applies one SQL file: in the dev container, or in the cluster's postgres
# pod when SEED_TARGET=k8s (current kubectl context). The pod path copies the file in
# first: piping it over `kubectl exec -i` hangs instead of failing when psql exits early.
if [[ "${SEED_TARGET:-docker}" == "k8s" ]]; then
  psql_query() {
    # shellcheck disable=SC2016 # $POSTGRES_* and $1 expand in the pod's shell, not here
    kubectl -n mindforge exec postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -qtA -c "$1"' _ "$1"
  }
  psql_load() {
    kubectl -n mindforge cp "$1" postgres-0:/tmp/seed.sql >/dev/null
    kubectl -n mindforge exec postgres-0 -- sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -q -f /tmp/seed.sql; rc=$?; rm -f /tmp/seed.sql; exit $rc' >/dev/null
  }
else
  if ! docker inspect "$CONTAINER" &>/dev/null; then
    error "Container '$CONTAINER' is not running. Start it with: make dev-up"
  fi
  psql_query() {
    docker exec -i "$CONTAINER" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 -qtA -c "$1"
  }
  psql_load() {
    docker exec -i "$CONTAINER" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 < "$1" > /dev/null
  }
fi

shopt -s nullglob
FIXTURE_FILES=("${FIXTURES_DIR}"/*.generated.sql)
shopt -u nullglob

if [[ ${#FIXTURE_FILES[@]} -eq 0 ]]; then
  # Non-fatal: these files are generated content, not checked-in-by-default
  # source. dev-reset calls this script unconditionally, so a repo clone
  # that hasn't run `coursegen generate` yet (or content authoring still in
  # progress) must not break the base dev-seed flow.
  info "No generated fixtures found in backend/db/fixtures/ — skipping (run: cd backend && go run ./cmd/coursegen generate)"
  exit 0
fi

# The course fixtures reference this author; dev_seed.sql (dev only) normally provides it.
if [[ "${SEED_TARGET:-docker}" == "k8s" ]]; then
  info "Loading platform author: backend/db/fixtures/platform-author.sql"
  psql_load "${FIXTURES_DIR}/platform-author.sql"
fi

# M8: a course served from a content bundle (courses.source='bundle') is owned by
# the content pipeline; re-seeding its legacy fixture would overwrite it.
# Prints the row when the fixture's course is a bundle course, nothing otherwise
# (also nothing before the course exists, i.e. on a fresh database).
is_bundle_course() {
  local course_id
  course_id="$(grep -m1 -A1 '^INSERT INTO courses ' "$1" | grep -o -m1 "VALUES ('[0-9a-f-]*'" | grep -o "[0-9a-f]\{8\}-[0-9a-f-]*" || true)"
  [[ -n "$course_id" ]] || return 1
  [[ -n "$(psql_query "SELECT 1 FROM courses WHERE id = '${course_id}' AND source = 'bundle'")" ]]
}

FAILED=()
for seed_file in "${FIXTURE_FILES[@]}"; do
  fixture_name="$(basename "$seed_file")"
  info "Loading generated fixture: backend/db/fixtures/${fixture_name}"
  # Generated fixtures are one transaction (course_modules.lab_id is a deferred
  # FK written before its lab_definitions row). A stale file from before that
  # change fails mid-load, so refuse it up front with the fix.
  if [[ "$fixture_name" != "lab-blocks.generated.sql" ]] && ! grep -qx 'BEGIN;' "$seed_file"; then
    error "${fixture_name} is stale (no BEGIN;/COMMIT; wrapper). Regenerate: cd backend && go run ./cmd/coursegen generate --in ../content/courses/<course> --out db/fixtures/${fixture_name}"
  fi
  if [[ "$fixture_name" != "lab-blocks.generated.sql" ]] && is_bundle_course "$seed_file"; then
    info "Skipping ${fixture_name}: its course is served from a content bundle (source='bundle')"
    continue
  fi
  # Pipe over stdin instead of `docker cp` + `-f <in-container path>` — the
  # latter needs an in-container /tmp/... path as a CLI arg, which Git Bash
  # on Windows rewrites into a host path before docker ever sees it. Stdin
  # redirection is opened by bash itself, so no in-container path is ever
  # passed as an argument and there's nothing to mangle or clean up.
  if [[ "${SEED_TARGET:-docker}" == "k8s" ]]; then
    # coursegen also enrolls the dev student account; a deployed database has no such user.
    filtered="$(mktemp)"
    sed '/^INSERT INTO enrollments/,/^ON CONFLICT (user_id, course_id) DO NOTHING;/d' "$seed_file" > "$filtered"
    # One broken course must not keep the others out of a deployed database: collect and fail at the end.
    psql_load "$filtered" || FAILED+=("$fixture_name")
    rm -f "$filtered"
  else
    psql_load "$seed_file"
  fi
done

# Hand-written fixtures that build on the generated courses, in dependency order: roadmaps, then
# course translations, then icons/durations for everything seeded above. All idempotent.
for extra in system-design-roadmaps.sql leetcode-150-roadmap.sql learning-plan-templates.sql course-post-seed.sql path_icons.sql; do
  info "Loading fixture: backend/db/fixtures/${extra}"
  psql_load "${FIXTURES_DIR}/${extra}" || FAILED+=("$extra")
done

[[ ${#FAILED[@]} -eq 0 ]] || error "Fixtures failed to load (the rest were loaded): ${FAILED[*]}"
success "Generated course content loaded successfully."
