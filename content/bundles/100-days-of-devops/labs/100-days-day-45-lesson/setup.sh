#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
# Seed the broken environment once; the state is the cluster, so a second run must not undo repairs.
if ! kubectl get namespace d45 >/dev/null 2>&1; then
  kubectl create namespace d45 >/dev/null
  kubectl create namespace d45-batch >/dev/null
  kubectl create namespace d45-secure >/dev/null
  kubectl label namespace d45-secure pod-security.kubernetes.io/enforce=restricted >/dev/null
  kubectl apply -f - >/dev/null <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata: {name: report, namespace: d45}
spec:
  replicas: 2
  selector: {matchLabels: {app: report}}
  template:
    metadata: {labels: {app: report}}
    spec:
      nodeSelector: {disk: nvme}
      containers:
      - {name: report, image: "busybox:1.36", command: ["sleep", "3600"]}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: worker, namespace: d45}
spec:
  replicas: 2
  selector: {matchLabels: {app: worker}}
  template:
    metadata: {labels: {app: worker}}
    spec:
      containers:
      - name: worker
        image: busybox:1.36
        command: ["sleep", "3600"]
        resources:
          requests: {cpu: "64", memory: 1Gi}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: web, namespace: d45}
spec:
  replicas: 2
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      containers:
      - {name: web, image: "nginx:1.27"}
---
apiVersion: v1
kind: Service
metadata: {name: web, namespace: d45}
spec:
  selector: {app: webb}
  ports:
  - {port: 80}
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata: {name: data, namespace: d45}
spec:
  accessModes: [ReadWriteOnce]
  storageClassName: manual
  resources: {requests: {storage: 5Gi}}
---
apiVersion: v1
kind: ResourceQuota
metadata: {name: pods-quota, namespace: d45-batch}
spec:
  hard: {pods: "2"}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: batch, namespace: d45-batch}
spec:
  replicas: 4
  selector: {matchLabels: {app: batch}}
  template:
    metadata: {labels: {app: batch}}
    spec:
      containers:
      - {name: batch, image: "busybox:1.36", command: ["sleep", "3600"]}
---
apiVersion: apps/v1
kind: Deployment
metadata: {name: secure, namespace: d45-secure}
spec:
  replicas: 2
  selector: {matchLabels: {app: secure}}
  template:
    metadata: {labels: {app: secure}}
    spec:
      containers:
      - {name: secure, image: "nginx:1.27"}
EOF
fi
