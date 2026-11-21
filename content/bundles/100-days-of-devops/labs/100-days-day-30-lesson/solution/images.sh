D=/home/labuser/work/day-30/release
R=localhost:5000/svc
newest=$(curl -sf http://localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
dg=$(curl -sI -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' "http://localhost:5000/v2/svc/manifests/$newest" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
printf 'services:\n  web:\n    image: %s:%s\n  worker:\n    image: %s@%s\n' $R $newest $R "$dg" > $D/compose.yaml