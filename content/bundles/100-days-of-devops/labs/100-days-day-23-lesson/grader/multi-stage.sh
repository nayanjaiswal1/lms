D=/home/labuser/work/day-23; S=$D/svc
[ -s "$S/Dockerfile" ] || { echo "svc/Dockerfile is missing"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold warning "$S/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
T=agv23a-$$; W=$(mktemp -d); L=$(mktemp)
trap 'docker rm -f $T-c >/dev/null 2>&1; docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
cp -a "$S/." "$W/"
tok="svc $RANDOM$RANDOM ok"; echo "$tok" > "$W/message.txt"
docker build -q -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
size=$(docker image inspect $T --format '{{.Size}}'); base=$(docker image inspect python:3.12-alpine --format '{{.Size}}')
[ "$size" -lt $((base / 2)) ] || { echo "the final image is $((size / 1000000)) MB: start the last stage from a small base such as alpine:3.20 and copy only the executable into it"; exit 1; }
docker run --rm --entrypoint sh $T -c 'command -v python3 || command -v python || command -v pip' >/dev/null 2>&1 && { echo "the final image still contains Python: the toolchain must stay in the builder stage"; exit 1; }
docker run --rm --entrypoint sh $T -c 'find / -xdev \( -name compile.py -o -name message.txt \) | grep -q .' >/dev/null 2>&1 && { echo "the source (compile.py, message.txt) is still in the final image"; exit 1; }
docker image inspect $T --format '{{json .Config}}' | jq -e '((.Entrypoint // []) + (.Cmd // [])) | (length > 0 and .[0] != "/bin/sh")' >/dev/null || { echo "use the exec form for CMD or ENTRYPOINT (a JSON array)"; exit 1; }
docker run -d --name $T-c -p 127.0.0.1::8080 $T >/dev/null || { echo "the container does not start"; exit 1; }
port=$(docker port $T-c 8080/tcp | head -1 | sed 's/.*://')
got=""
for i in $(seq 1 30); do got=$(curl -sf -m 1 "localhost:$port") && break; sleep 0.2; done
[ "$got" = "$tok" ] || { echo "the service does not answer on port 8080 with the compiled-in message (is the executable from the builder stage copied and started?)"; exit 1; }
