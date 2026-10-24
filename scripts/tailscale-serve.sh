#!/usr/bin/env bash
# One-time (idempotent) tailnet HTTPS setup for the dev box. Tailscale keeps the serve
# config across reboots, so run it once per machine; scripts/dev-k3s.sh only checks it.
#
# Serves on :8443, NOT :443: k3s servicelb publishes Traefik with hostPort 443, which
# captures tailnet :443 (self-signed "TRAEFIK DEFAULT CERT") before tailscaled sees it.
#   app:          https://<host>.<tailnet>.ts.net:8443/
#   lab terminal: wss://<host>.<tailnet>.ts.net:8443/lab-ws/ws   (labproxy, prefix stripped)
# Tailnet-only. Never `tailscale funnel`.
set -euo pipefail
FRONTEND_PORT="${FRONTEND_PORT:-3000}"
LABPROXY_PORT="${LABPROXY_LOCAL_PORT:-18081}"
HTTPS_PORT=8443

tailscale status >/dev/null 2>&1 || sudo tailscale up
# After this, the commands below (and later re-runs) no longer need root.
sudo tailscale set --operator="$USER"
tailscale serve --bg --https="$HTTPS_PORT" "http://127.0.0.1:$FRONTEND_PORT"
tailscale serve --bg --https="$HTTPS_PORT" --set-path=/lab-ws "http://127.0.0.1:$LABPROXY_PORT"
tailscale serve --https=443 off 2>/dev/null || true
tailscale serve status
