#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-25
mkdir -p "$D/app1" "$D/app2"
if [ ! -e "$D/.seeded" ]; then
  for v in 1 2; do
    printf 'FROM busybox:1.36\nENV APP_VERSION=%s.0\nCMD ["sh","-c","echo app version $APP_VERSION; exec sleep 3600"]\n' "$v" > "$D/app$v/Dockerfile"
  done
  cat > "$D/README.txt" <<'EOT'
Two images are built and ready locally: app:1.0 and app:2.0.
A registry (registry:2) listens on localhost:5000 over plain HTTP and is empty.
Push with docker tag + docker push, inspect it with its HTTP API:
    curl -s localhost:5000/v2/_catalog
    curl -s localhost:5000/v2/team/app/tags/list
EOT
  touch "$D/.seeded"
fi
for v in 1.0 2.0; do
  docker image inspect "app:$v" >/dev/null 2>&1 || docker build -q -t "app:$v" "$D/app${v%%.*}" >/dev/null 2>&1
done
chown -R labuser:labuser "$D"
