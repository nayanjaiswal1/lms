#!/usr/bin/env bash
# scripts/ci-bundle-verify.sh — `mf verify` for every first-party content bundle (content/bundles/<slug>).
# Run from the repo root on a host with Docker (the Jenkins check node, or a dev machine); Go is fetched on demand.
# Writes OUT_DIR/<slug>.json (default bundle-verify/), the attestation `mf publish --verify-result OUT_DIR` reads.
# Container labs run in network-less sandboxes; recipe and code labs are skipped by the verifier and stay covered by
# the platform lab stages (Lab artifacts / Check labs). Stops at the first failing course.
# Lab images: every image a bundle manifest names (`mf images`) is built here (docker's layer cache makes an unchanged
# one a no-op) and the labs run on that build's image id. Only when EVERY bundle passed are those ids written to
# VERIFIED_IMAGES_FILE (default ~/.cache/mindforge-verified-lab-images): scripts/push-lab-images.sh pushes exactly them,
# and `mf publish --served-images` refuses results from any other image.
# BUNDLE_VERIFY_CACHE=<dir> (default ~/.cache/mindforge-bundle-verify; set empty to disable): each passed lab is kept
# per its own content + image id + runtime class + checker id (scripts/checker-id.sh), so only affected labs re-run.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

BUNDLE_VERIFY_CACHE="${BUNDLE_VERIFY_CACHE-$HOME/.cache/mindforge-bundle-verify}"
record="${VERIFIED_IMAGES_FILE:-$HOME/.cache/mindforge-verified-lab-images}"
out="${1:-${OUT_DIR:-bundle-verify}}"
command -v docker >/dev/null || { echo "bundle verify: 'docker' is not installed on ${NODE_NAME:-this host}" >&2; exit 1; }
docker info >/dev/null 2>&1 || { echo "bundle verify: the docker daemon is not reachable" >&2; exit 1; }
PATH="$(bash scripts/ensure-go.sh):$PATH"
export PATH

docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
rm -rf "$out"
mkdir -p "$out"
out="$(cd "$out" && pwd)"
ids="$out/.images"
trap 'rm -f "$out/.mf" "$ids"' EXIT
(cd backend && go build -o "$out/.mf" ./cmd/mf)
checker="$(bash scripts/checker-id.sh)"
echo "bundle verify: checker id $checker"

# shellcheck source=lib-lab-images.sh
source scripts/lib-lab-images.sh
needed="$("$out/.mf" images --bundles content/bundles)"
: >"$ids"
for name in $needed; do
  found=""
  for spec in "${LAB_IMAGE_SPECS[@]}"; do
    IFS='|' read -r dockerfile image context <<<"$spec"
    [[ "$image" == "$name" ]] || continue
    found=1
    started=$SECONDS
    id="$(docker build -q -t "$name" -f "$dockerfile" "$context")"
    printf '%s %s\n' "$name" "$id" >>"$ids"
    echo "bundle verify: image $name is $id ($((SECONDS - started))s)"
  done
  [[ -n "$found" ]] || { echo "bundle verify: a bundle lab needs $name, which scripts/lib-lab-images.sh does not list" >&2; exit 1; }
done

for dir in content/bundles/*/; do
  slug="$(basename "$dir")"
  echo "bundle verify: $slug"
  started=$SECONDS
  "$out/.mf" verify --in "$dir" --out "$out/$slug.json" --image-ids "$ids" \
    ${BUNDLE_VERIFY_CACHE:+--cache "$BUNDLE_VERIFY_CACHE" --checker-id "$checker"}
  echo "bundle verify: $slug done in $((SECONDS - started))s"
done

mkdir -p "$(dirname "$record")"
{
  echo "# lab-images $(git rev-parse HEAD:lab-images)"
  cat "$ids"
} >"$record.tmp"
mv "$record.tmp" "$record"
echo "bundle verify: recorded the verified image ids in $record"
