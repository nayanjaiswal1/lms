#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/build-push-k8s-images.sh — Build, tag, and push the three MindForge
# images (same Dockerfiles as the VPS deploy) for a Kubernetes deploy, then
# print the deploy command for the new tag.
#
# Usage: REGISTRY=ghcr.io/youruser bash scripts/build-push-k8s-images.sh [tag]
#   REGISTRY  Required — e.g. ghcr.io/youruser, docker.io/youruser, a private
#             registry your cluster's nodes can pull from.
#   tag       Optional — defaults to the current git short SHA.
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

[[ -n "${REGISTRY:-}" ]] || error "REGISTRY is not set. Usage: REGISTRY=ghcr.io/youruser bash $0 [tag]"
command -v docker &>/dev/null || error "Docker is not installed."

TAG="${1:-$(git rev-parse --short HEAD)}"
VALUES="k8s/chart/mindforge/values-prod.yaml"
[[ -f "$VALUES" ]] || error "$VALUES not found."
DOMAIN="${DOMAIN:-$(grep -E '^domain:' "$VALUES" | awk '{print $2}')}"
if [[ "$DOMAIN" == *yourdomain.com* ]]; then
  error "$VALUES still has the placeholder domain — set it (or pass DOMAIN=...) first."
fi

# NEXT_PUBLIC_* values are inlined into the frontend bundle at build time;
# derived from the same domain the chart's ConfigMap uses.
NEXT_PUBLIC_API_URL="https://${DOMAIN}"
NEXT_PUBLIC_APP_URL="https://${DOMAIN}"
NEXT_PUBLIC_MEDIA_URL="https://${DOMAIN}"
NEXT_PUBLIC_LAB_PROXY_URL="wss://${DOMAIN}/lab-ws"
NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED="${NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED:-false}"
NEXT_PUBLIC_GITHUB_OAUTH_ENABLED="${NEXT_PUBLIC_GITHUB_OAUTH_ENABLED:-false}"
NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED="${NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED:-false}"

info "Building backend ($TAG)..."
docker build "${KIT_DOCKER_SECRET[@]}" -t "${REGISTRY}/mindforge-backend:${TAG}" -f backend/Dockerfile backend
info "Building labproxy ($TAG)..."
docker build "${KIT_DOCKER_SECRET[@]}" -t "${REGISTRY}/mindforge-labproxy:${TAG}" -f backend/Dockerfile.labproxy backend
info "Building frontend ($TAG)..."
docker build "${KIT_DOCKER_SECRET[@]}" -t "${REGISTRY}/mindforge-frontend:${TAG}" \
  --build-arg NEXT_PUBLIC_API_URL="$NEXT_PUBLIC_API_URL" \
  --build-arg NEXT_PUBLIC_APP_URL="$NEXT_PUBLIC_APP_URL" \
  --build-arg NEXT_PUBLIC_MEDIA_URL="$NEXT_PUBLIC_MEDIA_URL" \
  --build-arg NEXT_PUBLIC_LAB_PROXY_URL="$NEXT_PUBLIC_LAB_PROXY_URL" \
  --build-arg NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED="$NEXT_PUBLIC_GOOGLE_OAUTH_ENABLED" \
  --build-arg NEXT_PUBLIC_GITHUB_OAUTH_ENABLED="$NEXT_PUBLIC_GITHUB_OAUTH_ENABLED" \
  --build-arg NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED="$NEXT_PUBLIC_LINKEDIN_OAUTH_ENABLED" \
  -f frontend/Dockerfile frontend
success "Images built."

info "Pushing images to ${REGISTRY}..."
docker push "${REGISTRY}/mindforge-backend:${TAG}"
docker push "${REGISTRY}/mindforge-labproxy:${TAG}"
docker push "${REGISTRY}/mindforge-frontend:${TAG}"
success "Images pushed."

echo ""
echo "Next: IMAGE_TAG=${TAG} IMAGE_REGISTRY=${REGISTRY} bash scripts/deploy-k8s.sh prod"
