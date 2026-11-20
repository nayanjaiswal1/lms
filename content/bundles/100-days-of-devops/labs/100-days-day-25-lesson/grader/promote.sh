R=localhost:5000; N=team/app
ACC='Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
dg() { curl -sI -H "$ACC" "http://$R/v2/$N/manifests/$1" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}'; }
cf() { curl -s -H "$ACC" "http://$R/v2/$N/manifests/$1" | jq -r '.config.digest // empty'; }
v1=$(dg 1.0); [ -n "$v1" ] || { echo "$N:1.0 is missing"; exit 1; }
v2=$(dg 2.0); [ -n "$v2" ] || { echo "push app:2.0 as the tag 2.0"; exit 1; }
[ "$(cf 2.0)" = "$(docker image inspect app:2.0 --format '{{.Id}}')" ] || { echo "2.0 must be the local app:2.0 pushed unchanged"; exit 1; }
[ "$(cf 1.0)" = "$(docker image inspect app:1.0 --format '{{.Id}}')" ] || { echo "1.0 must still be the original app:1.0"; exit 1; }
[ "$v1" != "$v2" ] || { echo "1.0 and 2.0 must be two different images"; exit 1; }
[ "$(dg latest)" = "$v2" ] || { echo "latest must now point at 2.0"; exit 1; }
[ "$(dg stable)" = "$v1" ] || { echo "create the tag stable on the old release (1.0) so a rollback target exists"; exit 1; }
pulled=$(docker pull $R/$N:stable 2>&1 | awk '/^Digest:/{print $2}')
[ "$pulled" = "$v1" ] || { echo "docker pull of the tag stable does not return the 1.0 manifest"; exit 1; }
