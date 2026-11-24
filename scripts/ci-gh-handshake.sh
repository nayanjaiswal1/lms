#!/usr/bin/env bash
# scripts/ci-gh-handshake.sh — Jenkins 'Prepare': has GitHub Actions already proven this exact commit?
# The 'ci' workflow runs the same go vet/go test and type-check/lint on every push to master, so Jenkins asks GitHub for the
# `ci-ok` check of $GIT_COMMIT (HEAD) instead of repeating them. Prints `proven=true` only when that check succeeded; waits up to
# GH_CI_WAIT_SECS (default 900) while it is still queued/running. Anything else (no token, API down, check missing, failed,
# timeout) prints `proven=false` and Jenkins runs its own tests, so this can only ever save work, never hide a failure.
# Env: GITHUB_TOKEN (needs Checks: read), GIT_COMMIT (default HEAD), GITHUB_API (tests), GH_CI_CHECK (default ci-ok).
set -uo pipefail

no() { echo "ci-gh-handshake: $* — running Jenkins' own checks" >&2; echo "proven=false"; exit 0; }
[[ -n "${GITHUB_TOKEN:-}" ]] || no "GITHUB_TOKEN not set"

api="${GITHUB_API:-https://api.github.com}"
repo="$(git remote get-url origin 2>/dev/null | sed -E 's#^(https://([^@/]*@)?github\.com/|git@github\.com:)##; s#\.git$##')"
[[ "$repo" =~ ^[^/]+/[^/]+$ ]] || no "cannot derive owner/repo from origin"
sha="${GIT_COMMIT:-$(git rev-parse HEAD)}"
check="${GH_CI_CHECK:-ci-ok}"
deadline=$(( $(date +%s) + ${GH_CI_WAIT_SECS:-900} ))

while :; do
  # "none" = no such check yet; otherwise "<status> <conclusion>" of the newest run of it.
  state="$(curl -fsS -m 20 -H "Authorization: Bearer ${GITHUB_TOKEN}" -H 'Accept: application/vnd.github+json' \
    "${api}/repos/${repo}/commits/${sha}/check-runs?check_name=${check}" 2>/dev/null \
    | python3 -c 'import json,sys; r=json.load(sys.stdin)["check_runs"]; r.sort(key=lambda c:c["id"]); print("none" if not r else r[-1]["status"]+" "+str(r[-1]["conclusion"]))')" \
    || no "GitHub API unreachable or token lacks Checks access"
  case "$state" in
    "completed success") echo "ci-gh-handshake: GitHub '${check}' passed for ${sha:0:7}: skipping duplicate Test/Check" >&2; echo "proven=true"; exit 0 ;;
    completed*) no "GitHub '${check}' is '${state#completed }' for ${sha:0:7}" ;;
    none)       no "no '${check}' check for ${sha:0:7} (workflow not triggered)" ;;
  esac
  [[ $(date +%s) -lt $deadline ]] || no "GitHub '${check}' still ${state%% *} after the wait"
  echo "ci-gh-handshake: GitHub '${check}' is ${state%% *}, waiting" >&2
  sleep 30
done
