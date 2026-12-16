#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/push-lab-images.sh — Build every lab-images/* Dockerfile and push it
# to a registry, so the Kubernetes runtime pulls lab sandbox images normally
# instead of needing a manual `docker save | k3s ctr images import` after
# every build (the fragile step that broke when mindforge/lab-k8s:1.31 was
# added but never wired into that import loop — see docs/local-k3s-dev.md).
#
# Usage:
#   VERIFIED_IMAGES_FILE=<record> bash scripts/push-lab-images.sh   # Jenkins: push what the labs were verified on
#   bash scripts/push-lab-images.sh --bootstrap          # fresh host: push only the tags the registry does not serve yet
#   bash scripts/push-lab-images.sh --unverified         # dev box: build this checkout and OVERWRITE every tag
#   REGISTRY=ghcr.io/youruser bash scripts/push-lab-images.sh       # another registry: build and push every image
#
# REGISTRY   Optional. Any registry the cluster's nodes can pull from
#            (a private registry, ghcr.io/youruser, docker.io/youruser, ...).
#            Defaults to "localhost:5000" — a throwaway `registry:2` container
#            this script starts itself (idempotent) — for local k3s dev with
#            zero external account/credentials needed.
#
# localhost:5000 is what students' labs are pulled from on the production host, so nothing unverified reaches it by
# default: without a record the script refuses unless --bootstrap (never overwrites a tag) or --unverified is given.
#
# After this, set LABS_IMAGE_REGISTRY="$REGISTRY" wherever the backend runs
# (backend/.env for native hybrid dev, or the k8s overlay's ConfigMap patch
# for an in-cluster backend) — see ENV_VARS.md "LABS_IMAGE_REGISTRY". The
# backend classifies against the bare image name (LABS_IMAGE_PROFILES,
# content frontmatter) regardless of registry; only the Pod's pulled image
# gains the "<registry>/" prefix (runtime_kubernetes.go, qualifyImage).
#
# VERIFIED_IMAGES_FILE  The record scripts/ci-bundle-verify.sh wrote after every bundle passed; it must belong to this
#            commit's lab-images/ and content/bundles trees. A listed image is never built here: the recorded id is
#            pushed and the registry must then serve exactly it. An unlisted image (no lab verifies it) keeps its
#            served tag unless its inputs changed since that tag was pushed (LAB_IMAGE_STATE_DIR); a tag served
#            before that state existed is adopted as it is.
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$PROJECT_ROOT"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info()    { echo -e "${BLUE}[INFO]${NC}  $*"; }
success() { echo -e "${GREEN}[OK]${NC}    $*"; }
warn()    { echo -e "${YELLOW}[WARN]${NC}  $*"; }
error()   { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

command -v docker &>/dev/null || error "docker is not installed."

REGISTRY="${REGISTRY:-localhost:5000}"
USING_LOCAL_DEFAULT=false
case "$REGISTRY" in localhost:5000 | 127.0.0.1:5000 | 0.0.0.0:5000) USING_LOCAL_DEFAULT=true ;; esac

case "${1:-}" in
  "") mode="" ;;
  --bootstrap) mode=bootstrap ;;
  --unverified) mode=unverified ;;
  *) error "unknown argument '$1' (--bootstrap or --unverified)" ;;
esac
if [[ -n "${VERIFIED_IMAGES_FILE:-}" ]]; then
  [[ -z "$mode" ]] || error "--$mode does not combine with VERIFIED_IMAGES_FILE"
  mode=verified
elif [[ -z "$mode" ]]; then
  [[ "$USING_LOCAL_DEFAULT" == false ]] ||
    error "refusing to overwrite the lab images on ${REGISTRY} (what students run) without a verified-images record: use --bootstrap on a fresh host (pushes only missing tags) or --unverified on a dev box."
  mode=unverified
fi

if [[ "$USING_LOCAL_DEFAULT" == true ]]; then
  if docker ps --format '{{.Names}}' | grep -qx mindforge-local-registry; then
    info "Local registry container already running."
  elif systemctl is-enabled mindforge-local-registry &>/dev/null; then
    # setup-k3s-local.sh installed the systemd unit — it owns this container
    # (recreates it on crash/removal/reboot). Start it rather than racing it
    # with a second, unmanaged `docker run` of the same name.
    info "Starting mindforge-local-registry via systemd..."
    sudo systemctl start mindforge-local-registry
  elif docker ps -a --format '{{.Names}}' | grep -qx mindforge-local-registry; then
    info "Starting existing local registry container..."
    docker start mindforge-local-registry >/dev/null
  else
    warn "No systemd unit found (see scripts/setup-k3s-local.sh) — starting a plain docker container instead. It won't survive a 'docker rm'; re-run scripts/setup-k3s-local.sh to install the self-healing systemd unit."
    docker run -d --restart=always -p 127.0.0.1:5000:5000 -v mindforge-registry-data:/var/lib/registry --name mindforge-local-registry registry:2 >/dev/null
  fi
  success "Local registry ready at ${REGISTRY}."

  # k3s's containerd refuses plain-HTTP registries unless told to trust one —
  # scripts/setup-k3s-local.sh writes this; just verify it's in place so a
  # push here doesn't silently produce images the cluster can't pull.
  # world-readable (root:root 644 under a 755 dir) — plain test, no sudo
  # needed, and sudo here would block forever on a password prompt when run
  # non-interactively (no TTY to answer it).
  if command -v k3s &>/dev/null && [[ ! -f /etc/rancher/k3s/registries.yaml ]]; then
    warn "k3s has no /etc/rancher/k3s/registries.yaml — pulls from ${REGISTRY} will fail with an HTTPS error until scripts/setup-k3s-local.sh has been (re-)run."
  fi
fi

# shellcheck source=lib-lab-images.sh
source "${SCRIPT_DIR}/lib-lab-images.sh"

declare -A verified=()
if [[ "$mode" == verified ]]; then
  lab_record_current "$VERIFIED_IMAGES_FILE" ||
    error "$VERIFIED_IMAGES_FILE is missing or was recorded for another lab-images/ or content/bundles tree: run a full (manual) build so 'Bundle verify' records the images again."
  while read -r name id; do
    [[ -z "$name" || "$name" == \#* ]] || verified["$name"]="$id"
  done <"$VERIFIED_IMAGES_FILE"
fi

pushed=0

# push_id <id> <target> <served now>: makes <target> (local tag and registry) the image <id>.
push_id() {
  if docker image inspect "$1" &>/dev/null; then
    docker tag "$1" "$2"
    if [[ "$3" != "$1" ]]; then
      info "Pushing ${2} (${1})..."
      docker push "$2"
      pushed=$((pushed + 1))
    fi
  elif [[ "$3" == "$1" ]]; then
    # Pruned locally but served: later stages read the lab-debug stamp through this local tag, so pull it back.
    docker pull -q "$2" >/dev/null
  else
    error "$2 serves ${3:-nothing}, but the labs were verified on $1, which is not in local docker: run a full (manual) build."
  fi
  local got
  got="$(lab_image_served_id "$2")" || error "cannot confirm what $2 serves."
  [[ "$got" == "$1" ]] || error "$2 serves ${got:-nothing} after the push, expected $1."
}

for spec in "${LAB_IMAGE_SPECS[@]}"; do
  IFS='|' read -r dockerfile name context <<<"$spec"
  target="${REGISTRY}/${name}"
  if [[ "$mode" == unverified ]]; then
    info "Building ${name} (${dockerfile})..."
    docker build -t "$target" -f "$dockerfile" "$context"
    info "Pushing ${target}..."
    docker push "$target"
    pushed=$((pushed + 1))
  else
    now="$(lab_image_served_id "$target")" || error "stopping: the registry state of ${target} is unknown."
    if [[ "$mode" == bootstrap && -n "$now" ]]; then
      info "${target} is already served; --bootstrap never overwrites it."
      continue
    fi
    inputs="$(lab_image_inputs "$name")" || error "cannot read the inputs of ${name}."
    id="${verified[$name]:-}"
    if [[ -z "$id" ]]; then
      if [[ "$mode" == verified && -n "$now" ]]; then
        state="$(lab_image_state served "$name")"
        if [[ ! -f "$state" ]]; then
          warn "${target}: served before its inputs were tracked; keeping it."
          lab_image_remember served "$name" "$inputs" "$now"
          continue
        fi
        if [[ "$(<"$state")" == "$inputs $now" ]]; then
          info "${target}: inputs unchanged; keeping it."
          continue
        fi
      fi
      id="$(lab_image_resolve "$name")" || error "could not build ${name}."
    fi
    push_id "$id" "$target" "$now"
    lab_image_remember served "$name" "$inputs" "$id"
  fi
  success "${target} done."
done

# The labs-prepull DaemonSet (chart value labs.prepullImages) holds the old digests until it pulls again.
PREPULL_NS="${LABS_K8S_NAMESPACE:-mindforge-labs}"
if ((pushed > 0)) && command -v kubectl &>/dev/null &&
  kubectl -n "$PREPULL_NS" get daemonset lab-image-prepull &>/dev/null; then
  if kubectl -n "$PREPULL_NS" rollout restart daemonset/lab-image-prepull >/dev/null; then
    info "Restarted ${PREPULL_NS}/lab-image-prepull so nodes pull the new lab images."
  else
    warn "could not restart ${PREPULL_NS}/lab-image-prepull; nodes keep the old lab images until it restarts."
  fi
fi

echo ""
echo -e "${GREEN}══════════════════════════════════════════════${NC}"
echo -e "${GREEN}  Lab images pushed to ${REGISTRY}${NC}"
echo -e "${GREEN}══════════════════════════════════════════════${NC}"
echo ""
echo "  Set LABS_IMAGE_REGISTRY=${REGISTRY} wherever the backend runs, then"
echo "  restart it (native hybrid dev: backend/.env + restart air; in-cluster:"
echo "  kubectl rollout restart deployment/backend -n mindforge)."
echo ""
