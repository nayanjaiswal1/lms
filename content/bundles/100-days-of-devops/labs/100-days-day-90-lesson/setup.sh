#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-90
mkdir -p "$D/.orig" "$D/k8s"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/k8s/deployment.yaml" <<'EOT'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: api
  namespace: payments
spec:
  replicas: 2
  selector:
    matchLabels: {app: api}
  template:
    metadata:
      labels: {app: api}
    spec:
      hostNetwork: true
      initContainers:
      - name: wait-db
        image: busybox:1.36
        command: ["sh", "-c", "until nc -z db 5432; do sleep 1; done"]
        securityContext:
          privileged: true
      containers:
      - name: api
        image: registry.example.test/pay/api:2.3.1
        ports:
        - containerPort: 8080
          hostPort: 8080
        securityContext:
          privileged: true
          runAsUser: 0
          capabilities:
            add: ["SYS_ADMIN", "NET_ADMIN"]
        volumeMounts:
        - name: docker-sock
          mountPath: /var/run/docker.sock
      volumes:
      - name: docker-sock
        hostPath:
          path: /var/run/docker.sock
EOT
  cp "$D/k8s/deployment.yaml" "$D/.orig/deployment.yaml"
  cat > "$D/README.txt" <<'EOT'
Day 90: Pod security, graded without a cluster. The manifests live in k8s/.
Validate the schema offline with:
  kubeconform -strict -kubernetes-version 1.31.0 \
    -schema-location '/opt/k8s-schemas/{{.NormalizedKubernetesVersion}}-standalone{{.StrictSuffix}}/{{.ResourceKind}}{{.KindSuffix}}.json' k8s/*.yaml
EOT
  touch "$D/.seeded"
fi
