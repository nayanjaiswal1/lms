D=/home/labuser/work/day-30/stack
cfg=$(cd "$D" && env -u DB_PASS docker compose config --format json 2>&1) || { echo "docker compose config still fails:"; echo "$cfg" | head -3; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'keep the three services web, api and db' '(.services|keys)==["api","db","web"]'
chk 'images must stay as they are' '.services.web.image=="nginx:1.27-alpine" and .services.api.image=="python:3.12-alpine" and .services.db.image=="busybox:1.36"'
chk 'two services publish the same host port: give every service its own' '[.services[].ports[]?.published]|(length==(unique|length))'
chk 'web must still be reachable on host port 8080 and api on another published port' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
chk 'api must still publish container port 5000' '.services.api.ports|map(select(.target==5000))|length==1'
chk 'the database needs a password that does not break when DB_PASS is unset (use a default or a required-variable message, not an empty value)' '.services.db.environment.DB_PASS|length>0'
chk 'db is waited for with service_healthy, so it needs a healthcheck' '.services.db.healthcheck.test|length>0'
chk 'the named volume must be declared at the top level' '.volumes|has("data")'
# run a copy on other host ports, so a stack the student already started cannot collide
P=d30c$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker network rm >/dev/null 2>&1
  docker volume ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker volume rm >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$T/"
printf 'services:\n  web:\n    ports: !override ["18031:80"]\n  api:\n    ports: !override ["18032:5000"]\n' > "$T/override.yaml"
(cd "$T" && env -u DB_PASS timeout 80 docker compose -p "$P" -f compose.yaml -f override.yaml up -d --wait --wait-timeout 60 >"$T/up.log" 2>&1) || { echo "docker compose up -d fails or a service never became ready:"; tail -3 "$T/up.log"; exit 1; }
for s in web api db; do
  [ -n "$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$s" --filter status=running)" ] || { echo "service $s is not running after docker compose up -d"; exit 1; }
done
curl -sf -m 3 localhost:18031 | grep -q nginx || { echo "web does not answer with the nginx page"; exit 1; }
curl -sf -m 3 localhost:18032 >/dev/null || { echo "api does not answer on its published port"; exit 1; }
[ -n "$(docker exec "$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=db")" printenv DB_PASS)" ] || { echo "the db container must receive a non-empty DB_PASS"; exit 1; }
