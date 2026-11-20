#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
kubectl create namespace shop
kubectl apply -f /home/labuser/work/shop.yaml
kubectl rollout status deployment/checkout -n shop --timeout=60s
kubectl annotate deployment/checkout -n shop kubernetes.io/change-cause="v1: initial release"
# a bad release: requests far more CPU than any node has
kubectl set resources deployment/checkout -n shop -c checkout --requests=cpu=64,memory=64Mi
kubectl annotate deployment/checkout -n shop --overwrite kubernetes.io/change-cause="v2: new resource settings"
