#!/usr/bin/env bash
# Cluster monitoring setup, run by every deploy path (deploy-by-hand.sh, deploy-ideapad.sh, deploy-remote-k3s.sh):
#   - kube-prometheus-stack (Prometheus + Grafana) in "monitoring": installed only when absent, never upgraded here
#   - Loki + Alloy in "logging": pod logs outlive the pod, so a deploy no longer erases them
#   - Loki registered as a Grafana datasource
#   - scrape targets, alert rules, dashboards
#   - alert mail (Alertmanager), only after the owner turned it on once with ALERTMANAGER=1 (docs/runbooks/alerts.md)
# Idempotent; needs helm + kubectl pointed at the cluster. A failure here must not block an app deploy, so callers
# treat a non-zero exit as a warning.
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../k8s/local-cluster-setup/monitoring"

KPS_VERSION=92.18.0
LOKI_VERSION=7.6.0
ALLOY_VERSION=1.15.0

# Chart downloads come from GitHub/CDNs and time out now and then.
retry() { local i; for i in 1 2 3; do "$@" && return 0; echo "attempt $i/3 failed: $*" >&2; sleep 5; done; return 1; }

helm repo add prometheus-community https://prometheus-community.github.io/helm-charts >/dev/null 2>&1 || true
helm repo add grafana https://grafana.github.io/helm-charts >/dev/null 2>&1 || true
retry helm repo update prometheus-community grafana

if ! helm status kps -n monitoring >/dev/null 2>&1; then
  retry helm upgrade --install kps prometheus-community/kube-prometheus-stack --version "$KPS_VERSION" \
    -n monitoring --create-namespace -f kps-values.yaml --wait --timeout 10m
fi

retry helm upgrade --install loki grafana/loki --version "$LOKI_VERSION" -n logging --create-namespace \
  -f loki-values.yaml --wait --timeout 10m
retry helm upgrade --install alloy grafana/alloy --version "$ALLOY_VERSION" -n logging \
  -f alloy-values.yaml --wait --timeout 10m
kubectl apply -f grafana-datasource.yaml
# kps Grafana's dashboard sidecar imports ConfigMaps labelled grafana_dashboard. The kps chart names its Prometheus
# datasource uid "prometheus"; the docker-compose Grafana uses "Prometheus".
sed 's/"uid": "Prometheus"/"uid": "prometheus"/' ../../../grafana/dashboards/mindforge-overview.json |
  kubectl -n monitoring create configmap mindforge-dashboards --from-file=mindforge-overview.json=/dev/stdin --dry-run=client -o yaml |
  kubectl label --local -f - grafana_dashboard=1 -o yaml | kubectl apply -f -
kubectl -n monitoring create configmap mindforge-load-test --from-file=load-test-dashboard.json --dry-run=client -o yaml |
  kubectl label --local -f - grafana_dashboard=1 -o yaml | kubectl apply -f -
kubectl apply -f disk-alerts.yaml -f mindforge-alerts.yaml -f pod-monitors.yaml

# Alert mail goes through the app's own SMTP account (SMTP_USER, SMTP_PASS, ALERT_EMAIL, optional EMAIL_FROM in the app
# Secret). Values travel in the environment or on stdin, never on a command line.
app_secret() { kubectl -n mindforge get secret mindforge-secrets -o "jsonpath={.data.$1}" | base64 -d; }
if [[ "${ALERTMANAGER:-}" == 1 ]] || kubectl -n monitoring get secret alertmanager-mindforge >/dev/null 2>&1; then
  SMTP_USER="$(app_secret SMTP_USER)"; SMTP_PASS="$(app_secret SMTP_PASS)"; ALERT_EMAIL="$(app_secret ALERT_EMAIL)"; EMAIL_FROM="$(app_secret EMAIL_FROM)"
  export SMTP_USER ALERT_EMAIL EMAIL_FROM
  [[ -n "$SMTP_USER" && -n "$SMTP_PASS" && -n "$ALERT_EMAIL" ]] ||
    { echo "alert mail needs SMTP_USER, SMTP_PASS and ALERT_EMAIL in the app secrets file" >&2; exit 1; }
  printf %s "$SMTP_PASS" | kubectl -n monitoring create secret generic alertmanager-smtp --from-file=smtp_pass=/dev/stdin --dry-run=client -o yaml | kubectl apply -f -
  python3 render-alertmanager.py < alertmanager.yaml |
    kubectl -n monitoring create secret generic alertmanager-mindforge --from-file=alertmanager.yaml=/dev/stdin --dry-run=client -o yaml | kubectl apply -f -
  if [[ -z "$(kubectl -n monitoring get alertmanagers.monitoring.coreos.com -o name)" ]]; then
    # The installed chart version, not KPS_VERSION: this only switches Alertmanager on and must not upgrade the rest.
    installed="$(helm list -n monitoring --filter '^kps$' -o json | python3 -c 'import json,sys;print(json.load(sys.stdin)[0]["chart"].removeprefix("kube-prometheus-stack-"))')"
    retry helm upgrade kps prometheus-community/kube-prometheus-stack --version "$installed" -n monitoring \
      --reuse-values -f alertmanager-values.yaml --wait --timeout 10m
  fi
fi
echo "Logs: Grafana > Explore > Loki, e.g. {namespace=\"mindforge\", app=\"backend\"} |= \"/mcp\""
