#!/usr/bin/env bash
# Cluster monitoring setup, run by every deploy path (Jenkins 'Monitoring' stage, deploy-remote-k3s.sh):
#   - kube-prometheus-stack (Prometheus + Grafana) in "monitoring": installed only when absent, never upgraded here
#   - Loki + Alloy in "logging": pod logs outlive the pod, so a deploy no longer erases them
#   - Loki registered as a Grafana datasource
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
kubectl apply -f disk-alerts.yaml -f mindforge-alerts.yaml
echo "Logs: Grafana > Explore > Loki, e.g. {namespace=\"mindforge\", app=\"backend\"} |= \"/mcp\""
