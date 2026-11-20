#!/bin/bash
set -euo pipefail
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p /home/labuser/work/day-32
# The platform team's service: revision 1 is good, revision 2 is a bad release. Seeded once.
if ! kubectl get deployment api >/dev/null 2>&1; then
  kubectl create deployment api --image=nginx:1.25 --replicas=2
  kubectl rollout status deployment/api --timeout=90s
  kubectl set image deployment/api nginx=nginx:1.99-broken
  kubectl rollout status deployment/api --timeout=90s
fi
