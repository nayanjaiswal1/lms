#!/usr/bin/env bash
# ══════════════════════════════════════════════════════════════════════════════
# scripts/fix-sysbox-unprivileged-ports.sh — HOST FIX (needs sudo), idempotent.
#
# Symptom: a Pod with runtimeClassName sysbox-runc hangs in ContainerCreating:
#   sysbox-runc ... write sysctl key net.ipv4.ip_unprivileged_port_start:
#   permission denied
#
# Cause: containerd 2.x (k3s >= 1.33) sets the CRI option
# `enable_unprivileged_ports = true` by default. For every Pod it then makes
# the OCI runtime write net.ipv4.ip_unprivileged_port_start=0 into the Pod's
# network namespace. runc may do that; sysbox-runc runs the container behind
# sysbox-fs, which does not allow that write, so container creation aborts.
# `enable_unprivileged_ports = false` (the containerd 1.x behaviour) makes
# containerd skip the sysctl. Nothing in the labs needs ports < 1024 to be
# bindable by a non-root user at the Pod level.
#
# What this script does (each step is skipped when already done):
#   1. prints the diagnosis (versions, the live value of the option);
#   2. sets enable_unprivileged_ports=false for k3s's containerd, preferring a
#      drop-in file (survives k3s upgrades), else a copy of the generated
#      config as config-v3.toml.tmpl (backed up first);
#   3. restarts k3s only when something changed;
#   4. smoke-tests a sysbox Pod (it must reach Running) and a nested dockerd
#      `docker run` through the lab image when it is available.
#
# Run on the k3s host:  sudo bash scripts/fix-sysbox-unprivileged-ports.sh
# Precondition: scripts/setup-sysbox-local.sh already registered sysbox-runc.
# ══════════════════════════════════════════════════════════════════════════════
set -euo pipefail

[ "$(id -u)" -eq 0 ] || { echo "run as root: sudo bash $0" >&2; exit 1; }

K3S_DIR=/var/lib/rancher/k3s/agent/etc/containerd
LIVE=$K3S_DIR/config.toml
DROPIN_DIR=$K3S_DIR/config.d
DROPIN=$DROPIN_DIR/90-mindforge-unprivileged-ports.toml
TMPL_V3=$K3S_DIR/config-v3.toml.tmpl
KUBECTL=${KUBECTL:-k3s kubectl}
FLAG=enable_unprivileged_ports

say() { printf '[sysbox-fix] %s\n' "$*"; }
live_value() { grep -E "^\s*$FLAG\s*=" "$LIVE" 2>/dev/null | tail -n1 | sed 's/.*=\s*//' || true; }

# ─── 1. Diagnosis ────────────────────────────────────────────────────────────
say "k3s:        $(k3s --version 2>/dev/null | head -n1)"
say "sysbox-runc: $(sysbox-runc --version 2>/dev/null | head -n1 || echo missing)"
[ -f "$LIVE" ] || { echo "no $LIVE: is k3s running on this host?" >&2; exit 1; }
say "config version: $(grep -E '^version\s*=' "$LIVE" | head -n1)"
say "live $FLAG: '$(live_value)' (empty = containerd default, which is true on containerd 2.x)"
systemctl is-active --quiet sysbox || say "WARNING: sysbox service is not active (systemctl status sysbox)"

changed=false

# ─── 2. Apply ────────────────────────────────────────────────────────────────
if [ "$(live_value)" = false ]; then
  say "$FLAG is already false in the live config: nothing to change."
elif grep -qE '^imports\s*=.*config\.d' "$LIVE"; then
  # k3s renders `imports = [".../config.d/*.toml"]`: a drop-in is the clean fix.
  mkdir -p "$DROPIN_DIR"
  cat > "$DROPIN" <<'EOF'
# Managed by mindforge scripts/fix-sysbox-unprivileged-ports.sh
# sysbox-runc cannot write net.ipv4.ip_unprivileged_port_start (sysbox-fs).
version = 3
[plugins.'io.containerd.cri.v1.runtime']
  enable_unprivileged_ports = false
EOF
  say "wrote drop-in $DROPIN"
  changed=true
else
  # No import support: containerd forbids re-declaring a table, so the only
  # way is a full copy of the generated config with the flag flipped.
  [ -f "$TMPL_V3" ] && [ ! -f "$TMPL_V3.mindforge-bak" ] && cp -a "$TMPL_V3" "$TMPL_V3.mindforge-bak"
  if [ -f "$TMPL_V3" ] && grep -q 'template "base"' "$TMPL_V3"; then
    say "$TMPL_V3 extends the base template; cannot flip the flag there, replacing it with a copy of the live config."
  fi
  sed -E "s/^(\s*)$FLAG\s*=.*/\1$FLAG = false/" "$LIVE" > "$TMPL_V3.new"
  grep -qE "^\s*$FLAG\s*=\s*false" "$TMPL_V3.new" || \
    sed -i "/^\[plugins.'io.containerd.cri.v1.runtime'\]/a\\  $FLAG = false" "$TMPL_V3.new"
  grep -q "runtimes.sysbox-runc" "$TMPL_V3.new" || { rm -f "$TMPL_V3.new"; echo "sysbox-runc is not registered: run scripts/setup-sysbox-local.sh first" >&2; exit 1; }
  mv "$TMPL_V3.new" "$TMPL_V3"
  say "wrote $TMPL_V3 (copy of the generated config; backup: $TMPL_V3.mindforge-bak if one existed)"
  changed=true
fi

# ─── 3. Restart only on change ───────────────────────────────────────────────
if $changed; then
  say "restarting k3s (the API is unavailable for ~20 s; port-forwards drop)"
  systemctl restart k3s
  for _ in $(seq 1 60); do $KUBECTL get nodes --no-headers 2>/dev/null | grep -q ' Ready ' && break; sleep 2; done
  $KUBECTL get nodes --no-headers | grep -q ' Ready ' || { echo "node not Ready: journalctl -u k3s -n 100" >&2; exit 1; }
  [ "$(live_value)" = false ] || { echo "$FLAG is still not false in $LIVE after the restart" >&2; exit 1; }
  say "$FLAG=false is live."
fi

# ─── 4. Smoke tests ──────────────────────────────────────────────────────────
$KUBECTL apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: Namespace
metadata:
  name: mindforge-labs
EOF
$KUBECTL delete pod sysbox-fixcheck -n mindforge-labs --ignore-not-found --now >/dev/null
$KUBECTL apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: Pod
metadata:
  name: sysbox-fixcheck
  namespace: mindforge-labs
spec:
  runtimeClassName: sysbox-runc
  hostUsers: false
  restartPolicy: Never
  containers:
  - name: test
    image: busybox:1.36
    command: ["sh", "-c", "echo sysbox-ok; sleep 20"]
EOF
phase=
for _ in $(seq 1 45); do
  phase=$($KUBECTL get pod sysbox-fixcheck -n mindforge-labs -o jsonpath='{.status.phase}' 2>/dev/null || true)
  [ "$phase" = Running ] || [ "$phase" = Succeeded ] || [ "$phase" = Failed ] && break
  sleep 2
done
if [ "$phase" != Running ] && [ "$phase" != Succeeded ]; then
  $KUBECTL describe pod sysbox-fixcheck -n mindforge-labs | tail -n 15
  $KUBECTL delete pod sysbox-fixcheck -n mindforge-labs --ignore-not-found --now >/dev/null
  echo "sysbox Pod still does not start (phase '$phase'); the event above names the next blocker" >&2
  exit 1
fi
$KUBECTL delete pod sysbox-fixcheck -n mindforge-labs --ignore-not-found --now >/dev/null
say "sysbox Pod starts: OK"

IMG=${LAB_DOCKER_SYSBOX_IMAGE:-localhost:5000/mindforge/lab-docker-sysbox:27}
$KUBECTL delete pod sysbox-dockercheck -n mindforge-labs --ignore-not-found --now >/dev/null
$KUBECTL apply -f - >/dev/null <<EOF
apiVersion: v1
kind: Pod
metadata:
  name: sysbox-dockercheck
  namespace: mindforge-labs
spec:
  runtimeClassName: sysbox-runc
  hostUsers: false
  restartPolicy: Never
  containers:
  - name: sandbox
    image: $IMG
EOF
ok=false
for _ in $(seq 1 60); do
  if $KUBECTL exec -n mindforge-labs sysbox-dockercheck -- sh -c 'docker info >/dev/null 2>&1 && docker run --rm alpine echo nested-ok' 2>/dev/null | grep -q nested-ok; then ok=true; break; fi
  sleep 3
done
$KUBECTL logs -n mindforge-labs sysbox-dockercheck 2>&1 | tail -n 5 || true
$KUBECTL delete pod sysbox-dockercheck -n mindforge-labs --ignore-not-found --now >/dev/null
$ok || { echo "nested 'docker run' did not work in $IMG (image pulled? entrypoint log above)" >&2; exit 1; }
say "nested docker run: OK"
