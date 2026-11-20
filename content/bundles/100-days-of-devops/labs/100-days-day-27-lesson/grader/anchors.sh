D=/home/labuser/work/day-27; cd "$D/anchors"
f=compose.yaml
cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
code=$(grep -v '^[[:space:]]*#' $f)
[ "$(grep -c 'max-size' <<<"$code")" = 1 ] || { echo "the logging options must be written once (found $(grep -c 'max-size' <<<"$code") times): use an anchor under an x- key and merge it with <<: *name"; exit 1; }
grep -q '^x-[A-Za-z0-9_-]*:' <<<"$code" || { echo "put the shared block under a top-level x- extension key"; exit 1; }
grep -q '&' <<<"$code" && grep -q '<<:' <<<"$code" || { echo "define an anchor (&name) and merge it into each service with <<: *name"; exit 1; }
[ "$(jq -S .services <<<"$cfg" | sha256sum)" = "$(sha256sum < "$D/.orig/anchors.json")" ] || { echo "the rendered services changed: the refactor must not change the result (compare docker compose config before and after)"; exit 1; }
P=mf27-anch
trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
for s in web api worker; do
  cid=$(docker compose -p $P ps -q $s)
  [ -n "$cid" ] || { echo "service $s did not start"; exit 1; }
  [ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}} {{index .HostConfig.LogConfig.Config "max-size"}} {{index .HostConfig.LogConfig.Config "max-file"}} {{.HostConfig.LogConfig.Type}}')" = "unless-stopped 10m 3 json-file" ] || { echo "$s does not run with restart unless-stopped and json-file rotation 10m x 3"; exit 1; }
done
