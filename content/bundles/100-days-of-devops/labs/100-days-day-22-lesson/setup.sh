#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-22
mkdir -p "$D/app" "$D/broken" "$D/cli"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/app/app.py" <<'EOT'
import http.server
import os

HERE = os.path.dirname(os.path.abspath(__file__))
MESSAGE = open(os.path.join(HERE, "message.txt")).read().strip()


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = (MESSAGE + "\n").encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


http.server.HTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
EOT
  echo "hello from the app" > "$D/app/message.txt"
  printf '# This lab has no internet, so the app uses only the standard library.\n# Third-party packages would be listed here, one per line.\n' > "$D/app/requirements.txt"
  cat > "$D/broken/Dockerfile" <<'EOT'
FROM python:latest
RUN mkdir -p /srv
RUN echo built > /srv/BUILD
ADD app.py /srv/app.py
WORKDIR srv
USER root
CMD python3 /srv/app.py
EOT
  cat > "$D/broken/app.py" <<'EOT'
import http.server
import os

MESSAGE = os.environ.get("MESSAGE", "service up")


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        body = (MESSAGE + "\n").encode()
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass


http.server.HTTPServer(("0.0.0.0", 8080), Handler).serve_forever()
EOT
  printf '#!/bin/sh\necho "running with: $@"\n' > "$D/cli/run.sh"
  chmod +x "$D/cli/run.sh"
  echo "Only python:3.12-alpine, alpine:3.20 and busybox:1.36 are available here (no internet). Build with docker build, lint with hadolint." > "$D/README.txt"
  touch "$D/.seeded"
fi
chown -R labuser:labuser "$D"
