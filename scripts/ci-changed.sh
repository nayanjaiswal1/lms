#!/usr/bin/env bash
# scripts/ci-changed.sh — Jenkins 'Prepare': what changed since the last green build (the sha in
# $JENKINS_HOME/mindforge-last-green-sha, written by the pipeline's post-success step). Prints KEY=true|false lines:
#   backend    something backend tests read (scripts/backend-test-inputs.re) or the Jenkinsfile changed, so 'Backend / Test' must run
#   bundles    what 'Bundle verify' reads changed (bundles, lab images, mf verifier and its checker id inputs, its
#              scripts); 'Lab runtime' (scripts/ci-lab-runtime.sh) also forces it when the verified-images record is stale
#   frontend   frontend/ changed, so 'Frontend / Check' must run
#   labs       content/, lab-images/, lab recipes or the lab/bundle scripts changed, so 'Lab artifacts' must run
#   content    anything the lab/content release stages publish changed (labs, bundles, fixtures, their scripts)
#   monitoring the monitoring stack's config changed, so 'Monitoring' must run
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

out backend has "$(cat "$(dirname "${BASH_SOURCE[0]}")/backend-test-inputs.re")|^Jenkinsfile\$"
out labs has '^(content/|lab-images/|backend/(go\.(mod|sum)$|internal/(labs|labblock|labbuild|labimages|labkinds|labauthor|contentpipeline)/|cmd/(mf|coursegen)/|db/fixtures/lab-blocks)|scripts/(checker-id|ci-lab-artifacts|ci-bundle-verify|lib-lab-images|lab-verify-local|import-lab-artifacts|ensure-go)\.sh$|Jenkinsfile$)'
out bundles has '^(content/|lab-images/|backend/(go\.(mod|sum)$|internal/(labs|labblock|labbuild|labimages|labkinds|labauthor|contentpipeline)/|cmd/(mf|coursegen)/)|scripts/(checker-id|ci-bundle-verify|lib-lab-images|ensure-go)\.sh$)'
out frontend has '^(frontend/|scripts/ci-frontend-check\.sh$|Jenkinsfile$)'

# Never skip a release commit: it must be tagged, deployed and named.
release=false
git log -1 --pretty=%s | grep -qE '^chore(\(.*\))?: release ' && release=true
[[ -z "$(git tag --points-at HEAD 'v*')" ]] || release=true
# A release publishes and applies everything.
either() { [[ "$release" == true ]] || has "$1"; }
out content either '^(content/|lab-images/|backend/(go\.(mod|sum)$|internal/(labs|labblock|labbuild|labimages|labkinds|labauthor|contentpipeline)/|cmd/(mf|coursegen)/|db/fixtures/)|scripts/(checker-id|ci-lab-[a-z]+|ci-bundle-verify|lib-lab-images|lab-verify-local|import-lab-artifacts|push-lab-images|db-seed-courses|content-publish|ensure-go)\.sh$|Jenkinsfile$)'
out monitoring either '^(k8s/local-cluster-setup/monitoring/|scripts/setup-monitoring\.sh$|Jenkinsfile$)'
docs_only=false
if [[ "$files" != ALL && "$release" == false ]] && ! grep -qvE '^(docs/|\.github/|\.claude/|[^/]+\.md$)' <<<"$files"; then docs_only=true; fi
echo "docs_only=$docs_only"
