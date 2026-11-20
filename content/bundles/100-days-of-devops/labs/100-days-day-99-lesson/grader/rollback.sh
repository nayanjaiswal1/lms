D=/home/labuser/work/day-99
T=$(mktemp -d); export PORT=19990 HEALTH_TIMEOUT=2
listener() { ss -ltnp "sport = :$PORT" 2>/dev/null | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2; }
cleanup() { p=$(listener); [ -n "$p" ] && kill "$p" 2>/dev/null; sleep 0.1; rm -rf "$T"; }
trap cleanup EXIT
[ -x "$D/deploy.sh" ] || { echo "deploy.sh is missing or not executable"; exit 1; }
mkdir -p "$T/r"; cp "$D/deploy.sh" "$T/r/"
mkart() { # mkart VERSION [main.py to use instead of the real one]
  local d=$T/src-$1; mkdir -p "$d"; cp "${2:-$D/.orig/main.py}" "$d/main.py"; echo "$1" > "$d/VERSION"
  tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - -C "$d" main.py VERSION | gzip -n > "$T/art-$1.tar.gz"
}
up() { curl -sf --max-time 1 "http://127.0.0.1:$PORT/$1"; }
deploy() { (cd "$T/r" && HEALTH_TIMEOUT=${2:-$HEALTH_TIMEOUT} ./deploy.sh "$T/art-$1.tar.gz" 2>&1); }
cur() { basename "$(readlink -f "$T/r/current")"; }
printf 'import sys\nsys.exit(1)\n' > "$T/crash.py"
printf 'import http.server, os\nclass H(http.server.BaseHTTPRequestHandler):\n    def do_GET(self):\n        self.send_response(500); self.end_headers()\nhttp.server.HTTPServer(("127.0.0.1", int(os.environ["PORT"])), H).serve_forever()\n' > "$T/sick.py"
mkart 4.1.0; mkart 5.0.0 "$T/crash.py"; mkart 5.0.1 "$T/sick.py"
out=$(deploy 4.1.0 4); [ $? = 0 ] || { echo "the first good deploy failed: $out"; exit 1; }
out=$(deploy 5.0.0); rc=$?
[ "$rc" != 0 ] || { echo "deploying an artifact that crashes at start must exit non-zero"; exit 1; }
[ "$(cur)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.0, current must point at 4.1.0 again, not at $(cur)"; exit 1; }
[ "$(up version)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.0 the old version 4.1.0 must be serving again"; exit 1; }
out=$(deploy 5.0.1 1); rc=$?
[ "$rc" != 0 ] || { echo "deploying an artifact whose /healthz fails must exit non-zero"; exit 1; }
[ "$(cur)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.1, current must point at 4.1.0 again, not at $(cur)"; exit 1; }
[ "$(up version)" = 4.1.0 ] && up healthz >/dev/null || { echo "after the failed deploy of 5.0.1 the old version must be healthy and serving"; exit 1; }
[ -d "$T/r/releases/5.0.1" ] || { echo "keep the failed release on disk for the post-mortem"; exit 1; }
