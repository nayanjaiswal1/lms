#!/usr/bin/env bash
# scripts/ci-changed.sh — Jenkins 'Prepare': what changed since the last green build (the sha in
# $JENKINS_HOME/mindforge-last-green-sha, written by the pipeline's post-success step). Prints KEY=true|false lines:
#   backend    backend/ or content/ changed (tests read content/bundles), so 'Backend / Test' must run
#   bundles    what 'Bundle verify' reads (bundles, lab images, mf verifier and its checker id inputs, its scripts)
#              changed, or the verified-images record (VERIFIED_IMAGES_FILE) is not for this lab-images/ tree
#   frontend   frontend/ changed, so 'Frontend / Check' must run
#   labs       content/, lab-images/, lab recipes or the lab/bundle scripts changed, so 'Lab artifacts' must run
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
out labs has '^(content/|lab-images/|backend/(go\.(mod|sum)$|internal/(labs|labblock|labbuild|labimages|labkinds|labauthor|contentpipeline)/|cmd/(mf|coursegen)/|db/fixtures/lab-blocks)|scripts/(checker-id|ci-lab-artifacts|ci-bundle-verify|lib-lab-images|lab-verify-local|import-lab-artifacts|ensure-go)\.sh$|Jenkinsfile$)'
# 'Lab images' pushes only recorded ids, so a missing or stale record (first build, aborted verify) forces a verify.
record="${VERIFIED_IMAGES_FILE:-$JENKINS_HOME/mindforge-verified-lab-images}"
needs_bundle_verify() {
  has '^(content/|lab-images/|backend/(go\.(mod|sum)$|internal/(labs|labblock|labbuild|labimages|labkinds|labauthor|contentpipeline)/|cmd/mf/)|scripts/(checker-id|ci-bundle-verify|lib-lab-images|ensure-go)\.sh$)' ||
    [[ "$(head -n1 "$record" 2>/dev/null)" != "# lab-images $(git rev-parse HEAD:lab-images)" ]]
}
out bundles needs_bundle_verify
out frontend has '^(frontend/|scripts/ci-frontend-check\.sh$|Jenkinsfile$)'

# Never skip a release commit: it must be tagged, deployed and named.
release=false
git log -1 --pretty=%s | grep -qE '^chore(\(.*\))?: release ' && release=true
[[ -z "$(git tag --points-at HEAD 'v*')" ]] || release=true
docs_only=false
if [[ "$files" != ALL && "$release" == false ]] && ! grep -qvE '^(docs/|\.github/|\.claude/|[^/]+\.md$)' <<<"$files"; then docs_only=true; fi
echo "docs_only=$docs_only"
