#!/usr/bin/env bash
# Installs Loki + Alloy into namespace "logging" and registers Loki in the kps Grafana.
# Idempotent. Needs helm + kubectl pointed at the cluster. Logs survive pod replacement (deploys).
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/../k8s/local-cluster-setup/logging"

helm repo add grafana https://grafana.github.io/helm-charts >/dev/null 2>&1 || true
helm repo update grafana
helm upgrade --install loki grafana/loki -n logging --create-namespace -f loki-values.yaml --wait
helm upgrade --install alloy grafana/alloy -n logging -f alloy-values.yaml --wait
kubectl apply -f grafana-datasource.yaml
echo "Grafana > Explore > Loki, e.g. {namespace=\"mindforge\", app=\"backend\"} |= \"/mcp\""
