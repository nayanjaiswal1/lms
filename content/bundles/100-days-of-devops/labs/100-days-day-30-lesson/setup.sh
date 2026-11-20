#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-30
mkdir -p "$D/build/app_src" "$D/build/config" "$D/stack" "$D/release"
for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
# three versions of svc in the lab registry; latest was never moved and is stale
if ! curl -sf http://localhost:5000/v2/svc/tags/list | grep -q '"2.10.0"'; then
  B=$(mktemp -d)
  for V in 2.9.0 2.10.0; do
    printf 'FROM busybox:1.36\nRUN echo "svc v%s" > /version\nCMD ["sh", "-c", "cat /version; sleep 600"]\n' "$V" > "$B/Dockerfile"
    docker build -q -t "localhost:5000/svc:$V" "$B" >/dev/null
  done
  rm -rf "$B"
  docker tag localhost:5000/svc:2.10.0 localhost:5000/svc:2.10
  docker tag localhost:5000/svc:2.9.0 localhost:5000/svc:latest
  docker push -q -a localhost:5000/svc >/dev/null
  # drop the local copies so that compose has to pull from the registry
  docker image rm localhost:5000/svc:2.9.0 localhost:5000/svc:2.10.0 localhost:5000/svc:2.10 localhost:5000/svc:latest >/dev/null
fi
if [ ! -e "$D/.seeded" ]; then
  printf 'release=r%s\n' "$(openssl rand -hex 3)" > "$D/build/config/app.conf"
  cat > "$D/build/app_src/main.py" <<'EOT'
from http.server import BaseHTTPRequestHandler, HTTPServer

CONF = open("/app/app.conf").read().strip()


class H(BaseHTTPRequestHandler):
    def do_GET(self):
        body = ("service " + CONF).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


HTTPServer(("", 8080), H).serve_forever()
EOT
  cat > "$D/build/Dockerfile" <<'EOT'
FROM python:3.12-alpine as base
WORKDIR app
COPY conf/app.conf /app
RUN python -m py_compile main.py
COPY src/ .
EXPOSE 80808
CMD python main.py
EOT
  cat > "$D/stack/compose.yaml" <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports: ["8080:80"]
    depends_on: [api, cachee]
    restart: sometimes
  api:
    image: python:3.12-alpine
    command: ["python", "-m", "http.server", "5000"]
    ports: ["8080:5000"]
    networks: [backnet]
    depends_on:
      db:
        condition: service_healthy
  db:
    image: busybox:1.36
    command: ["sh", "-c", "sleep 600"]
    environment:
      DB_PASS: ${DB_PASS}
    volumes:
      - data:/var/lib/db
EOT
  cat > "$D/release/compose.yaml" <<EOT
services:
  web:
    image: localhost:5000/svc:2.10.1
  worker:
    image: localhost:5000/svc@sha256:$(printf 'not-the-right-image' | sha256sum | cut -d' ' -f1)
EOT
  cat > "$D/README.txt" <<'EOT'
build/    : a Dockerfile that does not build. Run docker build and read the error, then fix it.
stack/    : a compose file that fails. Fix errors one at a time with: docker compose config, then docker compose up -d
release/  : image references that do not resolve. The registry is localhost:5000 (curl localhost:5000/v2/svc/tags/list).
EOT
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
