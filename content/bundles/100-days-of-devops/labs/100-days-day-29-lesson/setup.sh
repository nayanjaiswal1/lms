#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-29
mkdir -p "$D/harden" "$D/runtime"
for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
# the "approved" base image: python:3.12-alpine mirrored into the lab registry, which gives it a digest
if ! curl -sf http://localhost:5000/v2/base/python/tags/list | grep -q '3.12-alpine'; then
  docker tag python:3.12-alpine localhost:5000/base/python:3.12-alpine
  docker push -q localhost:5000/base/python:3.12-alpine >/dev/null
fi
DG=$(curl -sI -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' http://localhost:5000/v2/base/python/manifests/3.12-alpine | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
printf 'localhost:5000/base/python %s\n' "$DG" > "$D/harden/base-images.lock"
if [ ! -e "$D/.seeded" ]; then
  # the image to audit: a random secret variable and secret file per lab, plus harmless decoys
  ENVS=(STRIPE_SECRET SMTP_PASSWD PAYMENTS_API_KEY)
  FILES=(etc/app/tls.key opt/deploy/id_rsa home/app/.env)
  K=${ENVS[$((RANDOM % 3))]}; F=${FILES[$((RANDOM % 3))]}
  B=$(mktemp -d)
  mkdir -p "$B/payload/$(dirname "$F")" "$B/payload/srv"
  printf 'material=%s\n' "$(openssl rand -hex 8)" > "$B/payload/$F"
  printf 'listen=8080\n' > "$B/payload/srv/app.conf"
  cat > "$B/Dockerfile" <<EOT
FROM alpine:3.20
ENV APP_ENV=production LOG_LEVEL=info $K=$(openssl rand -hex 8)
COPY payload/ /
RUN rm -f /$F
CMD ["sleep", "600"]
EOT
  docker build -q -t app:1.0 "$B" >/dev/null
  rm -rf "$B"
  cat > "$D/harden/app.py" <<'EOT'
from http.server import BaseHTTPRequestHandler, HTTPServer
import os


class H(BaseHTTPRequestHandler):
    def do_GET(self):
        body = ("uid=%d" % os.getuid()).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


HTTPServer(("", 8080), H).serve_forever()
EOT
  printf 'DB_PASSWORD=%s\nAPI_TOKEN=%s\n' "$(openssl rand -hex 6)" "$(openssl rand -hex 6)" > "$D/harden/.env"
  cat > "$D/runtime/server.py" <<'EOT'
import http.server, json, os


def probe(path):
    try:
        with open(os.path.join(path, "probe-%d" % os.getpid()), "w"):
            pass
        os.remove(os.path.join(path, "probe-%d" % os.getpid()))
        return True
    except OSError:
        return False


class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        st = dict(l.split(":\t", 1) for l in open("/proc/self/status").read().splitlines() if ":\t" in l)
        body = json.dumps({
            "uid": os.getuid(),
            "cap_eff": st["CapEff"].strip(),
            "no_new_privs": st["NoNewPrivs"].strip(),
            "root_fs_writable": probe("/var/tmp"),
            "tmp_writable": probe("/tmp"),
            "docker_sock": os.path.exists("/var/run/docker.sock"),
        }).encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


http.server.HTTPServer(("", 8080), H).serve_forever()
EOT
  cat > "$D/runtime/compose.yaml" <<'EOT'
services:
  app:
    image: python:3.12-alpine
    command: ["python", "/srv/server.py"]
    privileged: true
    cap_add: [SYS_ADMIN]
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - ./server.py:/srv/server.py:ro
    ports: ["8080:8080"]
EOT
  cat > "$D/README.txt" <<'EOT'
audit: the image app:1.0 is already on this machine (docker image inspect, docker history, docker save | tar)
harden: write harden/Dockerfile and harden/.dockerignore; harden/base-images.lock lists the approved base image and its digest
runtime: harden runtime/compose.yaml
EOT
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
