#!/bin/bash
set -euo pipefail
for i in $(seq 1 60); do kubectl cluster-info >/dev/null 2>&1 && break; sleep 1; done
kubectl cluster-info >/dev/null 2>&1 || { echo "cluster not ready"; exit 1; }
D=/home/labuser/work/day-34
mkdir -p "$D/.orig"
# Seeded once: a re-run must keep the same password the student already stored.
if [ ! -e "$D/.seeded" ]; then
  printf 'server.port=8080\nserver.mode=cluster\ncache.ttl=300\n' > "$D/app.properties"
  head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 16 > "$D/.orig/password.txt"
  cp "$D/.orig/password.txt" "$D/password.txt"
  touch "$D/.seeded"
fi
