#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/build-k3s-local-images.sh — Build the backend/labproxy/frontend
# images (tagged ":local"), then deliver them:
#   IMAGE_REGISTRY set -> push to that registry (tag ${IMAGE_TAG:-local})
#   BUILD_ONLY=1       -> stop after the build (deploy-remote-k3s.sh ships them over SSH)
#   otherwise          -> import into this host's k3s containerd (a separate image
#                         store from the docker daemon's; a plain `docker build` alone
#                         is not visible to k3s), as values-dev.yaml expects.
# The frontend bakes in DOMAIN and GOOGLE_OAUTH_ENABLED from the env.
#
# Run this INSIDE WSL, from the mindforge/ directory, after
# scripts/setup-k3s-local.sh. Re-run whenever backend/labproxy/frontend code
# changes.
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
cd "$PROJECT_ROOT"
source scripts/kit-env.sh

RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

info()    { echo -e "${BLUE}[INFO]${NC}  $*"; }
success() { echo -e "${GREEN}[OK]${NC}    $*"; }
error()   { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

command -v docker &>/dev/null || error "docker is not installed."
[[ -n "${IMAGE_REGISTRY:-}" || "${BUILD_ONLY:-}" == 1 ]] || command -v k3s &>/dev/null || error "k3s is not installed — run scripts/setup-k3s-local.sh first."

DOMAIN="${DOMAIN:-mindforge.127.0.0.1.nip.io}"

# Optional arg: backend (backend + labproxy) | frontend | all (default). Lets CI build the two in parallel.
TARGET="${1:-all}"
case "$TARGET" in backend|frontend|all) ;; *) error "usage: $0 [backend|frontend|all]" ;; esac
IMAGES=()

# Stamp every image with the build it came from (OCI labels); APP_VERSION / GIT_COMMIT come from the caller's env.
# `source` links the ghcr package to this repo, which GITHUB_TOKEN needs to manage it.
LABELS=(--label "org.opencontainers.image.source=https://github.com/nayanjaiswal1/lms" --label "org.opencontainers.image.version=${APP_VERSION:-dev}" --label "org.opencontainers.image.revision=${GIT_COMMIT:-unknown}")

# On the live box a build must not slow the site down: its steps run in a cgroup that only gets CPU nobody else wants.
# No dash in the name: systemd nests a-b.slice inside a.slice, while BuildKit would create a second, normal a-b.slice.
BUILD_CGROUP=()
if [[ -d /run/systemd/system ]] && sudo -n systemctl set-property --runtime mindforgebuild.slice CPUWeight=idle 2>/dev/null \
  && sudo -n systemctl start mindforgebuild.slice \
  && [[ "$(docker info -f '{{.CgroupDriver}}' 2>/dev/null)" == systemd ]]; then
  BUILD_CGROUP=(--cgroup-parent mindforgebuild.slice)
fi

# build <image> <source dir> <docker build args...>: with REUSE_IMAGES=1 an image already built from the same source
# tree, host settings and build script is kept (the frontend would otherwise rebuild for its version stamp alone).
build() {
  local image="$1" dir="$2" key
  shift 2
  key="$(git rev-parse "HEAD:$dir" "HEAD:scripts/build-k3s-local-images.sh" | tr '\n' ' ')${DOMAIN} ${GOOGLE_OAUTH_ENABLED:-false}"
  if [[ "${REUSE_IMAGES:-}" == 1 && "$(docker image inspect -f '{{index .Config.Labels "mindforge.inputs"}}' "$image:local" 2>/dev/null)" == "$key" ]]; then
    info "Reusing $image:local (inputs unchanged)"
    return
  fi
  docker build ${BUILD_CGROUP[@]+"${BUILD_CGROUP[@]}"} "${LABELS[@]}" --label "mindforge.inputs=$key" "${KIT_DOCKER_SECRET[@]}" -t "$image:local" "$@" "$dir/"
}

if [[ "$TARGET" != frontend ]]; then
  IMAGES+=(mindforge-backend mindforge-labproxy)
  info "Building backend..."
  build mindforge-backend backend -f backend/Dockerfile

  info "Building labproxy..."
  build mindforge-labproxy backend -f backend/Dockerfile.labproxy
fi

if [[ "$TARGET" != backend ]]; then
  IMAGES+=(mindforge-frontend)

  info "Building frontend (NEXT_PUBLIC_* baked in for https://${DOMAIN})..."
  build mindforge-frontend frontend -f frontend/Dockerfile \
    --build-arg NEXT_PUBLIC_APP_VERSION="${APP_VERSION:-}" \
    --build-arg NEXT_PUBLIC_API_URL="" \
    --build-arg NEXT_PUBLIC_APP_URL="https://${DOMAIN}" \
    --build-arg NEXT_PUBLIC_MEDIA_URL="https://${DOMAIN}" \
    --build-arg NEXT_PUBLIC_LAB_PROXY_URL="wss://${DOMAIN}/lab-ws" \
    --build-arg NEXT_PUBLIC_LAB_IDE_PATH_MODE="1" \
    --build-arg NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED="${GOOGLE_OAUTH_ENABLED:-false}" \
    --build-arg NEXT_PUBLIC_GITHUB_OAUTH_ENABLED="false" \
    --build-arg NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED="false"
fi

if [[ "${BUILD_ONLY:-}" == 1 ]]; then
  success "Images built: ${IMAGES[*]/%/:local}"
  exit 0
elif [[ -n "${IMAGE_REGISTRY:-}" ]]; then
  info "Pushing images to ${IMAGE_REGISTRY}..."
  for img in "${IMAGES[@]}"; do
    ref="${IMAGE_REGISTRY}/${img}:${IMAGE_TAG:-local}"
    docker tag "${img}:local" "$ref"
    # large layers over a slow link can hit Docker's response-header timeout; layers already uploaded are skipped on retry
    for attempt in 1 2 3; do docker push "$ref" && break; [[ $attempt == 3 ]] && error "push of ${img} failed after 3 attempts"; done
  done
else
  info "Importing images into k3s's containerd..."
  for img in "${IMAGES[@]}"; do
    # same tag the deploy pins (IMAGE_TAG), so every build rolls out new pods
    docker tag "${img}:local" "${img}:${IMAGE_TAG:-local}"
    docker save "${img}:${IMAGE_TAG:-local}" | sudo k3s ctr images import -
  done
fi
success "Images built and imported: ${IMAGES[*]/%/:local}"
echo ""
echo "  Next: bash scripts/deploy-k8s.sh dev"
echo ""
