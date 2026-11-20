D=/home/labuser/work/day-25
d=$(curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/team/app/manifests/1.0 | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
printf 'services:\n  web:\n    image: localhost:5000/team/app@%s\n' "$d" > $D/compose.yaml
