#!/usr/bin/env bash
# Install the disk-hardening units on the k3s host. Idempotent; run with sudo from anywhere:
#   sudo bash deploy/host/install.sh
# Installs: docker prune timers (weekly + disk>80%), registry mirror sync timer, nightly mindforge DB dump timer, weekly restore drill timer,
# kubelet GC/eviction settings and containerd registry mirrors. k3s is restarted only when its config changed
# (pods keep running: the unit uses KillMode=process).
set -euo pipefail
[[ $EUID -eq 0 ]] || { echo "run as root: sudo bash $0" >&2; exit 1; }
SRC="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RANCHER=/etc/rancher/k3s
restart_k3s=false

install -m 0755 "$SRC/mindforge-docker-prune.sh" "$SRC/mindforge-sync-registry.sh" /usr/local/sbin/
# The backup and drill run from an installed copy, so moving or cleaning a checkout cannot stop them.
install -d /usr/local/lib/mindforge
install -m 0755 "$SRC/../../scripts/backup-db.sh" "$SRC/../../scripts/restore-drill-k8s.sh" "$SRC/../../scripts/lib-backup-k8s.sh" /usr/local/lib/mindforge/
rm -f /usr/local/sbin/mindforge-backup-db.sh
install -m 0644 "$SRC"/mindforge-*.service "$SRC"/mindforge-*.timer /etc/systemd/system/

install -d "$RANCHER/config.yaml.d"
if ! cmp -s "$SRC/k3s/10-kubelet-gc.yaml" "$RANCHER/config.yaml.d/10-kubelet-gc.yaml"; then
  install -m 0644 "$SRC/k3s/10-kubelet-gc.yaml" "$RANCHER/config.yaml.d/10-kubelet-gc.yaml"; restart_k3s=true
fi

# mirrors from the repo + the host's own `configs:` block (credentials), kept as is
tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
cat "$SRC/k3s/registries-mirrors.yaml" > "$tmp"
[[ -f "$RANCHER/registries.yaml" ]] && awk '/^configs:/{f=1} f' "$RANCHER/registries.yaml" >> "$tmp"
if ! cmp -s "$tmp" "$RANCHER/registries.yaml"; then
  [[ -f "$RANCHER/registries.yaml" ]] && cp -n "$RANCHER/registries.yaml" "$RANCHER/registries.yaml.pre-hardening"
  install -m 0600 "$tmp" "$RANCHER/registries.yaml"; restart_k3s=true
fi

systemctl daemon-reload
systemctl enable --now mindforge-docker-prune.timer mindforge-docker-prune-disk.timer mindforge-sync-registry.timer mindforge-db-backup.timer mindforge-db-restore-drill.timer
if $restart_k3s; then echo "k3s config changed: restarting k3s"; systemctl restart k3s; fi
systemctl list-timers 'mindforge-*' --no-pager
