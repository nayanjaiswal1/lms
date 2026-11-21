D=/home/labuser/work/day-30/release
R=localhost:5000/svc
[ -s "$D/compose.yaml" ] || { echo "compose.yaml is missing"; exit 1; }
cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -3; exit 1; }
newest=$(curl -sf http://localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
dg=$(curl -sI -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' "http://localhost:5000/v2/svc/manifests/$newest" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
web=$(jq -r '.services.web.image' <<<"$cfg"); worker=$(jq -r '.services.worker.image' <<<"$cfg")
[ "$web" = "$R:$newest" ] || { echo "web must run the newest released version tag (not latest, which can be stale): the registry knows the version tags, find the highest"; exit 1; }
[ "$worker" = "$R@$dg" ] || { echo "worker must be pinned by digest to the same image as web ($newest); its digest does not match the registry"; exit 1; }
# run it: both services must print the version they were built from
P=d30i$$; T=$(mktemp -d)
cleanup() {
  docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
  docker network ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker network rm >/dev/null 2>&1
  rm -rf "$T"
}
trap cleanup EXIT
cp "$D/compose.yaml" "$T/"
(cd "$T" && timeout 50 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails (a reference does not resolve?):"; tail -3 "$T/up.log"; exit 1; }
sleep 1
for s in web worker; do
  c=$(docker ps -aq --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$s")
  [ "$(docker logs "$c" 2>&1 | head -1)" = "svc v$newest" ] || { echo "service $s does not run svc v$newest"; exit 1; }
done
