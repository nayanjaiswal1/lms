D=/home/labuser/work/day-23; P=$D/py
[ -s "$P/Dockerfile" ] || { echo "py/Dockerfile is missing"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold warning "$P/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
T=agv23b-$$; W=$(mktemp -d); L=$(mktemp)
trap 'docker rmi -f $T >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
cp -a "$P/." "$W/"
step_of() { sed -n 's/^#\([0-9][0-9]*\) \[.*\] RUN .*pip install.*/\1/p' "$1" | head -1; }
echo "# new $RANDOM$RANDOM" >> "$W/requirements.txt"; g1=g$RANDOM$RANDOM; echo "$g1" > "$W/greeting.txt"
docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails:"; tail -5 "$L"; exit 1; }
s=$(step_of "$L")
{ [ -n "$s" ] && ! grep -q "^#$s CACHED" "$L"; } || { echo "a changed requirements.txt must re-run the pip install: copy requirements.txt before the install (and keep RUN pip install -r requirements.txt)"; exit 1; }
docker image inspect $T --format '{{json .Config.Cmd}}' | jq -e '.[0] != "/bin/sh"' >/dev/null || { echo "keep CMD in exec form"; exit 1; }
[ "$(docker run --rm $T 2>&1)" = "$g1" ] || { echo "the application source must still end up in the image: docker run should print the greeting"; exit 1; }
g2=g$RANDOM$RANDOM; echo "$g2" > "$W/greeting.txt"; echo "# edit $RANDOM$RANDOM" >> "$W/app.py"
docker build --progress=plain -t $T "$W" >"$L" 2>&1 || { echo "docker build fails after editing the source"; exit 1; }
s=$(step_of "$L")
{ [ -n "$s" ] && grep -q "^#$s CACHED" "$L"; } || { echo "changing only the source re-ran pip install: the install layer must come before the layer that copies the source"; exit 1; }
[ "$(docker run --rm $T 2>&1)" = "$g2" ] || { echo "after a source edit the image must contain the new source"; exit 1; }
