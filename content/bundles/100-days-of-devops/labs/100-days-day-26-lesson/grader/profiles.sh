D=/home/labuser/work/day-26
cd "$D/profiles"
cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'web and worker must stay in the default set of services' '(.services|keys)==["web","worker"]'
cfg=$(docker compose --profile debug config --format json 2>&1) || { echo "docker compose --profile debug config fails"; exit 1; }
chk 'add a service named debug that only exists with --profile debug' '(.services|keys)==["debug","web","worker"]'
chk 'debug must use busybox:1.36' '.services.debug.image=="busybox:1.36"'
chk 'debug must run a long sleep so you can attach: command sleep ...' '.services.debug.command|tostring|test("sleep")'
chk 'web and worker must keep their original images' '.services.web.image=="nginx:1.27-alpine" and .services.worker.image=="busybox:1.36"'
P=mf26-prof
trap 'docker compose -p $P --profile debug down -t 0 >/dev/null 2>&1' EXIT
docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
svcs() { docker ps -a --filter label=com.docker.compose.project=$P --format '{{.Label "com.docker.compose.service"}}' | sort | paste -sd' ' -; }
docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
[ "$(svcs)" = "web worker" ] || { echo "a plain docker compose up must start only web and worker, it started: $(svcs)"; exit 1; }
docker compose -p $P --profile debug up -d >/dev/null 2>&1 || { echo "docker compose --profile debug up fails"; exit 1; }
[ "$(svcs)" = "debug web worker" ] || { echo "--profile debug must add the debug container, running now: $(svcs)"; exit 1; }
cid=$(docker compose -p $P --profile debug ps -q debug)
[ "$(docker inspect "$cid" --format '{{.State.Running}}')" = true ] || { echo "the debug container is not running"; exit 1; }
docker inspect "$cid" --format '{{.Config.Cmd}}' | grep -q sleep || { echo "the debug container does not run sleep"; exit 1; }
[ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}}')" != always ] || { echo "debug must not restart on its own"; exit 1; }
