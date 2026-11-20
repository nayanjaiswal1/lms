#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-89
mkdir -p "$D/policy" "$D/manifests" "$D/data"
if [ ! -e "$D/.seeded" ]; then
  mk() { cat > "$D/manifests/$1.yaml"; }
  mk good-api <<'EOT'
apiVersion: apps/v1
kind: Deployment
metadata: {name: api}
spec:
  replicas: 2
  selector: {matchLabels: {app: api}}
  template:
    metadata: {labels: {app: api}}
    spec:
      containers:
      - name: api
        image: registry.example.test/shop/api:1.4.2
        resources:
          limits: {cpu: 500m, memory: 256Mi}
EOT
  mk bad-latest <<'EOT'
apiVersion: apps/v1
kind: Deployment
metadata: {name: web}
spec:
  replicas: 1
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      containers:
      - name: web
        image: nginx:latest
EOT
  mk bad-pod <<'EOT'
apiVersion: v1
kind: Pod
metadata: {name: debug}
spec:
  initContainers:
  - name: wait
    image: busybox
  containers:
  - name: shell
    image: docker.io/library/alpine:3.20
    resources:
      requests: {cpu: 100m}
EOT
  printf '{\n  "registries": {\n    "allowed": ["registry.example.test/"]\n  }\n}\n' > "$D/data/registries.json"
  cat > "$D/README.txt" <<'EOT'
Day 89: policy as code. Policies are Rego files in policy/ (package main), run
against the YAML in manifests/ with conftest:
  conftest test policy-flags manifests/*.yaml      (see: conftest test --help)
Unit tests run with: opa test policy/
EOT
  touch "$D/.seeded"
fi
