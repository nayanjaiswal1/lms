#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/deploy-k8s.sh — Deploy the MindForge Helm chart (k8s/chart/mindforge)
# to whatever cluster the current kubectl context points at.
#   bash scripts/deploy-k8s.sh <dev|stage|prod|ideapad> [extra helm args...]
# Reads k8s/secrets.<env>.env (see k8s/secrets.env.example), k8s/chart/mindforge/
# values-<env>.yaml, and optional env vars:
#   IMAGE_TAG       image tag (default: values file)
#   IMAGE_REGISTRY  image registry prefix (default: values file)
#   DOMAIN          overrides values-<env>.yaml's domain
#   PUBLIC_HOST     internet hostname behind the Cloudflare Tunnel (chart value public.host)
# Safe to re-run — helm upgrade --install is idempotent.
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}/.."

RED='\033[0;31m'; GREEN='\033[0;32m'; BLUE='\033[0;34m'; NC='\033[0m'
info()    { echo -e "${BLUE}[INFO]${NC}  $*"; }
success() { echo -e "${GREEN}[OK]${NC}    $*"; }
error()   { echo -e "${RED}[ERROR]${NC} $*" >&2; exit 1; }

ENV_NAME="${1:-}"
[[ "$ENV_NAME" =~ ^(dev|stage|prod|ideapad)$ ]] || error "Usage: $0 <dev|stage|prod|ideapad> [extra helm args...]"
shift

CHART=k8s/chart/mindforge
VALUES="${CHART}/values-${ENV_NAME}.yaml"
SECRETS="k8s/secrets.${ENV_NAME}.env"
NS=mindforge
# Staging may share a cluster with production, so it never touches production's namespace or release.
[[ "$ENV_NAME" != stage ]] || NS=mindforge-stage

command -v kubectl &>/dev/null || error "kubectl is not installed."
command -v helm &>/dev/null || error "helm is not installed."
kubectl cluster-info &>/dev/null || error "Cannot reach the cluster for context '$(kubectl config current-context 2>/dev/null || echo none)'."

[[ -f "$SECRETS" ]] || error "$SECRETS not found. Copy k8s/secrets.env.example and fill in every value."
if grep -qE "change_me|your_(google|smtp)" "$SECRETS"; then
  error "Refusing to deploy: $SECRETS still contains change_me / placeholder values."
fi
# Stateless random secrets nothing else has to match, so a fresh cluster can mint them itself.
GENERATED_KEYS="PRESENCE_ID_SECRET DIGEST_UNSUBSCRIBE_SECRET METRICS_TOKEN"
# Optional in the backend (config.go): empty is valid (TURNSTILE_SECRET_KEY only with CAPTCHA_DISABLED or outside
# production, where config.go itself refuses to start without it), so a missing key must not block the deploy.
OPTIONAL_KEYS="EMBED_API_KEY TURNSTILE_SECRET_KEY GOOGLE_MEET_CLIENT_ID GOOGLE_MEET_CLIENT_SECRET ZOOM_CLIENT_ID ZOOM_CLIENT_SECRET"
# Keys a secrets file does not carry yet (a new required secret, or one generated on the cluster)
# keep the value already live in the cluster instead of blocking the deploy or being dropped.
for key in $(comm -23 <(grep -oE '^[A-Z_][A-Z0-9_]*=' k8s/secrets.env.example | tr -d = | sort -u) <(grep -oE '^[A-Z_][A-Z0-9_]*=' "$SECRETS" | tr -d = | sort -u)); do
  live="$(kubectl -n "$NS" get secret mindforge-secrets -o "jsonpath={.data.${key}}" 2>/dev/null | base64 -d 2>/dev/null || true)"
  if [[ -n "$live" ]]; then
    [[ -n "$(tail -c1 "$SECRETS")" ]] && echo >> "$SECRETS"
    echo "${key}=${live}" >> "$SECRETS"
    info "Kept ${key} from the live Secret (not in ${SECRETS})."
  elif [[ " ${OPTIONAL_KEYS} " == *" ${key} "* ]]; then
    [[ -n "$(tail -c1 "$SECRETS")" ]] && echo >> "$SECRETS"
    echo "${key}=" >> "$SECRETS"
    info "Defaulted optional ${key} to empty (not in ${SECRETS} or the live Secret)."
  elif [[ " ${GENERATED_KEYS} " == *" ${key} "* ]]; then
    [[ -n "$(tail -c1 "$SECRETS")" ]] && echo >> "$SECRETS"
    echo "${key}=$(openssl rand -hex 32)" >> "$SECRETS"
    info "Generated ${key} (first deploy; later deploys keep the live value)."
  fi
done
MISSING="$(comm -23 <(grep -oE '^[A-Z_][A-Z0-9_]*=' k8s/secrets.env.example | sort -u) <(grep -oE '^[A-Z_][A-Z0-9_]*=' "$SECRETS" | sort -u) | tr -d = | tr '\n' ' ')"
[[ -z "$MISSING" ]] || error "Refusing to deploy: $SECRETS lacks keys listed in k8s/secrets.env.example: ${MISSING}(the backend exits at startup without its required secrets)."
DOMAIN_ARG=()
if [[ -n "${DOMAIN:-}" ]]; then DOMAIN_ARG=(--set "domain=${DOMAIN}"); fi
if [[ -n "${PUBLIC_HOST:-}" ]]; then DOMAIN_ARG+=(--set "public.host=${PUBLIC_HOST}"); fi
if [[ -z "${DOMAIN:-}" ]] && grep -q "yourdomain.com" "$VALUES"; then
  error "Refusing to deploy: $VALUES still has the placeholder domain. Edit it or pass DOMAIN=..."
fi

# Deployed environments run a pinned image (release tag or commit sha), never whatever "latest" points at.
if [[ "$ENV_NAME" != dev && ( -z "${IMAGE_TAG:-}" || "$IMAGE_TAG" == latest ) ]]; then
  error "Refusing to deploy $ENV_NAME without a pinned IMAGE_TAG (a vX.Y.Z release tag or a commit sha)."
fi

IMAGE_ARGS=()
if [[ -n "${IMAGE_TAG:-}" ]]; then IMAGE_ARGS+=(--set "image.tag=${IMAGE_TAG}"); fi
if [[ -n "${IMAGE_REGISTRY:-}" ]]; then IMAGE_ARGS+=(--set "image.registry=${IMAGE_REGISTRY}")
# LOCAL_IMAGES=1: images were imported into this k3s (build-k3s-local-images.sh), so ignore the values file's registry.
elif [[ "${LOCAL_IMAGES:-}" == 1 ]]; then IMAGE_ARGS+=(--set "image.registry="); fi
# --set-string keeps a numeric build number a string.
if [[ -n "${APP_VERSION:-}" ]]; then IMAGE_ARGS+=(--set-string "build.version=${APP_VERSION}"); fi
if [[ -n "${GIT_COMMIT:-}" ]]; then IMAGE_ARGS+=(--set-string "build.commit=${GIT_COMMIT:0:8}"); fi
IMAGE_ARGS+=(--set-string "build.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)")
if [[ -n "${BUILD_NUMBER:-}" ]]; then IMAGE_ARGS+=(--set-string "build.number=${BUILD_NUMBER}"); fi

# Namespace + Secret first: pods read the Secret via envFrom the moment they start.
info "Applying namespace and Secret (${SECRETS})..."
kubectl create namespace "$NS" --dry-run=client -o yaml | kubectl apply -f -
kubectl -n "$NS" create secret generic mindforge-secrets --from-env-file="$SECRETS" --dry-run=client -o yaml | kubectl apply -f -
SECRET_SUM="$(sha256sum "$SECRETS" | cut -d' ' -f1)"

# An upgrade that fails (migration Job, readiness) rolls back to the previous revision by itself. Not on first
# install: --atomic would uninstall the release and delete the PVCs it just created.
ATOMIC=()
if helm status mindforge -n "$NS" &>/dev/null; then ATOMIC=(--atomic); fi

# Right before helm, so the image GC has no time to run again before the pods use them.
if [[ "${LOCAL_IMAGES:-}" == 1 && -z "${IMAGE_REGISTRY:-}" && -n "${IMAGE_TAG:-}" ]]; then
  # shellcheck source=lib-local-images.sh
  source "${SCRIPT_DIR}/lib-local-images.sh"
  ensure_local_images "$IMAGE_TAG"
fi

info "helm upgrade --install (${ENV_NAME})..."
helm upgrade --install mindforge "$CHART" -n "$NS" -f "$VALUES" \
  --set "secret.checksum=${SECRET_SUM}" \
  ${DOMAIN_ARG[@]+"${DOMAIN_ARG[@]}"} ${IMAGE_ARGS[@]+"${IMAGE_ARGS[@]}"} "$@" \
  ${ATOMIC[@]+"${ATOMIC[@]}"} --wait --timeout 10m
success "Deployed."

DOMAIN_VALUE="$(helm get values mindforge -n "$NS" -a -o json | sed -E 's/.*"domain":"([^"]*)".*/\1/')"
echo "  App:        https://${DOMAIN_VALUE}"
echo "  Pods:       kubectl get pods -n ${NS}"
echo "  Rollback:   helm rollback mindforge -n ${NS}"
