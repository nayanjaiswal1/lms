D=/home/labuser/work/day-27
[ -s "$D/volumes/compose.yaml" ] || { echo "write /home/labuser/work/day-27/volumes/compose.yaml"; exit 1; }
cd "$D/volumes"
cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'define two services: db and web' '(.services|keys)==["db","web"]'
chk 'db: image lab-db:1' '.services.db.image=="lab-db:1"'
chk 'web: image nginx with a version tag' '.services.web.image|test("^nginx:[0-9]")'
chk 'declare a named volume dbdata at the top level of the file' '.volumes|has("dbdata")'
chk 'db must mount the named volume dbdata at /var/lib/lab-db' '.services.db.volumes|map(select(.type=="volume" and .source=="dbdata" and .target=="/var/lib/lab-db"))|length==1'
chk 'web must bind mount ./site at /usr/share/nginx/html' '.services.web.volumes|map(select(.type=="bind" and (.source|endswith("/volumes/site")) and .target=="/usr/share/nginx/html"))|length==1'
chk 'the bind mount must be read only (read_only: true)' '.services.web.volumes|map(select(.type=="bind"))[0].read_only==true'
chk 'web needs a tmpfs at /var/cache/nginx for its scratch files' '.services.web.volumes|map(select(.type=="tmpfs" and .target=="/var/cache/nginx"))|length==1'
P=mf27-vol; probe=probe-$$.txt
trap 'rm -f "$D/volumes/site/$probe"; docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
count() { for i in $(seq 1 20); do c=$(docker compose -p $P exec -T db cat /var/lib/lab-db/count 2>/dev/null) && [ -n "$c" ] && { echo "$c"; return; }; sleep 0.5; done; }
docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
[ "$(count)" = 1 ] || { echo "the db did not start with a fresh data directory"; exit 1; }
docker compose -p $P down -t 0 >/dev/null 2>&1
docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails after down"; exit 1; }
[ "$(count)" = 2 ] || { echo "the data did not survive docker compose down: the db must keep /var/lib/lab-db on the named volume"; exit 1; }
tok=$RANDOM$RANDOM; echo "token-$tok" > "$D/volumes/site/$probe"
got=""; for i in $(seq 1 20); do got=$(docker compose -p $P exec -T web wget -qO- -T 2 "http://localhost/$probe" 2>/dev/null) && [ -n "$got" ] && break; sleep 0.5; done
[ "$got" = "token-$tok" ] || { echo "nginx does not serve the live content of ./site (bind mount at /usr/share/nginx/html)"; exit 1; }
docker compose -p $P exec -T web sh -c 'echo x > /usr/share/nginx/html/should-fail' >/dev/null 2>&1 && { echo "the site mount must be read only"; exit 1; }
docker compose -p $P exec -T web grep -q '^tmpfs /var/cache/nginx ' /proc/mounts || { echo "/var/cache/nginx must be a tmpfs mount"; exit 1; }
