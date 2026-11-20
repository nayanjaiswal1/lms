#!/bin/bash
set -euo pipefail
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
kubectl create namespace d43 --dry-run=client -o yaml | kubectl apply -f - >/dev/null
cd /home/labuser/work
# "legacy": an older chart that is already installed as release 1 with nginx 1.25.
if [ ! -d legacy ]; then
  mkdir -p legacy/templates
  cat > legacy/Chart.yaml <<'EOF'
apiVersion: v2
name: legacy
version: 0.1.0
appVersion: "1.25"
EOF
  cat > legacy/values.yaml <<'EOF'
replicaCount: 2
image:
  repository: nginx
  tag: "1.25"
EOF
  cat > legacy/templates/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: {{ .Release.Name }}
  template:
    metadata:
      labels:
        app: {{ .Release.Name }}
    spec:
      containers:
      - name: app
        image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
EOF
fi
helm status legacy -n d43 >/dev/null 2>&1 || helm install legacy ./legacy -n d43 >/dev/null
# "inventory": a chart someone published without testing it.
if [ ! -d inventory ]; then
  mkdir -p inventory/templates
  cat > inventory/Chart.yaml <<'EOF'
apiVersion: v2
name: inventory
version: 0.1.0
appVersion: "1.27"
EOF
  cat > inventory/values.yaml <<'EOF'
replicaCount: 2
image:
  repository: nginx
  tag: "1.27"
service:
  port: 80
EOF
  cat > inventory/templates/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Release.Name }}
spec:
  replicas: {{ .Values.replicaCnt }}
  selector:
    matchLabels:
      app.kubernetes.io/name: {{ .Release.Name }}
  template:
    metadata:
      labels:
        app.kubernetes.io/name: {{ .Release.Name }}
    spec:
      containers:
      - name: app
        image: "{{ .Values.image.repo }}:{{ .Values.image.tag }}"
EOF
  cat > inventory/templates/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: {{ .Release.Name }}
spec:
  selector:
    app: {{ .Release.Name }}
  ports:
  - port: {{ .Values.service.port }}
EOF
fi
