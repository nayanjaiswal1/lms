D=/home/labuser/work/day-26
[ -s "$D/stack/compose.yaml" ] || { echo "write /home/labuser/work/day-26/stack/compose.yaml"; exit 1; }
cd "$D/stack"
cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'define exactly three services: web, api, cache' '(.services|keys)==["api","cache","web"]'
chk 'web: image nginx with a version tag (not latest), for example nginx:1.27-alpine' '.services.web.image|test("^nginx:[0-9]")'
chk 'cache: image busybox with a version tag' '.services.cache.image|test("^busybox:[0-9]")'
chk 'web must publish host port 8080 to container port 80' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
chk 'api must be built from the local ./api directory (build: ./api)' '.services.api.build.context|endswith("/stack/api")'
chk 'web must depend on api' '.services.web.depends_on|has("api")'
chk 'api must depend on cache' '.services.api.depends_on|has("cache")'
chk 'the cache must not publish a port to the host: only web is public' '[.services.cache.ports,.services.api.ports]|map(.//[])|map(length)|add==0'
chk 'every service needs restart: unless-stopped' '[.services[].restart]|all(.=="unless-stopped")'
chk 'api needs APP_ENV=production in its environment' '.services.api.environment.APP_ENV=="production"'
P=mf26-stack
trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
out=$(docker compose -p $P up -d --build 2>&1) || { echo "docker compose up fails:"; echo "$out" | tail -4; exit 1; }
want="env=production cache=PONG"; got=""
for i in $(seq 1 20); do
  got=$(docker compose -p $P exec -T web wget -qO- -T 3 http://api:5000/ 2>/dev/null) && [ "$got" = "$want" ] && break
  sleep 0.5
done
[ "$got" = "$want" ] || { echo "asking api from the web container returned '$got', expected '$want' (api env, network and the cache service must all work)"; exit 1; }
[ "$(curl -s -o /dev/null -m 3 -w '%{http_code}' localhost:8080)" = 200 ] || { echo "web does not answer on localhost:8080"; exit 1; }
id() { docker compose -p $P ps -q "$1"; }
for s in web api cache; do
  [ "$(docker inspect "$(id $s)" --format '{{.HostConfig.RestartPolicy.Name}}')" = unless-stopped ] || { echo "$s does not run with restart unless-stopped"; exit 1; }
done
[ -z "$(docker port "$(id cache)")$(docker port "$(id api)")" ] || { echo "only web may publish a port"; exit 1; }
st() { docker inspect "$(id $1)" --format '{{.State.StartedAt}}'; }
c=$(st cache); a=$(st api); w=$(st web)
{ [[ "$c" < "$a" || "$c" == "$a" ]] && [[ "$a" < "$w" || "$a" == "$w" ]]; } || { echo "startup order is wrong: cache, then api, then web (depends_on)"; exit 1; }
