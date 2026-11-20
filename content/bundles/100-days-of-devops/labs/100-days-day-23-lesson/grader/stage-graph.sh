D=/home/labuser/work/day-23; S=$D/stages
[ -s "$S/Dockerfile" ] || { echo "stages/Dockerfile is missing"; exit 1; }
out=$(cd / && hadolint --no-color --failure-threshold warning "$S/Dockerfile" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
T=agv23c-$$; W=$(mktemp -d); L=$(mktemp)
trap 'docker rmi -f $T-rt $T-test >/dev/null 2>&1; rm -rf "$W" "$L"' EXIT
cp -a "$S/." "$W/"
tok="greets-$RANDOM$RANDOM"
printf 'def greeting():\n    return "%s"\n\n\nif __name__ == "__main__":\n    print(greeting())\n' "$tok" > "$W/app.py"
printf 'import unittest\n\nimport app\n\n\nclass Greeting(unittest.TestCase):\n    def test_greeting(self):\n        self.assertEqual(app.greeting(), "%s")\n' "$tok" > "$W/tests/test_app.py"
docker build -q -t $T-rt "$W" >"$L" 2>&1 || { echo "a plain docker build fails:"; tail -5 "$L"; exit 1; }
[ "$(docker image inspect $T-rt --format '{{index .Config.Labels "version"}}')" = "dev" ] || { echo "the runtime image needs the label version=dev by default (ARG VERSION=dev, LABEL version=\$VERSION inside the runtime stage)"; exit 1; }
v=v$RANDOM.$RANDOM
docker build -q --build-arg VERSION=$v -t $T-rt "$W" >"$L" 2>&1 || { echo "docker build --build-arg fails:"; tail -5 "$L"; exit 1; }
[ "$(docker image inspect $T-rt --format '{{index .Config.Labels "version"}}')" = "$v" ] || { echo "--build-arg VERSION=$v did not reach the label: declare ARG VERSION inside the runtime stage, after its FROM"; exit 1; }
[ "$(docker run --rm $T-rt 2>&1)" = "$tok" ] || { echo "the runtime image must still run app.py (COPY app.py into the runtime stage)"; exit 1; }
docker run --rm --entrypoint sh $T-rt -c 'find / -xdev -name "test_app.py" | grep -q .' >/dev/null 2>&1 && { echo "the test files are still in the runtime image"; exit 1; }
docker history --no-trunc --format '{{.CreatedBy}}' $T-rt | grep -q unittest && { echo "the runtime image still contains the test layer: do not build runtime FROM test"; exit 1; }
docker build -q --target test -t $T-test "$W" >"$L" 2>&1 || { echo "docker build --target test must work and pass:"; tail -5 "$L"; exit 1; }
printf 'import unittest\n\nimport app\n\n\nclass Greeting(unittest.TestCase):\n    def test_greeting(self):\n        self.assertEqual(app.greeting(), "not-the-greeting")\n' > "$W/tests/test_app.py"
docker build -q --target test -t $T-test "$W" >"$L" 2>&1 && { echo "the test stage must run the unit tests: a failing test has to make docker build --target test fail"; exit 1; }
exit 0
