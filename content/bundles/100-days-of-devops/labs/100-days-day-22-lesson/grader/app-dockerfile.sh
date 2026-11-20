D=/home/labuser/work/day-22; A=$D/app
[ -s "$A/Dockerfile" ] || { echo "write the Dockerfile at /home/labuser/work/day-22/app/Dockerfile"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold warning "$A/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
T=agv22a-$$; W=$(mktemp -d); L=$(mktemp)
trap 'docker rm -f $T-c >/dev/null 2>&1; docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
cp -a "$A/." "$W/"
tok=tok$RANDOM$RANDOM; echo "$tok" > "$W/message.txt"
echo "# new $RANDOM$RANDOM" >> "$W/requirements.txt"
step_of() { sed -n 's/^#\([0-9][0-9]*\) \[.*\] RUN .*pip install.*/\1/p' "$1" | head -1; }
docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
s=$(step_of "$L")
{ [ -n "$s" ] && ! grep -q "^#$s CACHED" "$L"; } || { echo "a new requirements.txt must re-run the pip install step: it has to depend on requirements.txt (COPY requirements.txt, then RUN pip install -r requirements.txt)"; exit 1; }
cfg=$(docker image inspect $T --format '{{json .Config}}')
echo "$cfg" | jq -e '.ExposedPorts["8080/tcp"] != null' >/dev/null || { echo "document the port with EXPOSE 8080"; exit 1; }
echo "$cfg" | jq -e '(.WorkingDir | startswith("/")) and .WorkingDir != "/"' >/dev/null || { echo "set an absolute WORKDIR"; exit 1; }
echo "$cfg" | jq -e '(.Cmd[0] != "/bin/sh") and ((.Cmd | join(" ")) | contains("app.py"))' >/dev/null || { echo 'CMD must be in exec form and start app.py, for example CMD ["python", "app.py"]'; exit 1; }
docker run -d --name $T-c -p 127.0.0.1::8080 $T >/dev/null || { echo "the container does not start"; exit 1; }
port=$(docker port $T-c 8080/tcp | head -1 | sed 's/.*://')
got=""
for i in $(seq 1 30); do got=$(curl -sf -m 1 "localhost:$port") && break; sleep 0.2; done
[ "$got" = "$tok" ] || { echo "the app does not answer on port 8080 with the content of message.txt (copy the whole source with COPY . .)"; exit 1; }
echo "# edit $RANDOM$RANDOM" >> "$W/app.py"
docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails after editing app.py"; exit 1; }
s=$(step_of "$L")
{ [ -n "$s" ] && grep -q "^#$s CACHED" "$L"; } || { echo "editing app.py re-ran pip install: copy requirements.txt, install, and only then COPY . ."; exit 1; }
