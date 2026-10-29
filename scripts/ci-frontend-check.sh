#!/usr/bin/env bash
# scripts/ci-frontend-check.sh — Jenkins 'Frontend / Check': install, then type-check and lint in parallel,
# inside a throwaway bun container. Run from the repo root on the build agent (needs Docker).
# A host cache dir (user-owned, unlike a named volume) keeps bun's package cache between runs.
set -euo pipefail

cache="$HOME/.cache/mindforge-bun-cache"
mkdir -p "$cache"
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/frontend:/app" -v "$cache:/bun-cache" -w /app \
  -e HOME=/tmp -e BUN_INSTALL_CACHE_DIR=/bun-cache \
  oven/bun:1.3.14 sh -c '
    bun install --frozen-lockfile
    rc=0
    bun run type-check & t=$!
    bun run lint & l=$!
    wait $t || rc=1   # both jobs finish so a failing type-check still shows the lint output
    wait $l || rc=1
    exit $rc'
