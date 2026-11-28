#!/usr/bin/env bash
# scripts/ci-gh-handshake.sh — Jenkins 'Prepare': has GitHub Actions already proven everything since the last green build?
# The 'ci' workflow runs the same go vet/go test and type-check/lint on every push to master, but its jobs only run for
# what that one commit changed. So `ci-ok` on HEAD is not enough: every commit in <last green>..HEAD that touches
# a backend test input (scripts/backend-test-inputs.re) must have a `backend` job that concluded success, and every one that touches frontend/ a
# successful `frontend` job (ci.yml itself needs both; a skipped job proves nothing). Only GitHub Actions' own check
# runs count. Prints `proven=true` only then; waits up to GH_CI_WAIT_SECS (default 900) for HEAD's `ci-ok`. Any doubt
# (no token, no green sha, rewritten history, API down, missing or failed check, timeout) prints `proven=false` and
# Jenkins runs its own tests, so this can only ever save work, never hide a failure.
# Env: GITHUB_TOKEN (needs Checks: read), JENKINS_HOME, GIT_COMMIT (default HEAD), GITHUB_API (tests),
#      GH_CI_CHECK (default ci-ok).
set -uo pipefail

no() { echo "ci-gh-handshake: $* — running Jenkins' own checks" >&2; echo "proven=false"; exit 0; }
[[ -n "${GITHUB_TOKEN:-}" ]] || no "GITHUB_TOKEN not set"

api="${GITHUB_API:-https://api.github.com}"
repo="$(git remote get-url origin 2>/dev/null | sed -E 's#^(https://([^@/]*@)?github\.com/|git@github\.com:)##; s#\.git$##')"
[[ "$repo" =~ ^[^/]+/[^/]+$ ]] || no "cannot derive owner/repo from origin"
sha="$(git rev-parse --verify -q "${GIT_COMMIT:-HEAD}^{commit}")" || no "cannot resolve the commit to prove"
check="${GH_CI_CHECK:-ci-ok}"
deadline=$(($(date +%s) + ${GH_CI_WAIT_SECS:-900}))

last="$(cat "${JENKINS_HOME:-}/mindforge-last-green-sha" 2>/dev/null)" || no "no last green sha recorded"
git merge-base --is-ancestor "$last" "$sha" 2>/dev/null || no "last green ${last:0:7} is not an ancestor of ${sha:0:7}"
commits="$(git rev-list --first-parent "$last..$sha")" || no "cannot list the commits since ${last:0:7}"
[[ -n "$commits" ]] || no "no commit since the last green build (manual rebuild)"

# "<name> <status> <conclusion>" of the newest run of each check GitHub Actions published for a commit; any other app
# can publish a check called "backend".
runs() {
  curl -fsS -m 20 -H "Authorization: Bearer ${GITHUB_TOKEN}" -H 'Accept: application/vnd.github+json' \
    "${api}/repos/${repo}/commits/$1/check-runs?per_page=100" 2>/dev/null |
    python3 -c 'import json,sys
latest = {}
for c in sorted(json.load(sys.stdin)["check_runs"], key=lambda c: c["id"]):
    if (c.get("app") or {}).get("slug") == "github-actions":
        latest[c["name"]] = "%s %s" % (c["status"], c.get("conclusion"))
for name, state in latest.items():
    print(name, state)'
}
# state_of <runs output> <check name>: "<status> <conclusion>", or "none".
state_of() { awk -v n="$2" '$1 == n { print $2, $3; found = 1 } END { if (!found) print "none" }' <<<"$1"; }

while :; do
  head_runs="$(runs "$sha")" || no "GitHub API unreachable or token lacks Checks access"
  [[ -n "$head_runs" ]] || no "no GitHub Actions check for ${sha:0:7} (workflow not triggered)"
  state="$(state_of "$head_runs" "$check")"
  case "$state" in
    "completed success") break ;;
    completed*) no "GitHub '${check}' is '${state#completed }' for ${sha:0:7}" ;;
  esac
  # 'none' also waits: the check only appears once the jobs it needs have finished.
  [[ $(date +%s) -lt $deadline ]] || no "GitHub '${check}' still ${state%% *} after the wait"
  echo "ci-gh-handshake: GitHub '${check}' is ${state%% *}, waiting" >&2
  sleep 30
done

for c in $commits; do
  files="$(git diff --name-only "$c^1" "$c")" || no "cannot read the changes of ${c:0:7}"
  commit_runs=""
  for job in backend frontend; do
    pattern='^(frontend/|\.github/workflows/ci\.yml$)'
    [[ "$job" == frontend ]] || pattern="$(cat "$(dirname "${BASH_SOURCE[0]}")/backend-test-inputs.re")|^\.github/workflows/ci\.yml\$"
    grep -qE "$pattern" <<<"$files" || continue
    if [[ -z "$commit_runs" ]]; then
      commit_runs="$(runs "$c")" || no "GitHub API unreachable while checking ${c:0:7}"
    fi
    state="$(state_of "$commit_runs" "$job")"
    [[ "$state" == "completed success" ]] || no "'${job}' is '${state}' for ${c:0:7}, which changed its inputs"
  done
done

echo "ci-gh-handshake: GitHub proved every change in ${last:0:7}..${sha:0:7}: skipping duplicate Test/Check" >&2
echo "proven=true"
