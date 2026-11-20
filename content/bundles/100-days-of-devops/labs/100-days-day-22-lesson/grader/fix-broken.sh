D=/home/labuser/work/day-22; B=$D/broken
[ -s "$B/Dockerfile" ] || { echo "broken/Dockerfile is missing"; exit 1; }
grep -qi 'hadolint ignore' "$B/Dockerfile" && { echo "fix the problems instead of silencing hadolint"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold info "$B/Dockerfile" 2>&1) || { echo "hadolint still reports problems:"; echo "$out" | head -8; exit 1; }
T=agv22b-$$; W=$(mktemp -d); L=$(mktemp)
trap 'docker rm -f $T-c >/dev/null 2>&1; docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
cp -a "$B/." "$W/"
docker build -q -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
cfg=$(docker image inspect $T --format '{{json .Config}}')
echo "$cfg" | jq -e '.WorkingDir == "/srv"' >/dev/null || { echo "the working directory must be /srv (WORKDIR /srv)"; exit 1; }
echo "$cfg" | jq -e '(.User // "") as $u | $u != "" and $u != "root" and $u != "0"' >/dev/null || { echo "the image must run as a non-root user (USER app)"; exit 1; }
tok=msg$RANDOM$RANDOM
docker run -d --name $T-c -e MESSAGE=$tok -p 127.0.0.1::8080 $T >/dev/null || { echo "the container does not start"; exit 1; }
port=$(docker port $T-c 8080/tcp | head -1 | sed 's/.*://')
got=""
for i in $(seq 1 30); do got=$(curl -sf -m 1 "localhost:$port") && break; sleep 0.2; done
[ "$got" = "$tok" ] || { echo "the app does not answer on port 8080 with the MESSAGE value (is /srv/app.py started?)"; exit 1; }
[ "$(docker exec $T-c cat /srv/BUILD 2>/dev/null)" = "built" ] || { echo "/srv/BUILD with the text built must still exist"; exit 1; }
[ "$(docker exec $T-c id -u)" != "0" ] || { echo "the container still runs as root"; exit 1; }
docker exec $T-c cat /proc/1/cmdline | tr '\0' ' ' | grep -q '^python3\? /srv/app.py' || { echo "python must be process 1 running /srv/app.py: use the exec form CMD [\"python3\", \"/srv/app.py\"]"; exit 1; }
