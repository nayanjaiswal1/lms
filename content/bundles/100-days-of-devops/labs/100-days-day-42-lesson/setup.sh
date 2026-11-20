#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
kubectl create namespace d42 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
# Three workloads already running. The web PodDisruptionBudget was written by someone cautious.
kubectl apply -f /home/labuser/work/shop.yaml -f /home/labuser/work/db.yaml -f /home/labuser/work/web.yaml >/dev/null
