#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/import-lab-artifacts.sh — Import a CI-verified labset (platform labs
# built and verified offline by `coursegen blocks verify --artifact`) into an
# environment. See docs/debug-labs.md "Platform labs: CI artifacts".
#
# Usage:
#   bash scripts/import-lab-artifacts.sh --target k8s   DIR   # Jenkins deploy: kubectl exec into deploy/backend
#   bash scripts/import-lab-artifacts.sh --target local DIR   # dev box: go run with backend/.env
#   ... [--ssh USER@HOST]   with --target k8s: run kubectl on another k3s box over SSH (Jenkins with
#                     DEPLOY_TARGET=user@host); the runtime stamp is then read from the lab image
#                     scripts/deploy-remote-k3s.sh built here (localhost:5000/mindforge/lab-debug:1)
#   ... [--assemble-only]   with --from-cache: assemble + validate DIR, then stop before importing
#                     (Jenkins "Check labs" gate, runs before Deploy)
#   ... [--merge-cache DIR]   with --from-cache: first copy DIR (the new verify-cache entries a build
#                     produced) into the cache
#   ... [--partial]   import only DIR's recipes (authoring one recipe; never on a deploy)
#   ... [--from-cache CACHE]   first assemble DIR (new/empty) from a verify cache
#                     with `coursegen blocks verify --artifact DIR --cached-only`
#                     for this environment's runtime id; fails if any platform
#                     recipe is not in CACHE (Jenkins "Import labs")
#   ... [--verify-missing]   with --from-cache: instead of failing, verify the recipes CACHE lacks, here, in
#                     sandboxes of exactly the lab image the stamp was read from (Jenkins "Check labs").
#                     (and "Import labs"). The stamp covers the image's toolchain, so a build agent whose
#                     image has other package versions than the served one cannot vouch for it. Re-tags
#                     mindforge/lab-debug:1.
#
# The expected runtime id is read from THIS environment's lab image with
# `docker run --entrypoint cat` (never by starting a lab pod): the import
# refuses a labset verified against a different grader/renderer.
#
# LAB_IMAGE   Optional. Overrides the lab image to read the stamp from
#             (default: <LABS_IMAGE_REGISTRY>/mindforge/lab-debug:1, the
#             registry taken from the mindforge-config ConfigMap for k8s or
#             backend/.env for local).
# NAMESPACE   Optional. App namespace for --target k8s (default: mindforge).
#
# The labset is secret (graders, fix and cheat overlays): it is streamed to the
# pod over stdin and never written anywhere public.
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
LAB_IMAGE_NAME="mindforge/lab-debug:1"
STAMP_PATH="/opt/mindforge/RUNTIME_ID"
NAMESPACE="${NAMESPACE:-mindforge}"

die() { echo "import-lab-artifacts: $*" >&2; exit 1; }
usage() { die "usage: $0 --target k8s|local [--partial] [--from-cache CACHE] LABSET_DIR"; }

target="" partial="" dir="" from_cache="" merge_cache="" assemble_only="" ssh_host="" verify_missing=""
while [[ $# -gt 0 ]]; do
  case "$1" in
    --target) target="${2:-}"; shift 2 ;;
    --partial) partial="--partial"; shift ;;
    --assemble-only) assemble_only=1; shift ;;
    --verify-missing) verify_missing=1; shift ;;
    --ssh) ssh_host="${2:-}"; shift 2 ;;
    --from-cache) from_cache="${2:-}"; shift 2 ;;
    --merge-cache) merge_cache="${2:-}"; shift 2 ;;
    -*) usage ;;
    *) [[ -z "$dir" ]] || usage; dir="$1"; shift ;;
  esac
done
[[ "$target" == "k8s" || "$target" == "local" ]] || usage
[[ -n "$dir" ]] || usage
[[ -z "$ssh_host" || "$target" == "k8s" ]] || die "--ssh only applies to --target k8s"

# kc runs kubectl here, or on the --ssh host (same kubeconfig path deploy-remote-k3s.sh uses).
kc() {
  if [[ -n "$ssh_host" ]]; then
    ssh -o BatchMode=yes -o ConnectTimeout=10 "$ssh_host" "KUBECONFIG=\$HOME/.kube/config kubectl $*"
  else
    kubectl "$@"
  fi
}
[[ -z "$assemble_only" || -n "$from_cache" ]] || die "--assemble-only needs --from-cache"
[[ -z "$merge_cache" || -n "$from_cache" ]] || die "--merge-cache needs --from-cache"
[[ -z "$verify_missing" || -n "$from_cache" ]] || die "--verify-missing needs --from-cache"
if [[ -n "$merge_cache" ]]; then
  mkdir -p "$from_cache"
  if [[ -d "$merge_cache" ]]; then cp -a "$merge_cache/." "$from_cache/"; fi
fi
[[ -z "$from_cache" || -d "$from_cache" ]] || die "--from-cache $from_cache is not a directory"
command -v docker >/dev/null || die "docker is required to read the lab image's runtime stamp"

if [[ -z "${LAB_IMAGE:-}" ]]; then
  if [[ -n "$ssh_host" ]]; then
    # deploy-remote-k3s.sh builds lab images on THIS host and imports them on the target as
    # localhost:5000/<name>, so the stamp is read from the local copy of that exact image.
    registry="localhost:5000"
  elif [[ "$target" == "k8s" ]]; then
    registry="$(kubectl get configmap mindforge-config -n "$NAMESPACE" -o jsonpath='{.data.LABS_IMAGE_REGISTRY}')"
  else
    # grep, never `source`: an unquoted '&' in backend/.env would background the line.
    registry="$(grep -m1 '^LABS_IMAGE_REGISTRY=' "$PROJECT_ROOT/backend/.env" | cut -d= -f2- || true)"
  fi
  LAB_IMAGE="${registry:+${registry}/}${LAB_IMAGE_NAME}"
fi

runtime_id="$(docker run --rm --pull missing --entrypoint cat "$LAB_IMAGE" "$STAMP_PATH" | tr -d '[:space:]')"
[[ -n "$runtime_id" ]] || die "$LAB_IMAGE carries no runtime stamp at $STAMP_PATH"

if [[ -n "$from_cache" ]]; then
  mkdir -p "$dir"
  dir="$(cd "$dir" && pwd)"
  from_cache="$(cd "$from_cache" && pwd)"
  checker="$(bash "$PROJECT_ROOT/scripts/checker-id.sh")"
  mode=(--cached-only)
  if [[ -n "$verify_missing" ]]; then
    # coursegen runs recipes in mindforge/lab-debug:1: point that tag at the image the stamp came from.
    docker tag "$LAB_IMAGE" "$LAB_IMAGE_NAME"
    docker network inspect mindforge-labs >/dev/null 2>&1 || docker network create mindforge-labs >/dev/null
    mode=(--parallel 1)
  fi
  (cd "$PROJECT_ROOT/backend" && go run ./cmd/coursegen blocks verify --artifact "$dir" --cache "$from_cache" \
     "${mode[@]}" --prune --runtime-id "$runtime_id" --checker-id "$checker")
fi
[[ -f "$dir/manifest.json" ]] || die "$dir is not a labset (no manifest.json)"
dir="$(cd "$dir" && pwd)"
if [[ -n "$assemble_only" ]]; then
  echo "import-lab-artifacts: $dir complete for lab runtime ${runtime_id:0:12} (assemble-only, nothing imported)"
  exit 0
fi
echo "import-lab-artifacts: $dir -> $target (lab runtime ${runtime_id:0:12} from $LAB_IMAGE)"

if [[ "$target" == "k8s" ]]; then
  tar -C "$dir" -cf - . |
    kc exec -i -n "$NAMESPACE" deploy/backend -- /app/coursegen blocks import --expect-runtime-id "$runtime_id" $partial -
  # Publish the labset to this environment's private bucket so POST /api/admin/lab-authoring/labset/import
  # can re-import it into any database that shares the bucket (dev-k3s, a rebuilt DB). Never a partial set.
  if [[ -z "$partial" ]]; then
    tar -C "$dir" -cf - . | kc exec -i -n "$NAMESPACE" deploy/backend -- /app/coursegen blocks publish-labset -
  fi
else
  cd "$PROJECT_ROOT/backend"
  go run ./cmd/coursegen blocks import --expect-runtime-id "$runtime_id" $partial "$dir"
fi
