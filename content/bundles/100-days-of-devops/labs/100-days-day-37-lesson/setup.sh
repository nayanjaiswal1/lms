#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-37
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
mkdir -p "$D/.orig"
kubectl create namespace storage --dry-run=client -o yaml | kubectl apply -f - >/dev/null
# Disks the platform team created up front: this cluster has no storage provisioner.
kubectl apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata: {name: pv-data, labels: {tier: db}}
spec:
  capacity: {storage: 3Gi}
  accessModes: [ReadWriteOnce]
  storageClassName: ""
  persistentVolumeReclaimPolicy: Retain
  hostPath: {path: /data/pv-data}
---
apiVersion: v1
kind: PersistentVolume
metadata: {name: pv-logs, labels: {tier: logs}}
spec:
  capacity: {storage: 10Gi}
  accessModes: [ReadWriteOnce, ReadWriteMany]
  storageClassName: ""
  persistentVolumeReclaimPolicy: Retain
  hostPath: {path: /data/pv-logs}
EOF
# A precious volume that is bound to a claim someone is about to delete.
if ! kubectl get pv pv-keep >/dev/null 2>&1; then
  kubectl apply -f - >/dev/null <<'EOF'
apiVersion: v1
kind: PersistentVolume
metadata: {name: pv-keep, labels: {data: precious}}
spec:
  capacity: {storage: 1Gi}
  accessModes: [ReadWriteOnce]
  storageClassName: archive
  persistentVolumeReclaimPolicy: Retain
  hostPath: {path: /data/pv-keep}
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: archive-claim, namespace: storage}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: archive
  resources: {requests: {storage: 1Gi}}
EOF
  for i in $(seq 1 20); do [ "$(kubectl get pv pv-keep -o jsonpath='{.status.phase}')" = Bound ] && break; sleep 1; done
  kubectl get pv pv-keep -o jsonpath='{.metadata.uid}' > "$D/.orig/pv-keep.uid"
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF'
Day 37 uses the namespace "storage". The PVs pv-data, pv-logs and pv-keep already exist.
There is no provisioner in this cluster: volumes are created by hand, the way they are for local or NFS disks.
EOF
  touch "$D/.seeded"
fi
