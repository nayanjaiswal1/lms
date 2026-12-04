#!/usr/bin/env bash
# scripts/ci-lab-artifacts.sh — Jenkins 'Lab artifacts': render + verify every platform lab recipe on the build
# agent (needs Docker only; Go is fetched on demand). Run from the repo root. Only recipes missing from the agent's
# verify cache (<recipe_hash>-<runtime_id>-<checker_id>) are verified. Outputs for the Jenkinsfile to stash/archive:
#   lab-cache-new/  every live cache entry (graders + overlays: Jenkins-internal, NEVER archived)
#   lab-reports/    verify.json + runtime-id (safe to archive)
# This script never builds the lab image: recipes are verified only on the image the k3s host serves ('Lab runtime'
# resolves it; the Jenkinsfile ships it to another agent as lab-debug-image/lab-debug.tar.gz), identified by
# LAB_DEBUG_LAYERS.
# GHCR (only when LAB_STATE_REGISTRY is set and docker is logged in; best effort, never fails the build): a wiped
# agent restores the verify cache (mindforge-lab-cache, PRIVATE package: it holds graders) from ghcr.io instead of
# re-verifying; it is pushed back only after it changed.
# Env: LAB_DEBUG_LAYERS (required), LAB_STATE_REGISTRY, LAB_CACHE_DIR (default ~/.cache/mindforge-lab-verify), LAB_VERIFY_PARALLEL, GIT_COMMIT, BUILD_NUMBER (Jenkins), NODE_NAME, BUILD_AGENT.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/kit-env.sh"

command -v docker >/dev/null || { echo "Lab artifacts: 'docker' is not installed on agent ${NODE_NAME:-?} (BUILD_AGENT=${BUILD_AGENT:-?}); install it or set BUILD_AGENT=built-in" >&2; exit 1; }
docker info >/dev/null 2>&1 || { echo "Lab artifacts: the docker daemon is not reachable by the jenkins user on ${NODE_NAME:-?}" >&2; exit 1; }

# Go is fetched (sha256-checked) into ~/.cache/mindforge-go when the one on PATH is older than backend/go.mod.
PATH="$(bash scripts/ensure-go.sh):$PATH"
export PATH

docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
reg="${LAB_STATE_REGISTRY:-}"
cache_ref="$reg/mindforge-lab-cache:latest"
push_state() { docker push -q "$1" >/dev/null || { sleep 5; docker push -q "$1" >/dev/null; } || echo "Lab artifacts: could not push $1 (continuing)" >&2; }
# shellcheck source=lib-lab-images.sh
source scripts/lib-lab-images.sh
shipped=lab-debug-image/lab-debug.tar.gz
if [ -f "$shipped" ]; then
  docker load -q -i "$shipped"
fi
rm -rf lab-debug-image
: "${LAB_DEBUG_LAYERS:?LAB_DEBUG_LAYERS is not set}"
[ "$(lab_image_layers mindforge/lab-debug:1)" = "$LAB_DEBUG_LAYERS" ] ||
  { echo "Lab artifacts: mindforge/lab-debug:1 on ${NODE_NAME:-this agent} is not the image the k3s host serves; refusing to verify on it" >&2; exit 1; }
rid="$(docker run --rm --entrypoint cat mindforge/lab-debug:1 /opt/mindforge/RUNTIME_ID | tr -d '[:space:]')"

cache="${LAB_CACHE_DIR:-$HOME/.cache/mindforge-lab-verify}"
mkdir -p "$cache"
if [ -z "$(ls -A "$cache")" ] && [ -n "$reg" ] && docker pull -q "$cache_ref" >/dev/null 2>&1; then
  cid="$(docker create "$cache_ref" true)"
  docker cp "$cid:/cache/." "$cache/" && echo "Lab artifacts: restored the verify cache from $cache_ref"
  docker rm "$cid" >/dev/null
fi
before="$(ls "$cache" | sort | sha256sum)"
rm -rf labset lab-cache-new lab-reports
mkdir -p lab-cache-new lab-reports
checker="$(bash scripts/checker-id.sh)"

(cd backend && go run ./cmd/coursegen blocks verify --parallel "${LAB_VERIFY_PARALLEL:-1}" --artifact ../labset \
  --cache "$cache" --prune --runtime-id "$rid" --checker-id "$checker" --report ../lab-reports/verify.json \
  --git-sha "${GIT_COMMIT:-}" --ci-build "${BUILD_NUMBER:-}")

# Every live entry, not just new ones: --prune leaves only this runtime's recipes, and entries written by an earlier
# (failed) build are cache hits now but never reached the built-in agent's cache that 'Check labs' reads.
ls "$cache" | grep -v '[.]tmp-' | while read -r e; do cp -a "$cache/$e" lab-cache-new/; done
if [ -n "$reg" ] && [ "$(ls "$cache" | sort | sha256sum)" != "$before" ]; then
  ctx="$(mktemp -d)"
  mkdir "$ctx/cache" && cp -a "$cache/." "$ctx/cache/"
  printf 'FROM scratch
COPY cache /cache
' > "$ctx/Dockerfile"
  docker build -q -t "$cache_ref" "$ctx" >/dev/null && push_state "$cache_ref"
  rm -rf "$ctx"
fi
echo "$rid" > lab-reports/runtime-id
rm -rf labset
