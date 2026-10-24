---
kind: lesson
id_key: 100-days/day-23/lesson
course: 100-days-of-devops
section: day-23-multi-stage-caching
section_title: "Day 23: Multi-stage builds and caching"
section_position: 27
title: "Day 23: Small final images and builds that reuse the cache"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-23
    mkdir -p "$D/svc" "$D/py/tests" "$D/stages/tests"
    if [ ! -e "$D/.seeded" ]; then
      # svc: a "compiled" service. compile.py is the stand-in for a compiler (go build, cargo build ...):
      # it bakes message.txt into one self-contained executable. The lab has no internet for real toolchains.
      echo "hello from the compiled service" > "$D/svc/message.txt"
      cat > "$D/svc/compile.py" <<'EOT'
    """Stand-in for a compiler: bakes message.txt into one executable script."""
    import os
    import re
    import sys

    SERVER = (
        "#!/bin/sh\n"
        "while true; do\n"
        "  printf 'HTTP/1.1 200 OK\\r\\nContent-Length: {n}\\r\\nConnection: close\\r\\n\\r\\n{m}' | nc -l -p 8080 >/dev/null\n"
        "done\n"
    )

    out_dir = sys.argv[1]
    message = open("message.txt").read().strip()
    if not re.fullmatch(r"[A-Za-z0-9 ._-]+", message):
        sys.exit("message.txt: use only letters, digits, space, dot, dash and underscore")
    os.makedirs(out_dir, exist_ok=True)
    path = os.path.join(out_dir, "app")
    with open(path, "w") as f:
        f.write(SERVER.format(n=len(message), m=message))
    os.chmod(path, 0o755)
    EOT
      cat > "$D/svc/Dockerfile" <<'EOT'
    FROM python:3.12-alpine
    WORKDIR /src
    COPY . .
    RUN python compile.py /out
    EXPOSE 8080
    CMD ["/out/app"]
    EOT
      # py: copies everything before installing
      printf '# This lab has no internet, so the app uses only the standard library.\n# Third-party packages would be listed here, one per line.\n' > "$D/py/requirements.txt"
      echo "hello from py" > "$D/py/greeting.txt"
      printf 'import os\n\nHERE = os.path.dirname(os.path.abspath(__file__))\nprint(open(os.path.join(HERE, "greeting.txt")).read().strip())\n' > "$D/py/app.py"
      echo "docs" > "$D/py/README.md"
      printf 'import unittest\n\n\nclass Smoke(unittest.TestCase):\n    def test_ok(self):\n        self.assertTrue(True)\n' > "$D/py/tests/test_app.py"
      cat > "$D/py/Dockerfile" <<'EOT'
    FROM python:3.12-alpine
    WORKDIR /app
    COPY . .
    RUN pip install --no-cache-dir -r requirements.txt
    CMD ["python", "app.py"]
    EOT
      # stages: the runtime stage inherits from the test stage
      cp "$D/py/requirements.txt" "$D/stages/"
      printf 'def greeting():\n    return "stages app running"\n\n\nif __name__ == "__main__":\n    print(greeting())\n' > "$D/stages/app.py"
      printf 'import unittest\n\nimport app\n\n\nclass Greeting(unittest.TestCase):\n    def test_greeting(self):\n        self.assertEqual(app.greeting(), "stages app running")\n' > "$D/stages/tests/test_app.py"
      cat > "$D/stages/Dockerfile" <<'EOT'
    FROM python:3.12-alpine AS deps
    WORKDIR /app
    COPY requirements.txt .
    RUN pip install --no-cache-dir -r requirements.txt

    FROM deps AS test
    COPY . .
    RUN python -m unittest discover -s tests

    FROM test AS runtime
    CMD ["python", "app.py"]
    EOT
      echo "Build with docker build. Only python:3.12-alpine, alpine:3.20 and busybox:1.36 are available here (no internet)." > "$D/README.txt"
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: multi-stage
    title: Turn a single-stage build into a multi-stage one
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-23/svc/Dockerfile` "compiles" a service with `python compile.py /out` (a stand-in for `go build` or `cargo build`: it bakes `message.txt` into the executable `/out/app`) and ships the whole 49 MB Python image, toolchain and source included. Rewrite it as a multi-stage Dockerfile:

      - a named build stage (`AS builder`) from `python:3.12-alpine` that runs the compile step
      - a small final stage from `alpine:3.20` that only gets the compiled executable with `COPY --from=builder`
      - no Python and no source in the final image, and `CMD` or `ENTRYPOINT` in exec form

      Test it with `docker build -t day23-svc svc`, `docker run -d -p 8080:8080 day23-svc` and `curl localhost:8080`; compare `docker images`. `hadolint` must pass at warning level. The check builds your Dockerfile with a message of its own, so a service that was not really compiled in the build cannot pass.
    verification_script: |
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
    hint_context: |
      Hint 1: Every `FROM` starts a new stage. Only the last stage becomes the image; earlier stages are thrown away after their files are copied out.
      Hint 2: Name the first stage with `FROM python:3.12-alpine AS builder`, compile to `/out/app`, then in a second stage `FROM alpine:3.20` use `COPY --from=builder /out/app /usr/local/bin/app`.
      Hint 3: With a real compiled language you would also copy the module file and download dependencies before `COPY . .` so that step is cached. `FROM scratch` only works for a static binary; this executable is a shell script, so use alpine.
    explanation_context: |
      A multi-stage build separates the environment that builds from the one that runs. The compiler, caches and source stay in the builder; the final image holds the executable and a minimal base. Less code in the image is a smaller download and a smaller attack surface. `COPY --from` reads files from an earlier stage (or from another image). The verifier builds your Dockerfile with a message it chose, so only a build that really ran the compile step and carried its output into a small image passes.
    solution_script: |
      cat > /home/labuser/work/day-23/svc/Dockerfile <<'EOT'
      FROM python:3.12-alpine AS builder
      WORKDIR /src
      COPY . .
      RUN python compile.py /out

      FROM alpine:3.20
      COPY --from=builder /out/app /usr/local/bin/app
      EXPOSE 8080
      CMD ["/usr/local/bin/app"]
      EOT
  - id_key: cache-order
    title: Reorder instructions so a code change does not reinstall dependencies
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-23/py/Dockerfile` copies everything before installing. Fix the order so that

      - changing `requirements.txt` re-runs the `pip install`, and
      - changing only the application source (`app.py`, `greeting.txt`) leaves the install layer cached.

      Keep `RUN pip install -r requirements.txt`, make sure the app source still ends up in the image (`docker run --rm IMAGE` prints the greeting), and keep `CMD` in exec form. Rebuild twice with `docker build -t day23-py py` and look for `CACHED` in the output. The check does exactly that with new file contents.
    verification_script: |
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
    hint_context: |
      Hint 1: A `COPY` layer is invalidated when any file it copies changes, and every later layer is rebuilt with it.
      Hint 2: Copy only `requirements.txt` before the install; copy the rest afterwards.
      Hint 3: COPY requirements.txt . / RUN pip install --no-cache-dir -r requirements.txt / COPY . .
    explanation_context: |
      The check runs the experiment: it builds with a fresh `requirements.txt` (the install must run), then edits only the source and rebuilds (the install step must show `CACHED`). A correct order makes the first edit rebuild everything and the second only the last layer, which is the difference between a two minute and a two second rebuild.
    solution_script: |
      cat > /home/labuser/work/day-23/py/Dockerfile <<'EOT'
      FROM python:3.12-alpine
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt
      COPY . .
      CMD ["python", "app.py"]
      EOT
  - id_key: stage-graph
    title: Keep test tooling out of the runtime stage
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-23/stages/Dockerfile` has three stages: `deps`, `test` and `runtime`. The runtime stage is built `FROM test`, so the test files (and the test layer) ship in production. Fix it:

      - `runtime` must not depend on `test` (directly or through `COPY --from`) but on `deps`, and it must copy the application source (`app.py`) itself
      - `test` stays and keeps running the unit tests (so `docker build --target test` still works and fails when a test fails)
      - declare `ARG VERSION=dev` inside the `runtime` stage and record it with `LABEL version=$VERSION`

      Try `docker build --target test stages` and `docker build --build-arg VERSION=2.0 -t day23-stages stages`, then `docker image inspect day23-stages --format '{{json .Config.Labels}}'`.
    verification_script: |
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
    hint_context: |
      Hint 1: Stages form a graph: `FROM stage` and `COPY --from=stage` are the edges. The final image contains everything reachable from the last stage.
      Hint 2: Change `FROM test AS runtime` to build on `deps`, then `COPY app.py .` into it.
      Hint 3: An `ARG` declared before the first `FROM` is not visible inside a stage; redeclare it in the stage: `ARG VERSION=dev` then `LABEL version=$VERSION`.
    explanation_context: |
      Because the stages are a graph, you can build the test stage in CI with `--target test` while production builds the last stage and never pulls test files in. Deleting the tests in the runtime stage with `rm` would not help: the layer that added them stays in the image history. Build arguments are scoped per stage, which is why the version has to be declared in the stage that uses it. The verifier builds the runtime image with a fresh `--build-arg`, inspects its files and history, and breaks a test on purpose to see the test stage fail.
    solution_script: |
      cat > /home/labuser/work/day-23/stages/Dockerfile <<'EOT'
      FROM python:3.12-alpine AS deps
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt

      FROM deps AS test
      COPY . .
      RUN python -m unittest discover -s tests

      FROM deps AS runtime
      ARG VERSION=dev
      LABEL version=$VERSION
      COPY app.py .
      CMD ["python", "app.py"]
      EOT
---

This lab has a real Docker daemon. You write the Dockerfiles, build them, run the result and watch the build cache work. There is no internet, so builds use only the images in the daemon (`python:3.12-alpine`, `alpine:3.20`, `busybox:1.36`); where a real project would run `go build` or `cargo build`, a small `compile.py` stands in for the compiler. The ideas are those of a real build.

## Multi-stage builds

A Dockerfile may contain several `FROM` lines. Each starts a **stage**; only the last one becomes the image, the others exist to produce files. The classic case is compiled software: build in a stage with the compiler, copy the result into a small stage that only runs it.

```dockerfile
FROM python:3.12-alpine AS builder
WORKDIR /src
COPY . .
RUN python compile.py /out

FROM alpine:3.20
COPY --from=builder /out/app /usr/local/bin/app
CMD ["/usr/local/bin/app"]
```

The final image has no compiler, no source and no build cache. Smaller images pull faster and expose less to attackers. Compare the result with `docker images` and look inside with `docker run --rm --entrypoint sh IMAGE -c 'ls /'`.

[[lab-task:1]]

## Cache order, measured

The cache rule is simple: an instruction is reused when it and its inputs are unchanged and every instruction above it was reused. For `COPY` the inputs are the file contents. So list inputs from least to most often changed. Dependency manifests change rarely, source code constantly. Copy the manifest, install, then copy the source. You can measure any order: change one file, rebuild with `docker build --progress=plain .`, and read which steps say `CACHED`.

```dockerfile
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
```

[[lab-task:2]]

## Stages as a graph, targets and build arguments

Stages can build on each other (`FROM deps AS test`) and copy from each other (`COPY --from=deps`). The final image is everything the last stage reaches, including every layer it is built on. That lets one Dockerfile serve several jobs: `docker build --target test .` stops at the test stage and runs the tests, a normal build ends at `runtime`. Keep test tools out of the stages the runtime depends on; deleting them later does not remove the layer that added them. `ARG` values come from `--build-arg` and are scoped to the stage that declares them, so declare one where you use it.

```dockerfile
FROM deps AS runtime
ARG VERSION=dev
LABEL version=$VERSION
COPY app.py .
```

```bash
docker build --target test stages
docker build --build-arg VERSION=2.0 -t day23-stages stages
docker image inspect day23-stages --format '{{json .Config.Labels}}'
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d23-q1",
      "type": "mcq",
      "prompt": "Why can a multi-stage build make an image smaller even though the builder stage is big?",
      "options": [
        {
          "id": "a",
          "text": "Only the last stage becomes the image; files from the builder are copied out explicitly and the rest is discarded"
        },
        {
          "id": "b",
          "text": "Docker compresses earlier stages"
        },
        {
          "id": "c",
          "text": "Stages share layers so size is split"
        },
        {
          "id": "d",
          "text": "The builder stage is deleted from the registry"
        }
      ],
      "correct": "a",
      "explanation": "Stages are separate filesystems. The image contains the last stage only, plus whatever you COPY --from an earlier one."
    },
    {
      "id": "d23-q2",
      "type": "mcq",
      "prompt": "A Dockerfile declares ARG VERSION before the first FROM and the last stage runs LABEL version=$VERSION. The label is empty. Why?",
      "options": [
        {
          "id": "a",
          "text": "An ARG before FROM is only visible to FROM lines; redeclare it inside the stage"
        },
        {
          "id": "b",
          "text": "LABEL cannot use variables"
        },
        {
          "id": "c",
          "text": "ARG values are only available at run time"
        },
        {
          "id": "d",
          "text": "Labels are removed by the cache"
        }
      ],
      "correct": "a",
      "explanation": "Build args are scoped. Declaring ARG VERSION again after FROM brings it into the stage."
    }
  ]
}
```
