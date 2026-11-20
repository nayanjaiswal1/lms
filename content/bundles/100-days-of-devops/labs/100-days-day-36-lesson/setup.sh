#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-36
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p "$D"
kubectl create namespace qos --dry-run=client -o yaml | kubectl apply -f - >/dev/null
kubectl create namespace team-a --dry-run=client -o yaml | kubectl apply -f - >/dev/null
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 36 runs on a real Kubernetes control plane whose nodes are simulated.
The scheduler, quota and limit admission, and QoS classification are real.
Probes are stored and validated but never run: nothing here executes a container.
The shop app (task 3) needs up to 50 seconds to start, then answers /ready and /healthz on port 8080.
EOF
  touch "$D/.seeded"
fi
