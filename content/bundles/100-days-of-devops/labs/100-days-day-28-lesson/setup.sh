#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-28
mkdir -p "$D/env" "$D/secrets" "$D/health" "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  head -c 12 /dev/urandom | base64 | tr -d '/+=' > "$D/secrets/db_password.txt"
  cp "$D/secrets/db_password.txt" "$D/.orig/pw"
  # alpine stands in for a database image (the lab has no internet to pull postgres)
  cat > "$D/secrets/compose.yaml" <<'EOT'
services:
  db:
    image: alpine:3.20
    command: ['sh', '-c', 'test -r "$$POSTGRES_PASSWORD_FILE" && echo password file found || echo no password file; sleep 600']
    environment:
      POSTGRES_PASSWORD: PLACEHOLDER
EOT
  sed -i "s/PLACEHOLDER/$(cat "$D/secrets/db_password.txt")/" "$D/secrets/compose.yaml"
  # db needs about 7 seconds, then creates /shared/ready; app records what it saw at its own start
  cat > "$D/health/compose.yaml" <<'EOT'
services:
  db:
    image: alpine:3.20
    command: ['sh', '-c', 'rm -f /shared/ready; sleep 7; touch /shared/ready; sleep 600']
    volumes:
      - shared:/shared
  app:
    image: alpine:3.20
    command: ['sh', '-c', 'if [ -f /shared/ready ]; then echo db-was-ready; else echo db-not-ready; fi > /shared/app-saw; sleep 600']
    volumes:
      - shared:/shared
    depends_on:
      - db
volumes:
  shared:
EOT
  echo "Real Docker daemon here: docker compose up -d, ps, exec, logs and inspect all work. No internet: only alpine:3.20, busybox:1.36, nginx:1.27-alpine and python:3.12-alpine exist." > "$D/README.txt"
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
