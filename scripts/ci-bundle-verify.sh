#!/usr/bin/env bash
# scripts/ci-bundle-verify.sh — `mf verify` for every first-party content bundle (content/bundles/<slug>).
# Run from the repo root on a host with Docker (the Jenkins check node, or a dev machine); Go is fetched on demand.
# Writes OUT_DIR/<slug>.json (default bundle-verify/), the attestation `mf publish --verify-result OUT_DIR` reads.
# Container labs run in network-less sandboxes; recipe and code labs are skipped by the verifier and stay covered by
# the platform lab stages (Lab artifacts / Check labs). Every course runs even after one fails;
# the script then exits 1 naming the failed ones, so one run shows every problem.
# Lab images: every image a bundle manifest names (`mf images`), plus lab-debug (platform recipes run in it), is
# resolved by scripts/lib-lab-images.sh (built only when its inputs changed) and the labs run on that image id. Only
# when EVERY bundle passed are those ids written to
# VERIFIED_IMAGES_FILE (default ~/.cache/mindforge-verified-lab-images): scripts/push-lab-images.sh pushes exactly them,
# and `mf publish --served-images` refuses results from any other image.
# BUNDLE_VERIFY_CACHE=<dir> (default ~/.cache/mindforge-bundle-verify; set empty to disable): each passed lab is kept
# per its own content + image id + runtime class + checker id (scripts/checker-id.sh), so only affected labs re-run.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/kit-env.sh"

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
for name in $(printf '%s\n' $needed mindforge/lab-debug:1 | LC_ALL=C sort -u); do
  started=$SECONDS
  id="$(lab_image_resolve "$name")"
  printf '%s %s\n' "$name" "$id" >>"$ids"
  echo "bundle verify: image $name is $id ($((SECONDS - started))s)"
done

failed=()
for dir in content/bundles/*/; do
  slug="$(basename "$dir")"
  echo "bundle verify: $slug"
  started=$SECONDS
  if ! "$out/.mf" verify --in "$dir" --out "$out/$slug.json" --image-ids "$ids" \
    ${BUNDLE_VERIFY_CACHE:+--cache "$BUNDLE_VERIFY_CACHE" --checker-id "$checker"}; then
    failed+=("$slug")
    echo "bundle verify: $slug FAILED" >&2
  fi
  echo "bundle verify: $slug done in $((SECONDS - started))s"
done

if ((${#failed[@]})); then
  echo "bundle verify: ${#failed[@]} failed: ${failed[*]}" >&2
  exit 1
fi

mkdir -p "$(dirname "$record")"
{
  lab_record_header
  cat "$ids"
} >"$record.tmp"
mv "$record.tmp" "$record"
echo "bundle verify: recorded the verified image ids in $record"
