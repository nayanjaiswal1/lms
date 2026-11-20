#!/bin/bash
set -euo pipefail
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p /home/labuser/work/day-33
# Two running workloads, and one service somebody mistyped. Seeded once so a re-run keeps the student's fix.
kubectl get deployment backend >/dev/null 2>&1 || kubectl create deployment backend --image=nginx:1.27 --replicas=2 --port=8080
kubectl get deployment frontend >/dev/null 2>&1 || kubectl create deployment frontend --image=nginx:1.27 --replicas=2 --port=80
kubectl rollout status deployment/backend --timeout=90s
kubectl rollout status deployment/frontend --timeout=90s
if ! kubectl get service broken-svc >/dev/null 2>&1; then
  kubectl create service clusterip broken-svc --tcp=80:8080
  kubectl set selector service broken-svc app=backnd
fi
