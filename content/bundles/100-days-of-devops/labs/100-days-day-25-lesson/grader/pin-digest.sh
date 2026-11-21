D=/home/labuser/work/day-25
R=localhost:5000; N=team/app
ACC='Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
d=$(curl -sI -H "$ACC" "http://$R/v2/$N/manifests/1.0" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
[ -n "$d" ] || { echo "push app:1.0 first (previous task)"; exit 1; }
[ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-25/compose.yaml"; exit 1; }
cd "$D"
cfg=$(docker compose -f compose.yaml config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
img=$(jq -r '.services.web.image // empty' <<<"$cfg")
[ -n "$img" ] || { echo "the compose file needs a service named web with an image"; exit 1; }
[ "$img" = "$R/$N@$d" ] || { echo "service web must reference the image by digest: $R/$N@<digest of 1.0>; got: $img"; exit 1; }
jq -e '.services|length==1' <<<"$cfg" >/dev/null || { echo "keep only the web service"; exit 1; }
P=mf25-pin; trap 'docker compose -p $P -f "$D/compose.yaml" down -t 0 >/dev/null 2>&1' EXIT
docker compose -p $P -f compose.yaml up -d >/dev/null 2>&1 || { echo "docker compose up fails for this file"; exit 1; }
cid=$(docker compose -p $P -f compose.yaml ps -q web)
[ -n "$cid" ] || { echo "the web container is not running"; exit 1; }
[ "$(docker inspect "$cid" --format '{{.Image}}')" = "$(docker image inspect app:1.0 --format '{{.Id}}')" ] || { echo "the running container is not the 1.0 image"; exit 1; }
for i in 1 2 3 4 5 6 7 8; do docker logs "$cid" 2>&1 | grep -q 'app version 1.0' && exit 0; sleep 0.5; done
echo "the container did not print app version 1.0"; exit 1
