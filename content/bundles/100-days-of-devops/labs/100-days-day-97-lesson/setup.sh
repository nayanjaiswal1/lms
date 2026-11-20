#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-97
mkdir -p "$D" /home/labuser/.svc97
if [ ! -e /home/labuser/.svc97/service.py ]; then
  cat > /home/labuser/.svc97/service.py <<'EOF2'
# The system under test: every request needs one of 4 workers for 40 ms. /stats counts served requests.
import http.server, threading, time
WORKERS = 4
sem = threading.BoundedSemaphore(WORKERS); lock = threading.Lock(); count = 0
class S(http.server.ThreadingHTTPServer):
    request_queue_size = 256
    daemon_threads = True
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        global count
        if self.path == "/stats":
            body = str(count).encode()
        else:
            with sem: time.sleep(0.04)
            with lock: count += 1
            body = b"ok\n"
        self.send_response(200); self.send_header("Content-Length", str(len(body))); self.end_headers(); self.wfile.write(body)
    def log_message(self, *a): pass
S(("127.0.0.1", 18970), H).serve_forever()
EOF2
fi
if ! curl -sf -m 1 http://127.0.0.1:18970/stats >/dev/null 2>&1; then
  setsid nohup python3 /home/labuser/.svc97/service.py >/dev/null 2>&1 </dev/null &
  for i in $(seq 40); do curl -sf -m 1 http://127.0.0.1:18970/stats >/dev/null 2>&1 && break; sleep 0.1; done
fi
if [ ! -e "$D/.seeded" ]; then
  cat > "$D/README.txt" <<'EOF2'
Day 97: capacity and load testing.
The service under test listens on http://127.0.0.1:18970/ (GET / answers ok).
ab (ApacheBench) is installed:  ab -n 200 -c 4 http://127.0.0.1:18970/
You write load.sh, knee.txt and plan.txt here.
EOF2
  touch "$D/.seeded"
fi
