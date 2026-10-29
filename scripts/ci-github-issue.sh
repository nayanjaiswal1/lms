#!/usr/bin/env bash
# scripts/ci-github-issue.sh — track CI health as ONE GitHub issue labelled "ci-failure":
#   FAILED / UNSTABLE -> open it, or comment on the already-open one (no duplicate issue per failing build)
#   RECOVERED         -> comment and close it
# Env: GITHUB_TOKEN (PAT or fine-grained token with Issues: read/write on the repo), NOTIFY_STATUS, NOTIFY_DURATION,
#      plus Jenkins' JOB_NAME, BUILD_NUMBER, BUILD_URL, GIT_COMMIT. GITHUB_API overrides the API base (tests).
# The repository is taken from the checkout's origin remote. Never fails the build: problems only log.
set -uo pipefail

skip() { echo "ci-github-issue: $* — skipping"; exit 0; }
[[ -n "${GITHUB_TOKEN:-}" ]] || skip "GITHUB_TOKEN not set"

api="${GITHUB_API:-https://api.github.com}"
repo="$(git remote get-url origin 2>/dev/null | sed -E 's#^(https://([^@/]*@)?github\.com/|git@github\.com:)##; s#\.git$##')"
[[ "$repo" =~ ^[^/]+/[^/]+$ ]] || skip "cannot derive owner/repo from origin"

gh_api() { # <method> <path> [json body]
  curl -fsS -m 20 -X "$1" -H "Authorization: Bearer ${GITHUB_TOKEN}" -H 'Accept: application/vnd.github+json' \
    -H 'Content-Type: application/json' ${3:+-d "$3"} "${api}/repos/${repo}${2}"
}
# JSON helper: builds a body from key=value args / extracts the first issue number from a list response (python3 is
# already required on the agents by scripts/ensure-go.sh).
json_body() { python3 -c 'import json,sys; print(json.dumps(dict(a.split("=",1) for a in sys.argv[1:])))' "$@"; }
first_number() { python3 -c 'import json,sys; d=json.load(sys.stdin); print(d[0]["number"] if d else "")'; }

commit_line="${GIT_COMMIT:0:7} $(git log -1 --pretty=%s 2>/dev/null)"
detail="**${NOTIFY_STATUS:-DONE}** — ${JOB_NAME:-build} #${BUILD_NUMBER:-?} (${NOTIFY_DURATION:-?})"$'\n'"Commit: ${commit_line}"$'\n'"Console: ${BUILD_URL:-}console"

open_issue="$(gh_api GET "/issues?labels=ci-failure&state=open&per_page=1" | first_number)" \
  || skip "cannot list issues (token missing Issues access?)"

case "${NOTIFY_STATUS:-}" in
  FAILED|UNSTABLE)
    if [[ -n "$open_issue" ]]; then
      gh_api POST "/issues/${open_issue}/comments" "$(json_body "body=${detail}")" >/dev/null \
        && echo "ci-github-issue: commented on #${open_issue}"
    else
      body="$(python3 -c 'import json,sys; print(json.dumps({"title":sys.argv[1],"body":sys.argv[2],"labels":["ci-failure"]}))' \
        "CI failing: ${JOB_NAME:-build} #${BUILD_NUMBER:-?}" "${detail}"$'\n\n'"Opened by Jenkins; it comments here while the build keeps failing and closes this issue when it is green again.")"
      gh_api POST "/issues" "$body" >/dev/null && echo "ci-github-issue: opened a ci-failure issue"
    fi ;;
  RECOVERED)
    [[ -n "$open_issue" ]] || skip "no open ci-failure issue"
    gh_api POST "/issues/${open_issue}/comments" "$(json_body "body=${detail}")" >/dev/null
    gh_api PATCH "/issues/${open_issue}" '{"state":"closed"}' >/dev/null && echo "ci-github-issue: closed #${open_issue}" ;;
esac
exit 0
