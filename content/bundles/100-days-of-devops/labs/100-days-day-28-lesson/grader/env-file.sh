D=/home/labuser/work/day-28/env
[ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-28/env/compose.yaml"; exit 1; }
[ -s "$D/.env" ] || { echo "create /home/labuser/work/day-28/env/.env with NGINX_TAG"; exit 1; }
P=d28e$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network rm "${P}_default" >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$D/.env" "$T/"
cfg=$(cd "$T" && env -u NGINX_TAG -u DB_HOST docker compose config --format json 2>&1) || { echo "docker compose config fails with your .env:"; echo "$cfg" | head -3; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'service web: image must be nginx:<NGINX_TAG> with NGINX_TAG from .env, rendering as nginx:1.27-alpine' '.services.web.image=="nginx:1.27-alpine"'
chk 'web environment DB_HOST must default to db' '.services.web.environment.DB_HOST=="db"'
mkdir "$T/noenv"; cp "$D/compose.yaml" "$T/noenv/"
err=$(cd "$T/noenv" && env -u NGINX_TAG docker compose config 2>&1) && { echo "without NGINX_TAG the file must fail loudly: use \${NGINX_TAG:?message} instead of a silent default"; exit 1; }
echo "$err" | grep -q NGINX_TAG || { echo "the error must name the missing variable NGINX_TAG"; exit 1; }
H=cache-$RANDOM
(cd "$T" && env -u NGINX_TAG DB_HOST=$H timeout 40 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=web")
[ -n "$c" ] || { echo "the web container is not running after docker compose up -d"; exit 1; }
[ "$(docker inspect -f '{{.Config.Image}}' "$c")" = "nginx:1.27-alpine" ] || { echo "the container must run nginx:1.27-alpine (tag from .env)"; exit 1; }
[ "$(docker exec "$c" printenv DB_HOST)" = "$H" ] || { echo "DB_HOST given in the shell must reach the container (the file only supplies a default)"; exit 1; }
