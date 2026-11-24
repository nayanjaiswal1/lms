#!/usr/bin/env bash
# scripts/ci-bundle-verify.sh — `mf verify` for every first-party content bundle (content/bundles/<slug>).
# Run from the repo root on a host with Docker (the Jenkins check node, or a dev machine); Go is fetched on demand.
# Writes OUT_DIR/<slug>.json (default bundle-verify/), the attestation `mf publish --verify-result OUT_DIR` reads.
# Container labs run in network-less sandboxes; recipe and code labs are skipped by the verifier and stay covered by
# the platform lab stages (Lab artifacts / Check labs). Stops at the first failing course.
# Lab images: every image a bundle lab names is built here (docker's layer cache makes an unchanged one a no-op), so the
# verified runtime is exactly lab-images/ at this commit.
# BUNDLE_VERIFY_CACHE=<dir> (default ~/.cache/mindforge-bundle-verify; set empty to disable): passed results are kept per
# bundle digest + runtime, and each passed lab per its own content + runtime (mf verify --cache), so only edited labs re-run.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

BUNDLE_VERIFY_CACHE="${BUNDLE_VERIFY_CACHE-$HOME/.cache/mindforge-bundle-verify}"
out="${1:-${OUT_DIR:-bundle-verify}}"
command -v docker >/dev/null || { echo "bundle verify: 'docker' is not installed on ${NODE_NAME:-this host}" >&2; exit 1; }
docker info >/dev/null 2>&1 || { echo "bundle verify: the docker daemon is not reachable" >&2; exit 1; }
PATH="$(bash scripts/ensure-go.sh):$PATH"
export PATH

# shellcheck source=lib-lab-images.sh
source scripts/lib-lab-images.sh
for spec in "${LAB_IMAGE_SPECS[@]}"; do
  IFS='|' read -r dockerfile name context <<<"$spec"
  if grep -rqFx --include=lab.yaml -- "environment: $name" content/bundles; then
    docker build -q -t "$name" -f "$dockerfile" "$context" >/dev/null
  fi
done

docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
rm -rf "$out"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
(cd backend && go build -o "$out/.mf" ./cmd/mf)
trap 'rm -f "$out/.mf"' EXIT
for dir in content/bundles/*/; do
  slug="$(basename "$dir")"
  echo "bundle verify: $slug"
  "$out/.mf" verify --in "$dir" --out "$out/$slug.json" ${BUNDLE_VERIFY_CACHE:+--cache "$BUNDLE_VERIFY_CACHE"}
done
