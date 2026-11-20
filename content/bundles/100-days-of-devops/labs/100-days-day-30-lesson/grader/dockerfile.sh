D=/home/labuser/work/day-30/build; F=$D/Dockerfile
out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
P=d30b$$; T=$(mktemp -d)
cleanup() { docker rm -f "$P" >/dev/null 2>&1; docker rmi -f "$P:t" >/dev/null 2>&1; rm -rf "$T"; }
trap cleanup EXIT
# build from a copy whose app.conf has a value the student never saw
cp -a "$D" "$T/ctx"
fresh=fresh-$RANDOM-$RANDOM
printf 'release=%s\n' "$fresh" > "$T/ctx/config/app.conf"
docker build -q -t "$P:t" "$T/ctx" >"$T/build.log" 2>&1 || { echo "docker build fails:"; tail -4 "$T/build.log"; exit 1; }
ins=$(docker image inspect "$P:t" | jq '.[0].Config')
jq -e '(.ExposedPorts // {})|keys==["8080/tcp"]' <<<"$ins" >/dev/null || { echo "EXPOSE the port the app listens on: 8080"; exit 1; }
jq -e '.Cmd[0]=="python"' <<<"$ins" >/dev/null || { echo "CMD must be in exec form (a JSON array) starting python, so the app receives signals"; exit 1; }
jq -e '.WorkingDir=="/app"' <<<"$ins" >/dev/null || { echo "the working directory must be /app"; exit 1; }
docker run -d --name "$P" -p 18030:8080 "$P:t" >/dev/null || { echo "the container does not start"; exit 1; }
body=
for i in $(seq 1 20); do body=$(curl -s -m 2 localhost:18030) && [ -n "$body" ] && break; sleep 0.5; done
[ -n "$body" ] || { echo "nothing answers on port 8080: docker logs shows why"; docker logs "$P" 2>&1 | tail -3; exit 1; }
case "$body" in *"release=$fresh"*) ;; *) echo "the app answered but app.conf is not the one from the build context at /app/app.conf (got: $body)"; exit 1;; esac
