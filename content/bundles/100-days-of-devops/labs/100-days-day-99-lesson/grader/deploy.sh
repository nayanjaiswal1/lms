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
mkart 4.1.0; mkart 4.2.0
out=$(deploy 4.1.0); rc=$?
[ "$rc" = 0 ] || { echo "deploying a good artifact must exit 0, got $rc: $out"; exit 1; }
[ "$(up version)" = 4.1.0 ] || { echo "after the deploy the service must answer 4.1.0 on /version (port $PORT)"; exit 1; }
[ "$(cur)" = 4.1.0 ] || { echo "current must point at releases/4.1.0"; exit 1; }
p1=$(listener); [ -n "$p1" ] || { echo "nothing is listening on port $PORT"; exit 1; }
out=$(deploy 4.2.0); rc=$?
[ "$rc" = 0 ] || { echo "deploying the next good artifact must exit 0, got $rc: $out"; exit 1; }
[ "$(up version)" = 4.2.0 ] && [ "$(cur)" = 4.2.0 ] || { echo "after deploying 4.2.0 the service and current must both be at 4.2.0"; exit 1; }
[ -d "$T/r/releases/4.1.0" ] || { echo "old releases must stay on disk so you can roll back"; exit 1; }
p2=$(listener); [ "$p2" != "$p1" ] && ! kill -0 "$p1" 2>/dev/null || { echo "the old process must be stopped and replaced by a new one"; exit 1; }
[ -e "$T/r/current" ] && [ -L "$T/r/current" ] || { echo "current must be a symlink to the live release"; exit 1; }
