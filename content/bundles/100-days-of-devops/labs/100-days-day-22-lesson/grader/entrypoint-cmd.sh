D=/home/labuser/work/day-22; C=$D/cli
[ -s "$C/Dockerfile" ] || { echo "write /home/labuser/work/day-22/cli/Dockerfile"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold warning "$C/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
T=agv22c-$$; L=$(mktemp)
trap 'docker rmi -f $T >/dev/null 2>&1; rm -f "$L"' EXIT
docker build -q -t $T "$C" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
cfg=$(docker image inspect $T --format '{{json .Config}}')
echo "$cfg" | jq -e '.Entrypoint == ["/usr/local/bin/run.sh"]' >/dev/null || { echo 'ENTRYPOINT must be exactly ["/usr/local/bin/run.sh"] in exec form'; exit 1; }
echo "$cfg" | jq -e '.Cmd == ["--port", "8080"]' >/dev/null || { echo 'CMD must hold only the default arguments: ["--port", "8080"]'; exit 1; }
[ "$(docker run --rm $T 2>&1)" = "running with: --port 8080" ] || { echo "docker run IMAGE must print: running with: --port 8080"; exit 1; }
p=$((20000 + RANDOM % 9000))
[ "$(docker run --rm $T --port $p --verbose 2>&1)" = "running with: --port $p --verbose" ] || { echo "arguments given to docker run must replace only CMD and reach run.sh"; exit 1; }
