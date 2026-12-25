#!/usr/bin/env bash
# scripts/ci-lab-runtime.sh — which lab images this build is about. Runs on the k3s host (the one that serves them),
# from the repo root.
#
#   (no argument)  before any lab is verified: resolves the lab-debug image recipes run in (built
#                  only when its inputs changed) and prints KEY=value lines:
#                    layers=<hash>              filesystem identity ci-lab-artifacts.sh must verify on (LAB_DEBUG_LAYERS)
#                    bundles_stale=true|false   ci-bundle-verify.sh must run: the verified-images record is missing, is for
#                                               other lab-images/ or content/bundles trees, or names an image that is
#                                               no longer the one for its inputs
#                    labs_missing=true|false    ci-lab-artifacts.sh must run: LAB_VERIFY_CACHE lacks a verified recipe for
#                                               this image
#   recorded       before a deploy: fails unless push-lab-images.sh can push every recorded image later
#                  (record current; each id in local docker or already served), then prints the recorded lab-debug id.
# Env: VERIFIED_IMAGES_FILE, LAB_VERIFY_CACHE (no argument only), LAB_IMAGE_STATE_DIR, REGISTRY.
set -euo pipefail
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=lib-lab-images.sh
source "${SCRIPT_DIR}/lib-lab-images.sh"
record="${VERIFIED_IMAGES_FILE:?VERIFIED_IMAGES_FILE is not set}"
debug_image="mindforge/lab-debug:1"
die() {
  echo "ci-lab-runtime: $*" >&2
  exit 1
}

if [[ "${1:-}" == recorded ]]; then
  lab_record_current "$record" || die "$record is missing or not for this commit's lab-images/ and content/bundles trees: run scripts/ci-bundle-verify.sh"
  debug=""
  while read -r name id <&3; do
    [[ -n "$name" && "$name" != \#* ]] || continue
    if ! docker image inspect "$id" &>/dev/null; then
      ref="${REGISTRY:-localhost:5000}/$name"
      served="$(lab_image_served_id "$ref")" || die "cannot check $name"
      [[ "$served" == "$id" ]] || die "the verified $name ($id) is neither in local docker nor served: run scripts/ci-bundle-verify.sh"
      docker pull -q "$ref" >/dev/null || die "cannot pull $ref"
    fi
    if [[ "$name" == "$debug_image" ]]; then debug="$id"; fi
  done 3<"$record"
  [[ -n "$debug" ]] || die "$record names no $debug_image"
  echo "$debug"
  exit 0
fi
[[ -z "${1:-}" ]] || die "unknown argument '$1'"

debug="$(lab_image_resolve "$debug_image")"
layers="$(lab_image_layers "$debug")"
echo "layers=$layers"

stale=false
if lab_record_current "$record"; then
  while read -r name id <&3; do
    [[ -n "$name" && "$name" != \#* ]] || continue
    resolved="$(lab_image_resolve "$name")" || resolved=""
    [[ "$resolved" == "$id" ]] || stale=true
  done 3<"$record"
else
  stale=true
fi
echo "bundles_stale=$stale"

# The same assembly `import-lab-artifacts.sh --assemble-only` does later, so "missing" means exactly what that gate would refuse.
cache="${LAB_VERIFY_CACHE:?LAB_VERIFY_CACHE is not set}"
mkdir -p "$cache"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
missing=false
LAB_IMAGE="$debug" bash "${SCRIPT_DIR}/import-lab-artifacts.sh" --target k8s --from-cache "$cache" --assemble-only "$tmp/labset" >&2 || missing=true
echo "labs_missing=$missing"
