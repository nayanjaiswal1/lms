#!/usr/bin/env bash
# scripts/ci-frontend-check.sh — Jenkins 'Frontend / Check': install, type-check and lint in parallel, then the tests,
# inside a throwaway bun container. Run from the repo root on the build agent (needs Docker).
# A host cache dir (user-owned, unlike a named volume) keeps bun's package cache between runs.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/kit-env.sh"

cache="$HOME/.cache/mindforge-bun-cache"
mkdir -p "$cache"
# A crash or full disk mid-install leaves zero-byte files in bun's cache and in node_modules (seen: 18k empty files, lint then fails
# with "Cannot find package"). No healthy package ships an empty package.json, so one means the cache cannot be trusted: start clean.
if [ -n "$(find "$cache" -name package.json -size 0 -print -quit)" ]; then
  echo "bun cache holds empty package.json files (interrupted install): clearing the cache and node_modules"
  rm -rf "${cache:?}"/* "$PWD/frontend/node_modules"
fi
# The stock bun image has no git/ssh, which the @nayanjaiswal1/kit git dependency needs: build (once, cached) a thin layer on top.
image=mindforge-ci-bun:1.3.14
docker image inspect "$image" >/dev/null 2>&1 || printf '%s\n' 'FROM oven/bun:1.3.14' \
  'RUN apt-get update && apt-get install -y --no-install-recommends git openssh-client && rm -rf /var/lib/apt/lists/*' |
  docker build -q -t "$image" - >/dev/null
kit=()
if [[ -n "$KIT_KEY_FILE" ]]; then
  # ssh refuses to run for a uid with no passwd entry ("No user exists for uid 1001"): lend it the host's.
  kit=(-v /etc/passwd:/etc/passwd:ro -v /etc/group:/etc/group:ro
    -v "$KIT_KEY_FILE:/kit/key:ro" -v "$PWD/scripts/github_known_hosts:/kit/known_hosts:ro"
    -e "GIT_SSH_COMMAND=ssh -i /kit/key -o IdentitiesOnly=yes -o UserKnownHostsFile=/kit/known_hosts")
fi
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/frontend:/app" -v "$cache:/bun-cache" -w /app \
  -e HOME=/tmp -e BUN_INSTALL_CACHE_DIR=/bun-cache "${kit[@]}" \
  "$image" sh -c '
    bun install --frozen-lockfile
    rm -f tsconfig.tsbuildinfo   # git-ignored, so it survives checkouts: a stale one made tsc report false errors (build 288)
    rc=0
    bun run type-check & t=$!
    bun run lint & l=$!
    wait $t || rc=1   # both jobs finish so a failing type-check still shows the lint output
    wait $l || rc=1
    bun run test || rc=1
    exit $rc'
