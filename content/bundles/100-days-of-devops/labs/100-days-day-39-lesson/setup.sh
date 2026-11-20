#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-39
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p "$D"
for ns in shop prod; do kubectl create namespace $ns --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
# Three services in the shop namespace. Note that their service ports differ.
for spec in web:80 api:8080 admin:9000; do
  n=${spec%%:*}; p=${spec##*:}
  kubectl apply -n shop -f - >/dev/null <<EOF
apiVersion: apps/v1
kind: Deployment
metadata: {name: $n}
spec:
  replicas: 1
  selector: {matchLabels: {app: $n}}
  template:
    metadata: {labels: {app: $n}}
    spec:
      containers: [{name: $n, image: "nginx:1.27", ports: [{containerPort: $p}]}]
---
apiVersion: v1
kind: Service
metadata: {name: $n-svc}
spec:
  selector: {app: $n}
  ports: [{port: $p, targetPort: $p}]
EOF
done
# A TLS secret for the host the ingress will serve.
if ! kubectl -n shop get secret shop-tls >/dev/null 2>&1; then
  T=$(mktemp -d)
  openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj "/CN=shop.example.com" -keyout "$T/k" -out "$T/c" >/dev/null 2>&1
  kubectl -n shop create secret tls shop-tls --cert="$T/c" --key="$T/k" >/dev/null
  rm -rf "$T"
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 39. Namespace shop: services web-svc (80), api-svc (8080), admin-svc (9000) and the TLS secret shop-tls.
Namespace prod: empty, for the network policies.
This cluster stores Ingress and NetworkPolicy objects and validates them, but has no ingress controller and no network plugin: nothing is routed or blocked here.
EOF
  touch "$D/.seeded"
fi
