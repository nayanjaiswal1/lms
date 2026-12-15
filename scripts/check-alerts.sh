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
run() {
  local bin="$1" img="$2"; shift 2
  if command -v "$bin" >/dev/null; then (cd "$tmp" && "$bin" "$@")
  elif command -v docker >/dev/null; then MSYS_NO_PATHCONV=1 docker run --rm --mount "type=bind,src=$(cygpath -m "$tmp" 2>/dev/null || echo "$tmp"),dst=/w" -w /w --entrypoint "/bin/$bin" "$img" "$@"
  else echo "$bin and docker missing; skipped" >&2; fi
}
run promtool prom/prometheus:v2.55.1 check rules rules.yml disk-alerts.yml
run promtool prom/prometheus:v2.55.1 test rules mindforge-alerts.test.yml
mkdir -p "$tmp/secrets"; : > "$tmp/secrets/smtp_user"; : > "$tmp/secrets/smtp_pass"
run amtool prom/alertmanager:v0.27.0 check-config alertmanager.yaml
