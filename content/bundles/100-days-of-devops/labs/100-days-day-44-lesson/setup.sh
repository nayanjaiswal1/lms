#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
for n in d44-dev d44-prod; do kubectl create namespace $n --dry-run=client -o yaml | kubectl apply -f - >/dev/null; done
cd /home/labuser/work
if [ ! -d base ]; then
  mkdir -p base overlays/dev overlays/prod
  cat > base/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: web
spec:
  replicas: 2
  selector:
    matchLabels: {app: web}
  template:
    metadata:
      labels: {app: web}
    spec:
      containers:
      - name: web
        image: nginx:1.25
        volumeMounts:
        - {name: config, mountPath: /etc/app}
      volumes:
      - name: config
        configMap: {name: app-config, optional: true}
EOF
  cat > base/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: web
spec:
  selector: {app: web}
  ports:
  - {port: 80}
EOF
  cat > base/kustomization.yaml <<'EOF'
resources:
- deployment.yaml
- service.yaml
EOF
fi
