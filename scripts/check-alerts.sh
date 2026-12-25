#!/usr/bin/env bash
# Runs promtool test rules on the PrometheusRule files and amtool check-config on the Alertmanager config.
# Uses local binaries, else the prom/* images; skips when neither exists.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../k8s/local-cluster-setup/monitoring"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
for f in mindforge-alerts disk-alerts; do
  sed -n '/^spec:/,$p' "$f.yaml" | tail -n +2 | sed 's/^  //' > "$tmp/$f.yml"
done
cp tests/*.yml alertmanager.yaml "$tmp/"
cat "$tmp/mindforge-alerts.yml" > "$tmp/rules.yml"
chmod -R a+rX "$tmp"
run() {
  local bin="$1" img="$2"; shift 2
  if command -v "$bin" >/dev/null; then (cd "$tmp" && "$bin" "$@")
  elif command -v docker >/dev/null; then MSYS_NO_PATHCONV=1 docker run --rm --mount "type=bind,src=$(cygpath -m "$tmp" 2>/dev/null || echo "$tmp"),dst=/w" -w /w --entrypoint "/bin/$bin" "$img" "$@"
  else echo "$bin and docker missing; skipped" >&2; fi
}
run promtool prom/prometheus:v2.55.1 check rules rules.yml disk-alerts.yml
run promtool prom/prometheus:v2.55.1 test rules mindforge-alerts.test.yml
SMTP_USER='a"b' ALERT_EMAIL=to@example.invalid EMAIL_FROM=from@example.invalid \
  "$(command -v python3 || command -v python)" render-alertmanager.py < alertmanager.yaml > "$tmp/rendered.yaml"
am() { run amtool prom/alertmanager:v0.28.1 "$@"; }
am check-config alertmanager.yaml
am check-config rendered.yaml
route() { am config routes test --config.file=alertmanager.yaml --verify.receivers="$@"; }
route null alertname=Watchdog severity=none
route null alertname=CPUThrottlingHigh severity=info
route email alertname=BackendDown severity=critical namespace=mindforge
route email alertname=JobsFailing severity=warning
