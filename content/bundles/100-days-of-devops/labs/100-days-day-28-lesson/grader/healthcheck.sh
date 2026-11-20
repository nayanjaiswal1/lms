D=/home/labuser/work/day-28/health
cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
python3 - "$cfg" <<'PY' || exit 1
import json, re, sys
c = json.loads(sys.argv[1])["services"]
def fail(m): print(m); sys.exit(1)
def secs(s):
    if isinstance(s, (int, float)): return s / 1e9
    t = 0
    for n, u in re.findall(r"(\d+)(h|ms|m|s)", s): t += int(n) * {"h": 3600, "m": 60, "s": 1, "ms": 0.001}[u]
    return t
h = c["db"].get("healthcheck") or fail("db needs a healthcheck")
t = h.get("test") or fail("healthcheck needs a test")
if t[0] not in ("CMD", "CMD-SHELL"): fail("test: use CMD or CMD-SHELL")
if int(h.get("retries", 0)) < 3: fail("retries: at least 3, so one slow answer does not mark the container unhealthy")
if not h.get("start_period"): fail("start_period: give the database time to initialise before failures count")
if not h.get("interval") or not h.get("timeout"): fail("set both interval and timeout")
if secs(h["timeout"]) >= secs(h["interval"]): fail("timeout must be shorter than interval")
if not 1 <= secs(h["interval"]) <= 10: fail("interval: check every 1 to 10 seconds in this lab")
d = c["app"].get("depends_on") or {}
if (d.get("db") or {}).get("condition") != "service_healthy": fail("app must wait for the database to be healthy: depends_on: db: condition: service_healthy")
PY
P=d28h$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network rm "${P}_default" >/dev/null 2>&1
  docker volume ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker volume rm >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$T/"
(cd "$T" && timeout 60 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails or db never turns healthy:"; tail -3 "$T/up.log"; exit 1; }
cid() { docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$1"; }
db=$(cid db); app=$(cid app)
[ -n "$db" ] && [ -n "$app" ] || { echo "both db and app must be running after docker compose up -d"; exit 1; }
[ "$(docker inspect -f '{{.State.Health.Status}}' "$db")" = healthy ] || { echo "db must report healthy"; exit 1; }
saw=
for i in 1 2 3 4 5 6; do saw=$(docker exec "$app" cat /shared/app-saw 2>/dev/null) && [ -n "$saw" ] && break; sleep 0.5; done
[ "$saw" = db-was-ready ] || { echo "app started before the database was ready: the health test must succeed only once /shared/ready exists (a test such as true is healthy at once)"; exit 1; }
