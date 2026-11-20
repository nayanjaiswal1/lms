#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-38
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p "$D"
for ns in stateful batch ops; do kubectl create namespace $ns --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
# Pre-created disks (no provisioner here) and a second, tainted node.
for i in 0 1 2; do
  kubectl apply -f - >/dev/null <<EOF
apiVersion: v1
kind: PersistentVolume
metadata: {name: ss-pv-$i}
spec:
  capacity: {storage: 1Gi}
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  hostPath: {path: /data/ss-$i}
EOF
done
kubectl apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: Node
metadata:
  name: node-gpu
  labels: {kubernetes.io/hostname: node-gpu, kubernetes.io/os: linux, accelerator: nvidia}
  annotations: {kwok.x-k8s.io/node: fake}
spec:
  taints: [{key: dedicated, value: gpu, effect: NoSchedule}]
status:
  allocatable: {cpu: "8", memory: 32Gi, pods: "110"}
  capacity: {cpu: "8", memory: 32Gi, pods: "110"}
EOF
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 38: namespaces stateful, batch and ops. Three disks (class "manual") wait for the StatefulSet.
A second node "node-gpu" carries the taint dedicated=gpu:NoSchedule. Pods are simulated: they start and jobs complete, but nothing runs inside them.
EOF
  touch "$D/.seeded"
fi
