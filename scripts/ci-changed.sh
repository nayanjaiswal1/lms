#!/usr/bin/env bash
# scripts/ci-changed.sh — Jenkins 'Prepare': what changed since the last green build (the sha in
# $JENKINS_HOME/mindforge-last-green-sha, written by the pipeline's post-success step). Prints KEY=true|false lines:
#   backend    backend/ or content/ changed (coursegen tests read content/), so 'Backend / Test' must run
#   frontend   frontend/ changed, so 'Frontend / Check' must run
#   docs_only  every changed file is docs/CI config with no runtime effect, so the whole build can be skipped
# No recorded green sha, an unknown sha (force-push) or an empty diff (manual rebuild) means everything runs.
# Run from the repo root.
set -euo pipefail

state="${JENKINS_HOME:?JENKINS_HOME is not set}/mindforge-last-green-sha"
last="$(cat "$state" 2>/dev/null || true)"
files=ALL
if [[ -n "$last" ]] && git cat-file -e "${last}^{commit}" 2>/dev/null; then
  files="$(git diff --name-only "$last" HEAD)"
  [[ -n "$files" ]] || files=ALL
fi

has() { [[ "$files" == ALL ]] || grep -qE "$1" <<<"$files"; }
out() { if "${@:2}"; then echo "$1=true"; else echo "$1=false"; fi; }

out backend has '^(backend/|content/|Jenkinsfile$)'
out frontend has '^(frontend/|scripts/ci-frontend-check\.sh$|Jenkinsfile$)'

# Never skip a release commit: it must be tagged, deployed and named.
release=false
git log -1 --pretty=%s | grep -qE '^chore(\(.*\))?: release ' && release=true
[[ -z "$(git tag --points-at HEAD 'v*')" ]] || release=true
docs_only=false
if [[ "$files" != ALL && "$release" == false ]] && ! grep -qvE '^(docs/|\.github/|\.claude/|[^/]+\.md$)' <<<"$files"; then docs_only=true; fi
echo "docs_only=$docs_only"
