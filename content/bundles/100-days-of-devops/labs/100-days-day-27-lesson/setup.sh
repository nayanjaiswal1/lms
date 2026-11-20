#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-27
mkdir -p "$D/volumes/site" "$D/networks" "$D/anchors" "$D/.orig/labdb"
if [ ! -e "$D/.seeded" ]; then
  echo "<h1>hello</h1>" > "$D/volumes/site/index.html"
  cat > "$D/.orig/labdb/Dockerfile" <<'EOT'
FROM busybox:1.36
CMD ["sh", "-c", "mkdir -p /var/lib/lab-db; n=$(cat /var/lib/lab-db/count 2>/dev/null || echo 0); echo $((n+1)) > /var/lib/lab-db/count; while true; do echo db-ok | nc -l -p 5432; done"]
EOT
  cat > "$D/networks/compose.yaml" <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports: ["8080:80"]
  api:
    image: python:3.12-alpine
    command: ["python", "-m", "http.server", "5000"]
  db:
    image: lab-db:1
EOT
  cat > "$D/anchors/compose.yaml" <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    restart: unless-stopped
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
  api:
    image: busybox:1.36
    command: ["sleep", "3600"]
    restart: unless-stopped
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
  worker:
    image: busybox:1.36
    command: ["sleep", "3600"]
    restart: unless-stopped
    logging:
      driver: json-file
      options:
        max-size: "10m"
        max-file: "3"
EOT
  (cd "$D/anchors" && docker compose config --format json | jq -S .services > "$D/.orig/anchors.json")
  cat > "$D/README.txt" <<'EOT'
Real Docker daemon. lab-db:1 is a tiny stand-in database already built here: it counts its starts in
/var/lib/lab-db/count and answers "db-ok" on port 5432. Only alpine, busybox, nginx and python-alpine exist otherwise.
EOT
  touch "$D/.seeded"
fi
docker image inspect lab-db:1 >/dev/null 2>&1 || docker build -q -t lab-db:1 "$D/.orig/labdb" >/dev/null 2>&1
chown -R labuser:labuser "$D"
