#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/deploy-remote-k3s.sh — Deploy MindForge to a k3s box over SSH.
#
# Usage: scripts/deploy-remote-k3s.sh <user@host> [domain] [--force-clear-docker]
#   user@host             SSH target. Needs a working k3s install (or root
#                          enough to get one — see setup-k3s-local.sh).
#                          Use the target's mDNS name (e.g. nayan@ideapad.local),
#                          not a bare IP — a DHCP lease change silently breaks
#                          an IP-pinned target on the next run.
#   domain                Hostname the app is served on. Defaults to the
#                          target's own mDNS name (mindforge.<hostname>.local).
#   --force-clear-docker  sysbox-ce's installer refuses to run with ANY
#                          existing docker container (even stopped ones) and
#                          wants them removed. Without this flag the script
#                          aborts and lists them instead of deleting anything
#                          on your behalf.
#
# Images build HERE (wherever this script runs), not on the target: an actual
# remote laptop's wifi turned out to be too unreliable to sustain `npm ci` /
# multi-minute docker builds without timing out or dropping mid-transfer.
# Only the lightweight parts still touch the network per deploy — the small
# scripts/ + k8s/ directories, and each built image's layers via
# `docker save | ssh ... k3s ctr images import` (far shorter-lived than a
# full source-tree transfer + remote build). No registry involved: lab images
# are imported under the exact "localhost:5000/..." tag the backend already
# requests at runtime (LABS_IMAGE_REGISTRY), so that "pull" is a local
# containerd cache hit, never an actual network fetch.
#
# One-time cluster setup (k3s, Traefik's Gateway API provider, cert-manager,
# sysbox-ce wiring) still runs ON the target via SSH — those are lightweight
# kubectl/helm/systemctl calls, not builds, and stay idempotent/skip-if-done
# via the existing setup-k3s-local.sh / setup-sysbox-local.sh.
#
# Requires Docker running locally, targeting linux/amd64 (the k3s node's
# arch — `docker version --format '{{.Server.Os}}/{{.Server.Arch}}'` to check).
#
# Safe to re-run against the same host (every step is idempotent).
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

TARGET="${1:-}"
[[ -n "$TARGET" ]] || error "Usage: $0 <user@host> [domain] [--force-clear-docker]"
shift

DOMAIN=""
# DEPLOY_ENV picks values-<env>.yaml + k8s/secrets.<env>.env; Jenkins also exports PUBLIC_HOST, GOOGLE_OAUTH_ENABLED, TURNSTILE_SITE_KEY for the frontend build.
DEPLOY_ENV="${DEPLOY_ENV:-dev}"
FORCE_CLEAR_DOCKER=false
for arg in "$@"; do
  case "$arg" in
    --force-clear-docker) FORCE_CLEAR_DOCKER=true ;;
    *) DOMAIN="$arg" ;;
  esac
done

command -v docker &>/dev/null || error "docker is not installed locally."

# Retries only on 255 (ssh's own connection-level failure — never returned by
# the remote command itself), so a transient mDNS/wifi blip on a quick
# command doesn't abort the whole run. `|| rc=$?` stops set -e from exiting
# before the retry check.
ssh_target() {
  local attempt rc
  for attempt in 1 2 3 4 5; do
    rc=0
    ssh -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=4 -o TCPKeepAlive=yes "$TARGET" "$@" || rc=$?
    [[ $rc -ne 255 ]] && return $rc
    [[ $attempt -lt 5 ]] && sleep 3
  done
  return 255
}

# ─── 1. SSH key auth ──────────────────────────────────────────────────────────
info "Checking SSH key auth to ${TARGET}..."
ssh_target true 2>/dev/null || error "Passwordless SSH to ${TARGET} isn't set up. Run: ssh-copy-id ${TARGET}"
success "SSH key auth works."

# ─── 2. Passwordless sudo (one-time) ─────────────────────────────────────────
if ssh_target sudo -n true 2>/dev/null; then
  info "Passwordless sudo already set up on ${TARGET} — skipping."
else
  warn "One-time fix: a sudoers.d drop-in granting this SSH user NOPASSWD:ALL (needed for k3s/sysbox setup and image import, none of which have a TTY to prompt on)."
  if [[ -n "${DEPLOY_SUDO_PASSWORD:-}" ]]; then
    SUDO_PW="$DEPLOY_SUDO_PASSWORD"
  else
    read -r -s -p "One-time sudo password for ${TARGET} (not stored; or set DEPLOY_SUDO_PASSWORD to skip this prompt): " SUDO_PW
    echo
  fi
  REMOTE_USER="${TARGET%@*}"
  echo "$SUDO_PW" | ssh_target "sudo -S -v" 2>/dev/null || error "sudo authentication failed."
  echo "$SUDO_PW" | ssh_target "sudo -S bash -c 'echo \"${REMOTE_USER} ALL=(ALL) NOPASSWD:ALL\" > /etc/sudoers.d/mindforge-deploy && chmod 440 /etc/sudoers.d/mindforge-deploy && visudo -cf /etc/sudoers.d/mindforge-deploy'" \
    || error "Failed to write /etc/sudoers.d/mindforge-deploy."
  unset SUDO_PW
  ssh_target sudo -n true 2>/dev/null || error "sudoers drop-in written but passwordless sudo still isn't working."
  success "Passwordless sudo configured."
fi

# ─── 3. Transfer only the lightweight bits (scripts/ + k8s/) ────────────────
info "Transferring scripts/ + k8s/ to ${TARGET}:~/mindforge..."
TRANSFER_OK=false
for attempt in 1 2 3; do
  if tar -czf - scripts k8s | ssh -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=4 -o TCPKeepAlive=yes \
      "$TARGET" "mkdir -p ~/mindforge && rm -rf ~/mindforge/scripts ~/mindforge/k8s && tar -xzf - -C ~/mindforge"; then
    TRANSFER_OK=true
    break
  fi
  warn "Transfer attempt ${attempt}/3 failed — retrying..."
  sleep 3
done
[[ "$TRANSFER_OK" == true ]] || error "Transfer to ${TARGET} failed after 3 attempts."
success "Transferred."

# ─── 4. Resolve the domain ───────────────────
if [[ -z "$DOMAIN" ]]; then
  if ! ssh_target "systemctl is-active --quiet avahi-daemon" 2>/dev/null; then
    error "avahi-daemon isn't running on ${TARGET} — can't derive a stable mDNS domain. Pass one explicitly: $0 ${TARGET} <domain>"
  fi
  REMOTE_HOSTNAME="$(ssh_target hostname)"
  [[ -n "$REMOTE_HOSTNAME" ]] || error "Couldn't read ${TARGET}'s hostname."
  DOMAIN="mindforge.${REMOTE_HOSTNAME}.local"
  info "No domain given — using ${TARGET}'s mDNS name: ${DOMAIN}"
fi
success "Deploying with domain ${DOMAIN}."

# ─── 5. sysbox-ce (nested-docker lab support) ────────────────────────────────
if ssh_target "command -v sysbox-runc" &>/dev/null; then
  info "sysbox-runc already installed remotely — skipping."
else
  info "Installing sysbox-ce remotely..."
  ARCH="$(ssh_target "dpkg --print-architecture")"
  EXISTING="$(ssh_target "docker ps -aq" 2>/dev/null || true)"
  if [[ -n "$EXISTING" ]]; then
    if [[ "$FORCE_CLEAR_DOCKER" == true ]]; then
      warn "Removing existing docker containers on ${TARGET} (--force-clear-docker)."
      ssh_target "docker rm -f \$(docker ps -aq)" >/dev/null
    else
      ssh_target "docker ps -a"
      error "sysbox-ce's installer needs docker ps -a empty — see containers listed above on ${TARGET}. Re-run with --force-clear-docker to remove them, or clear them yourself first."
    fi
  fi
  # Pinned release + per-arch sha256 (GitHub's published asset digest), verified on the target before install.
  # Bump SYSBOX_VERSION and both digests together when upgrading.
  SYSBOX_VERSION="v0.7.1"
  case "$ARCH" in
    amd64) DEB_SHA256="9d6d5484f980d0a17f86c492c1262015c2afb66280bdb97215b79fde6a0261c5" ;;
    arm64) DEB_SHA256="04ca894ae0b53f0fa54eaacc173ce40363c9a95ea5450f773716a84ef650a69b" ;;
    *) error "No pinned sysbox-ce checksum for arch ${ARCH}." ;;
  esac
  DEB_URL="https://github.com/nestybox/sysbox/releases/download/${SYSBOX_VERSION}/sysbox-ce_${SYSBOX_VERSION#v}.linux_${ARCH}.deb"
  ssh_target "curl -fsSL -o /tmp/sysbox-ce.deb '${DEB_URL}' && echo '${DEB_SHA256}  /tmp/sysbox-ce.deb' | sha256sum -c - && sudo apt-get install -y /tmp/sysbox-ce.deb" >/dev/null     || error "sysbox-ce install failed — check the deb exists for arch ${ARCH} at ${DEB_URL}."
  ssh_target "command -v sysbox-runc" &>/dev/null || error "sysbox-ce installed but sysbox-runc still not on PATH."
  success "sysbox-ce installed."
fi

# ─── 6. One-time cluster setup (k3s Traefik Gateway, cert-manager, sysbox) ──
# Lightweight kubectl/helm/systemctl calls, not builds — safe and fast to
# always run; each step already checks-and-skips what's done.
info "Running cluster setup (k3s Gateway API + cert-manager)..."
ssh_target "cd ~/mindforge && KUBECONFIG=\$HOME/.kube/config bash scripts/setup-k3s-local.sh"
info "Running sysbox RuntimeClass wiring..."
ssh_target "cd ~/mindforge && KUBECONFIG=\$HOME/.kube/config bash scripts/setup-sysbox-local.sh"

# ─── 7. Build app images locally, import into remote containerd ─────────────
# Same build as the Jenkins/k3s-local path, minus the delivery: the images are shipped below.
info "Building app images locally (NEXT_PUBLIC_* baked in for https://${PUBLIC_HOST:-$DOMAIN})..."
BUILD_ONLY=1 DOMAIN="${PUBLIC_HOST:-$DOMAIN}" bash scripts/build-k3s-local-images.sh all
success "App images built locally."

# The deploy sets minio.image=mindforge-minio:local, so the upstream image must
# be pulled here, retagged, and imported like the rest.
MINIO_UPSTREAM="$(grep -oE 'minio/minio:[^ ]+' k8s/chart/mindforge/values.yaml | head -1)"
[[ -n "$MINIO_UPSTREAM" ]] || error "Couldn't read the minio image from k8s/chart/mindforge/values.yaml."
info "Pulling ${MINIO_UPSTREAM} and tagging as mindforge-minio:local..."
MINIO_IMPORT=true
# values-ideapad.yaml points piston at the local registry of the k3s host; a remote target keeps the upstream image.
PISTON_UPSTREAM="$(grep -oE 'ghcr.io/engineer-man/piston@sha256:[0-9a-f]+' k8s/chart/mindforge/values.yaml | head -1)"
[[ -n "$PISTON_UPSTREAM" ]] || error "Couldn't read the piston image from k8s/chart/mindforge/values.yaml."
if docker pull "$MINIO_UPSTREAM"; then
  docker tag "$MINIO_UPSTREAM" mindforge-minio:local
else
  # Upstream tag can vanish from Docker Hub; retag the copy already in the target's containerd.
  warn "Pull failed — retagging ${MINIO_UPSTREAM} already present on ${TARGET}."
  ssh_target "sudo k3s ctr images tag --force docker.io/${MINIO_UPSTREAM} docker.io/library/mindforge-minio:local"     || error "Cannot pull ${MINIO_UPSTREAM} and ${TARGET} has no copy of it."
  MINIO_IMPORT=false
fi

import_image() {
  local image="$1" attempt ok=false
  for attempt in 1 2 3; do
    if docker save "$image" | ssh -o BatchMode=yes -o ConnectTimeout=10 -o ServerAliveInterval=15 -o ServerAliveCountMax=4 -o TCPKeepAlive=yes \
        "$TARGET" "sudo k3s ctr images import -"; then
      ok=true
      break
    fi
    warn "Import of ${image} attempt ${attempt}/3 failed — retrying..."
    sleep 3
  done
  [[ "$ok" == true ]] || error "Failed to import ${image} into ${TARGET}'s containerd after 3 attempts."
}
info "Importing app images into ${TARGET}'s k3s containerd..."
import_image mindforge-backend:local
import_image mindforge-labproxy:local
import_image mindforge-frontend:local
[[ "$MINIO_IMPORT" == true ]] && import_image mindforge-minio:local
success "App images imported."

# ─── 8. Build + import lab sandbox images ────────────────────────────────────
# Tagged under the exact "localhost:5000/..." name LABS_IMAGE_REGISTRY makes
# the backend request at runtime — importing under that tag means the
# runtime "pull" is a local containerd cache hit, so no registry ever needs
# to actually be reachable.
# shellcheck source=lib-lab-images.sh
source "${SCRIPT_DIR}/lib-lab-images.sh"
info "Building + importing lab sandbox images..."
for spec in "${LAB_IMAGE_SPECS[@]}"; do
  IFS='|' read -r _ name _ <<<"$spec"
  target="localhost:5000/${name}"
  # on the Jenkins host this is the image the labs were verified on: built only when its inputs changed
  id="$(cd "${SCRIPT_DIR}/.." && lab_image_resolve "$name")" || error "Could not build ${name}."
  docker tag "$id" "$target"
  import_image "$target"
done
success "Lab images built and imported."

# ─── 9. Deploy ───────────────────────────────────────────────────────────────
# The images were imported as :local, so image.registry is cleared (values-ideapad.yaml points at ghcr.io).
# A published host leaves `domain` to the values file and sets public.host instead, like the local deploy.
DEPLOY_DOMAIN="$DOMAIN"; [[ -z "${PUBLIC_HOST:-}" ]] || DEPLOY_DOMAIN=""
info "Backing up remote database (restore point before migrations)..."
ssh_target "cd ~/mindforge && KUBECONFIG=\$HOME/.kube/config bash scripts/backup-db.sh" || error "Remote database backup failed; not migrating without a restore point."
info "Deploying chart..."
ssh_target "cd ~/mindforge && KUBECONFIG=\$HOME/.kube/config IMAGE_TAG=local PUBLIC_HOST='${PUBLIC_HOST:-}' DOMAIN='${DEPLOY_DOMAIN}' bash scripts/deploy-k8s.sh ${DEPLOY_ENV} --set image.registry= --set minio.image=mindforge-minio:local --set piston.image=${PISTON_UPSTREAM}"
success "Chart deployed."

info "Waiting for rollouts..."
for deploy in backend labproxy frontend; do
  ssh_target "KUBECONFIG=\$HOME/.kube/config kubectl rollout status deployment/${deploy} -n mindforge --timeout=180s" \
    || warn "${deploy} rollout did not complete in time — check: kubectl get pods -n mindforge"
done
ssh_target "KUBECONFIG=\$HOME/.kube/config kubectl rollout status statefulset/minio -n mindforge --timeout=180s" || warn "minio rollout did not complete in time"
ssh_target "KUBECONFIG=\$HOME/.kube/config kubectl rollout status deployment/piston -n mindforge-labs --timeout=180s" || warn "piston rollout did not complete in time"

info "Setting up monitoring (Prometheus/Grafana, Loki/Alloy)..."
ssh_target "cd ~/mindforge && KUBECONFIG=\$HOME/.kube/config bash scripts/setup-monitoring.sh" \
  || warn "Monitoring setup failed — the app is deployed; re-run: ssh ${TARGET} 'cd ~/mindforge && bash scripts/setup-monitoring.sh'"

echo ""
echo -e "${GREEN}══════════════════════════════════════════════${NC}"
echo -e "${GREEN}  MindForge deployed to ${TARGET}${NC}"
echo -e "${GREEN}══════════════════════════════════════════════${NC}"
echo ""
echo "  App: https://${DOMAIN} (accept the self-signed cert warning)"
echo "  Redeploy after code changes: $0 ${TARGET} ${DOMAIN}"
echo ""
