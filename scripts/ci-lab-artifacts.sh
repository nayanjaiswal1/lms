#!/usr/bin/env bash
# scripts/ci-lab-artifacts.sh — Jenkins 'Lab artifacts': render + verify every platform lab recipe on the build
# agent (needs Docker only; Go is fetched on demand). Run from the repo root. Only recipes missing from the agent's
# verify cache (<recipe_hash>-<runtime_id>) are verified. Outputs for the Jenkinsfile to stash/archive:
#   lab-cache-new/  every live cache entry (graders + overlays: Jenkins-internal, NEVER archived)
#   lab-reports/    verify.json + runtime-id (safe to archive)
# Env: LAB_CACHE_DIR (default ~/.cache/mindforge-lab-verify), LAB_VERIFY_PARALLEL, GIT_COMMIT, BUILD_NUMBER (Jenkins), NODE_NAME, BUILD_AGENT.
set -euo pipefail

command -v docker >/dev/null || { echo "Lab artifacts: 'docker' is not installed on agent ${NODE_NAME:-?} (BUILD_AGENT=${BUILD_AGENT:-?}); install it or set BUILD_AGENT=built-in" >&2; exit 1; }
docker info >/dev/null 2>&1 || { echo "Lab artifacts: the docker daemon is not reachable by the jenkins user on ${NODE_NAME:-?}" >&2; exit 1; }

# Go is fetched (sha256-checked) into ~/.cache/mindforge-go when the one on PATH is older than backend/go.mod.
PATH="$(bash scripts/ensure-go.sh):$PATH"
export PATH

docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
docker build -t mindforge/lab-debug:1 -f lab-images/lab-debug/Dockerfile lab-images
rid="$(docker run --rm --entrypoint cat mindforge/lab-debug:1 /opt/mindforge/RUNTIME_ID | tr -d '[:space:]')"

cache="${LAB_CACHE_DIR:-$HOME/.cache/mindforge-lab-verify}"
mkdir -p "$cache"
rm -rf labset lab-cache-new lab-reports
mkdir -p lab-cache-new lab-reports

(cd backend && go run ./cmd/coursegen blocks verify --parallel "${LAB_VERIFY_PARALLEL:-1}" --artifact ../labset \
  --cache "$cache" --prune --runtime-id "$rid" --report ../lab-reports/verify.json \
  --git-sha "${GIT_COMMIT:-}" --ci-build "${BUILD_NUMBER:-}")

# Every live entry, not just new ones: --prune leaves only this runtime's recipes, and entries written by an earlier
# (failed) build are cache hits now but never reached the built-in agent's cache that 'Check labs' reads.
ls "$cache" | grep -v '[.]tmp-' | while read -r e; do cp -a "$cache/$e" lab-cache-new/; done
echo "$rid" > lab-reports/runtime-id
rm -rf labset
