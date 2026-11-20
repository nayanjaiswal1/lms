#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
# Three simulated worker nodes next to the built-in kwok-node. node-b is the "GPU" machine.
for n in node-a node-b node-c; do
kubectl apply -f - >/dev/null <<EOF
apiVersion: v1
kind: Node
metadata:
  name: $n
  labels: {kubernetes.io/hostname: $n, kubernetes.io/os: linux, type: kwok}
  annotations: {kwok.x-k8s.io/node: fake}
status:
  allocatable: {cpu: "8", memory: 32Gi, pods: "110"}
  capacity: {cpu: "8", memory: 32Gi, pods: "110"}
EOF
done
kubectl label node node-b pool=gpu --overwrite >/dev/null
kubectl label node kwok-node topology.kubernetes.io/zone=z1 --overwrite >/dev/null
kubectl label node node-a topology.kubernetes.io/zone=z2 --overwrite >/dev/null
kubectl label node node-c topology.kubernetes.io/zone=z3 --overwrite >/dev/null
kubectl create namespace d41 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
# A general purpose workload that is already running, spread over every node.
kubectl apply -f /home/labuser/work/web.yaml >/dev/null
