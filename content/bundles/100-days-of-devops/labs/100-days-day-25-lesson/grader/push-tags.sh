D=/home/labuser/work/day-25
R=localhost:5000; N=team/app
ACC='Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
dg() { curl -sI -H "$ACC" "http://$R/v2/$N/manifests/$1" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}'; }
same() { local id; id=$(docker image inspect "app:$1" --format '{{.Id}}' 2>/dev/null); [ -n "$id" ] && { [ "$id" = "$(dg $1)" ] || [ "$id" = "$(cf $1)" ]; }; }
cf() { curl -s -H "$ACC" "http://$R/v2/$N/manifests/$1" | jq -r '.config.digest // empty'; }
a=$(dg 1.0); [ -n "$a" ] || { echo "$R/$N:1.0 is not in the registry yet"; exit 1; }
b=$(dg latest); [ -n "$b" ] || { echo "the tag latest does not exist yet"; exit 1; }
same 1.0 || { echo "the image behind 1.0 is not the local app:1.0: push app:1.0 unchanged"; exit 1; }
[ "$a" = "$b" ] || { echo "latest must point at the same manifest as 1.0 (one image, two names)"; exit 1; }
