#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-94
mkdir -p "$D"
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/worker.sh" <<'EOF2'
#!/bin/bash
# A stand-in workload: records its pid in $PIDLOG, then "works" until it is told to stop.
echo $$ >> "${PIDLOG:-$(dirname "$0")/worker.pids}"
trap 'exit 0' TERM
while true; do sleep 0.2; done
EOF2
  cat > "$D/server.py" <<'EOF2'
# A tiny web service: GET / answers "ok <pid>". The port comes from $PORT.
import http.server, os
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        b = ("ok %d\n" % os.getpid()).encode()
        self.send_response(200); self.send_header("Content-Length", str(len(b))); self.end_headers(); self.wfile.write(b)
    def log_message(self, *a): pass
http.server.ThreadingHTTPServer(("127.0.0.1", int(os.environ["PORT"])), H).serve_forever()
EOF2
  chmod +x "$D/worker.sh"
  cat > "$D/README.txt" <<'EOF2'
Day 94: failure is normal, so test it on purpose.
  worker.sh   a workload that records its pid in worker.pids
  server.py   a tiny web service, port from $PORT
You write supervisor.sh, chaos.sh, ha.sh and probe.sh in this directory.
EOF2
  touch "$D/.seeded"
fi
