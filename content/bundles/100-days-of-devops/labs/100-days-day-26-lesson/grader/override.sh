D=/home/labuser/work/day-26
cd "$D/layers"
sha256sum -c "$D/.orig/layers.sha" >/dev/null 2>&1 || { echo "do not edit compose.yaml: put your changes in compose.prod.yaml"; exit 1; }
[ -s compose.prod.yaml ] || { echo "write /home/labuser/work/day-26/layers/compose.prod.yaml"; exit 1; }
F="-f compose.yaml -f compose.prod.yaml"
cfg=$(docker compose $F config --format json 2>&1) || { echo "docker compose $F config fails:"; echo "$cfg" | head -4; exit 1; }
chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
chk 'web image must become localhost:5000/myapp:1.1' '.services.web.image=="localhost:5000/myapp:1.1"'
chk 'ports must be exactly 80 to 80 (the dev mapping 8080:80 has to be replaced, not extended)' '.services.web.ports|length==1 and .[0].published=="80" and .[0].target==80'
chk 'LOG_LEVEL must be warn' '.services.web.environment.LOG_LEVEL=="warn"'
chk 'FEATURE_X from the base file must survive the merge' '.services.web.environment.FEATURE_X=="on"'
chk 'web needs restart: always' '.services.web.restart=="always"'
chk 'limit web memory to 256m: deploy.resources.limits.memory' '.services.web.deploy.resources.limits.memory|tostring|test("^(268435456|256M)$")'
P=mf26-layers
trap 'docker compose -p $P $F down -t 0 -v >/dev/null 2>&1' EXIT
{ docker ps -aq --filter publish=8080; docker ps -aq --filter publish=80; } | xargs -r docker rm -f >/dev/null 2>&1
out=$(docker compose -p $P $F up -d 2>&1) || { echo "docker compose up fails:"; echo "$out" | tail -4; exit 1; }
got=""
for i in $(seq 1 20); do got=$(curl -s -m 2 localhost:80) && [ -n "$got" ] && break; sleep 0.5; done
[ "$got" = "version=1.1 level=warn feature=on" ] || { echo "localhost:80 answers '$got', expected 'version=1.1 level=warn feature=on'"; exit 1; }
curl -s -m 2 -o /dev/null localhost:8080 && { echo "the development port 8080 is still published"; exit 1; }
cid=$(docker compose -p $P $F ps -q web)
[ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}} {{.HostConfig.Memory}}')" = "always 268435456" ] || { echo "the running container needs restart always and a 256m memory limit"; exit 1; }
