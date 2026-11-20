#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-26
mkdir -p "$D/stack/api" "$D/profiles" "$D/layers" "$D/.orig/myapp"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/stack/api/app.py" <<'EOT'
import os, socket
from http.server import BaseHTTPRequestHandler, HTTPServer


def cache_reply():
    try:
        with socket.create_connection(("cache", 6379), timeout=2) as s:
            return s.recv(16).decode().strip()
    except OSError:
        return "down"


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = f"env={os.environ.get('APP_ENV', 'unset')} cache={cache_reply()}\n".encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


HTTPServer(("", 5000), Handler).serve_forever()
EOT
  printf 'FROM python:3.12-alpine\nWORKDIR /app\nCOPY app.py .\nCMD ["python", "app.py"]\n' > "$D/stack/api/Dockerfile"
  cat > "$D/profiles/compose.yaml" <<'EOT'
services:
  web:
    image: nginx:1.27-alpine
    ports:
      - "8080:80"
  worker:
    image: busybox:1.36
    command: ["sh", "-c", "echo worker up; sleep 3600"]
EOT
  cat > "$D/layers/compose.yaml" <<'EOT'
services:
  web:
    image: localhost:5000/myapp:1.0
    ports:
      - "8080:80"
    environment:
      LOG_LEVEL: info
      FEATURE_X: "on"
EOT
  sha256sum "$D/layers/compose.yaml" > "$D/.orig/layers.sha"
  cat > "$D/.orig/myapp/Dockerfile" <<'EOT'
FROM busybox:1.36
ARG VERSION
ENV VERSION=$VERSION
CMD ["sh", "-c", "mkdir -p /www && echo \"version=$VERSION level=$LOG_LEVEL feature=$FEATURE_X\" > /www/index.html && exec httpd -f -p 80 -h /www"]
EOT
  cat > "$D/README.txt" <<'EOT'
stack/    write compose.yaml here (api/ has the app and its Dockerfile)
profiles/ compose.yaml with web and worker
layers/   compose.yaml is the development file; images localhost:5000/myapp:1.0 and :1.1 are in the lab registry
Only alpine, busybox, nginx and python-alpine images exist locally (no internet).
EOT
  touch "$D/.seeded"
fi
# the app image for the layering task: two versions in the lab registry on localhost:5000
for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
for v in 1.0 1.1; do
  docker build -q --build-arg VERSION=$v -t localhost:5000/myapp:$v "$D/.orig/myapp" >/dev/null 2>&1
  docker push -q localhost:5000/myapp:$v >/dev/null 2>&1
done
chown -R labuser:labuser "$D"
