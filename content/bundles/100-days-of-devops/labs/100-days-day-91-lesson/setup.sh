#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-91
mkdir -p "$D/.orig" "$D/release" "$D/keys" "$D/deploy"
if [ ! -e "$D/.seeded" ]; then
  mkdir -p "$D/app"
  printf 'requests==2.19.0\nFlask==3.0.3\n' > "$D/app/requirements.txt"
  printf 'from flask import Flask\napp = Flask(__name__)\n\n@app.get("/")\ndef index():\n    return "ok"\n' > "$D/app/main.py"
  tar --sort=name --mtime='UTC 2026-01-01' --owner=0 --group=0 --numeric-owner -cf - -C "$D" app | gzip -n > "$D/release/app-1.0.tar.gz"
  cp "$D/release/app-1.0.tar.gz" "$D/.orig/app-1.0.tar.gz"
  cat > "$D/digests.txt" <<'EOT'
# image reference -> content digest, as printed by "crane digest" on the registry
python:3.12-slim   sha256:3f1c0a6b9e5d2a47c8b1e0f9d4a3c2b1a0e9d8c7b6a5f4e3d2c1b0a9f8e7d6c5
python:3.11-slim   sha256:9a8b7c6d5e4f30211203f4e5d6c7b8a99a8b7c6d5e4f30211203f4e5d6c7b8a9
nginx:1.27         sha256:5d4c3b2a190807f6e5d4c3b2a190807f6e5d4c3b2a190807f6e5d4c3b2a19080
nginx:1.26         sha256:c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00c0ffee00
redis:7.4-alpine   sha256:7e6d5c4b3a291807e6d5c4b3a291807e6d5c4b3a291807e6d5c4b3a291807e6d
EOT
  cp "$D/digests.txt" "$D/.orig/digests.txt"
  cat > "$D/deploy/Dockerfile" <<'EOT'
FROM python:3.12-slim AS build
RUN pip install --no-cache-dir -r requirements.txt

FROM python:3.12-slim
COPY --from=build /usr/local/lib/python3.12 /usr/local/lib/python3.12
CMD ["python", "main.py"]
EOT
  cat > "$D/deploy/stack.yaml" <<'EOT'
apiVersion: apps/v1
kind: Deployment
metadata: {name: web}
spec:
  selector: {matchLabels: {app: web}}
  template:
    metadata: {labels: {app: web}}
    spec:
      containers:
      - name: proxy
        image: nginx:1.27
      - name: cache
        image: redis:7.4-alpine
EOT
  cp "$D/deploy/Dockerfile" "$D/.orig/Dockerfile"; cp "$D/deploy/stack.yaml" "$D/.orig/stack.yaml"
  cat > "$D/README.txt" <<'EOT'
Day 91: supply chain. cosign signs and verifies without any network when you use a
local key pair; set COSIGN_PASSWORD="" to skip the password prompt in this lab
(use a real password outside it). Offline flags: --tlog-upload=false when signing,
--insecure-ignore-tlog when verifying.
EOT
  touch "$D/.seeded"
fi
