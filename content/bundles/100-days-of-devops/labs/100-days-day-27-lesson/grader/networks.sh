D=/home/labuser/work/day-27
cd "$D/networks"
cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'keep the three services web, api and db' '(.services|keys)==["api","db","web"]'
chk 'declare two networks, frontend and backend (and no others)' '(.networks|keys)==["backend","frontend"]'
chk 'backend must be internal: true so it has no route to the outside' '.networks.backend.internal==true'
chk 'frontend must not be internal' '(.networks.frontend.internal // false)==false'
chk 'web must be attached to frontend only' '(.services.web.networks|keys)==["frontend"]'
chk 'api must be attached to both frontend and backend' '(.services.api.networks|keys)==["backend","frontend"]'
chk 'db must be attached to backend only' '(.services.db.networks|keys)==["backend"]'
chk 'web must still publish 8080 to 80' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
chk 'db must not publish any port' '(.services.db.ports // [])|length==0'
P=mf27-net
trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
ex() { docker compose -p $P exec -T "$@" 2>/dev/null; }
got=""; for i in $(seq 1 20); do got=$(ex api sh -c 'nc -w 2 db 5432 </dev/null') && [ "$got" = db-ok ] && break; sleep 0.5; done
[ "$got" = db-ok ] || { echo "api cannot reach db:5432 (they must share the backend network)"; exit 1; }
[ "$(ex web sh -c 'nc -w 2 db 5432 </dev/null')" != db-ok ] || { echo "web can still reach db: they must not share a network"; exit 1; }
ok=""; for i in $(seq 1 20); do ex web wget -qO- -T 2 http://api:5000/ >/dev/null && { ok=1; break; }; sleep 0.5; done
[ -n "$ok" ] || { echo "web cannot reach api:5000 (they must share the frontend network)"; exit 1; }
[ "$(curl -s -o /dev/null -m 3 -w '%{http_code}' localhost:8080)" = 200 ] || { echo "web does not answer on localhost:8080"; exit 1; }
[ "$(docker network inspect ${P}_backend --format '{{.Internal}}')" = true ] || { echo "the backend network is not internal in the daemon"; exit 1; }
ex db ip route | grep -q default && { echo "db has a default route: backend must be internal"; exit 1; }
exit 0
