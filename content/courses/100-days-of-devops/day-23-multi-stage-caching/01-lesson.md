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
  environment: mindforge/lab-docker-static:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-23
    mkdir -p "$D/go" "$D/py/tests" "$D/stages"
    if [ ! -e "$D/.seeded" ]; then
      printf 'package main\n\nimport "fmt"\n\nfunc main() { fmt.Println("hello") }\n' > "$D/go/main.go"
      printf 'module example.com/hello\n\ngo 1.22\n' > "$D/go/go.mod"
      cat > "$D/go/Dockerfile" <<'EOT'
    FROM golang:1.22
    WORKDIR /src
    COPY . .
    RUN go build -o /out/app .
    EXPOSE 8080
    CMD ["/out/app"]
    EOT
      printf 'flask==3.0.3\n' > "$D/py/requirements.txt"
      printf 'print("app")\n' > "$D/py/app.py"; echo "docs" > "$D/py/README.md"; echo "def test_ok(): pass" > "$D/py/tests/test_app.py"
      cat > "$D/py/Dockerfile" <<'EOT'
    FROM python:3.12-slim
    WORKDIR /app
    COPY . .
    RUN pip install --no-cache-dir -r requirements.txt
    CMD ["python", "app.py"]
    EOT
      cp "$D/py/requirements.txt" "$D/py/app.py" "$D/stages/"
      cat > "$D/stages/Dockerfile" <<'EOT'
    FROM python:3.12-slim AS deps
    WORKDIR /app
    COPY requirements.txt .
    RUN pip install --no-cache-dir -r requirements.txt

    FROM deps AS test
    COPY . .
    RUN pip install --no-cache-dir pytest==8.3.3 && pytest -q

    FROM test AS runtime
    CMD ["python", "app.py"]
    EOT
      echo "No Docker daemon here: write the Dockerfiles, the checks read them." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: multi-stage
    title: Turn a single-stage Go build into a multi-stage one
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-23/go/Dockerfile` builds a Go program in the 800 MB `golang` image and ships that whole image. Rewrite it as a multi-stage Dockerfile:

      - a named build stage (`AS builder`) from a versioned `golang` image that downloads modules and runs `go build -o <path>`
      - a small final stage (`alpine`, a distroless image or `scratch`) that only gets the compiled binary with `COPY --from=builder`
      - no toolchain in the final stage, and `CMD` or `ENTRYPOINT` in exec form

      `hadolint` must pass at warning level.
    verification_script: |
      D=/home/labuser/work/day-23; F=$D/go/Dockerfile
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" <<'PY'
      import re, json, sys, os
      def fail(m):
          print(m); sys.exit(1)
      def parse(path):
          """Dockerfile -> [{op,args,line}]; continuations joined, comments dropped."""
          out, buf, start = [], "", 0
          for i, raw in enumerate(open(path).read().split("\n"), 1):
              s = raw.strip()
              if s.startswith("#") or (not s and not buf):
                  continue
              if not buf:
                  start = i
              if raw.rstrip().endswith("\\"):
                  buf += raw.rstrip()[:-1] + " "
                  continue
              line = (buf + raw).strip(); buf = ""
              op, _, args = line.partition(" ")
              out.append(dict(op=op.upper(), args=args.strip(), line=start))
          return out
      def jarr(args):
          try:
              v = json.loads(args)
              return v if isinstance(v, list) and all(isinstance(x, str) for x in v) else None
          except Exception:
              return None
      def stages(ins):
          st = []
          for i in ins:
              if i["op"] == "FROM":
                  a = [x for x in i["args"].split() if not x.startswith("--")]
                  st.append(dict(name=a[2].lower() if len(a) >= 3 and a[1].lower() == "as" else None, base=a[0], ins=[]))
              elif st:
                  st[-1]["ins"].append(i)
          return st
      def stage_deps(st):
          """stage name -> set of earlier stage names it depends on (FROM <stage>, COPY --from=<stage>), transitive."""
          names = [s["name"] for s in st if s["name"]]
          direct = {}
          for s in st:
              d = set()
              if s["base"].lower() in names: d.add(s["base"].lower())
              for i in s["ins"]:
                  m = re.search(r"--from=(\S+)", i["args"]) if i["op"] == "COPY" else None
                  if m and m.group(1).lower() in names: d.add(m.group(1).lower())
              if s["name"]: direct[s["name"]] = d
          def closure(n, seen=()):
              out = set()
              for x in direct.get(n, ()):
                  if x not in seen: out |= {x} | closure(x, seen + (n,))
              return out
          return {n: closure(n) for n in direct}
      ins = parse(sys.argv[1]); st = stages(ins)
      if len(st) < 2: fail("make it a multi-stage build: a build stage and a final stage (two FROM lines)")
      b, f = st[0], st[-1]
      if not b["name"]: fail("name the build stage: FROM golang:... AS builder")
      if not re.match(r"golang:\d", b["base"]): fail("the build stage must start from a golang image with a version tag")
      if re.search(r"golang", f["base"]) or f["base"].endswith(":latest"): fail("the final stage must not use the golang image or latest")
      if not (f["base"] == "scratch" or f["base"].startswith(("alpine:", "gcr.io/distroless/", "debian:", "busybox:"))): fail("final stage: use a small runtime base such as alpine:3.20, distroless or scratch")
      build = [i for i in b["ins"] if i["op"] == "RUN" and "go build" in i["args"]]
      if not build: fail("the build stage must run go build")
      m = re.search(r"-o\s+(\S+)", build[0]["args"])
      if not m: fail("go build needs -o <path> so the next stage knows what to copy")
      if not any(i["op"] == "COPY" and f"--from={b['name']}" in i["args"] and m.group(1) in i["args"] for i in f["ins"]): fail(f"the final stage must COPY --from={b['name']} {m.group(1)} ...")
      if any(i["op"] == "RUN" and "go " in i["args"] for i in f["ins"]): fail("the final stage must not contain the toolchain: no RUN go ...")
      last = [i for i in f["ins"] if i["op"] in ("CMD", "ENTRYPOINT")]
      if not last or any(jarr(i["args"]) is None for i in last): fail("the final stage needs CMD or ENTRYPOINT in exec form")
      PY
    hint_context: |
      Hint 1: Every `FROM` starts a new stage. Only the last stage becomes the image; earlier stages are thrown away after their files are copied out.
      Hint 2: Name the first stage with `FROM golang:1.22 AS builder`, build to `/out/app`, then in the second stage use `COPY --from=builder /out/app /usr/local/bin/app`.
      Hint 3: Add `CGO_ENABLED=0` when the final image has no libc, and copy `go.mod` and run `go mod download` before `COPY . .` so module downloads are cached.
    explanation_context: |
      A multi-stage build separates the environment that builds from the one that runs. The compiler, caches and source stay in the builder; the final image holds a binary and a minimal base. Less code in the image is a smaller download and a smaller attack surface. `COPY --from` reads files from an earlier stage (or from another image).
    solution_script: |
      cat > /home/labuser/work/day-23/go/Dockerfile <<'EOT'
      FROM golang:1.22 AS builder
      WORKDIR /src
      COPY go.mod ./
      RUN go mod download
      COPY . .
      RUN CGO_ENABLED=0 go build -o /out/app .

      FROM alpine:3.20
      COPY --from=builder /out/app /usr/local/bin/app
      EXPOSE 8080
      CMD ["/usr/local/bin/app"]
      EOT
  - id_key: cache-order
    title: Reorder instructions so a code change does not reinstall dependencies
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-23/py/Dockerfile` copies everything before installing. Fix the order so that

      - changing `requirements.txt` re-runs the `pip install`, and
      - changing only `app.py` leaves the install layer cached.

      Keep `RUN pip install -r requirements.txt`, make sure the app source still ends up in the image, and keep `CMD` in exec form.
    verification_script: |
      D=/home/labuser/work/day-23; F=$D/py/Dockerfile
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" <<'PY'
      import re, json, sys, os
      def fail(m):
          print(m); sys.exit(1)
      def parse(path):
          """Dockerfile -> [{op,args,line}]; continuations joined, comments dropped."""
          out, buf, start = [], "", 0
          for i, raw in enumerate(open(path).read().split("\n"), 1):
              s = raw.strip()
              if s.startswith("#") or (not s and not buf):
                  continue
              if not buf:
                  start = i
              if raw.rstrip().endswith("\\"):
                  buf += raw.rstrip()[:-1] + " "
                  continue
              line = (buf + raw).strip(); buf = ""
              op, _, args = line.partition(" ")
              out.append(dict(op=op.upper(), args=args.strip(), line=start))
          return out
      def jarr(args):
          try:
              v = json.loads(args)
              return v if isinstance(v, list) and all(isinstance(x, str) for x in v) else None
          except Exception:
              return None
      def stages(ins):
          st = []
          for i in ins:
              if i["op"] == "FROM":
                  a = [x for x in i["args"].split() if not x.startswith("--")]
                  st.append(dict(name=a[2].lower() if len(a) >= 3 and a[1].lower() == "as" else None, base=a[0], ins=[]))
              elif st:
                  st[-1]["ins"].append(i)
          return st
      def stage_deps(st):
          """stage name -> set of earlier stage names it depends on (FROM <stage>, COPY --from=<stage>), transitive."""
          names = [s["name"] for s in st if s["name"]]
          direct = {}
          for s in st:
              d = set()
              if s["base"].lower() in names: d.add(s["base"].lower())
              for i in s["ins"]:
                  m = re.search(r"--from=(\S+)", i["args"]) if i["op"] == "COPY" else None
                  if m and m.group(1).lower() in names: d.add(m.group(1).lower())
              if s["name"]: direct[s["name"]] = d
          def closure(n, seen=()):
              out = set()
              for x in direct.get(n, ()):
                  if x not in seen: out |= {x} | closure(x, seen + (n,))
              return out
          return {n: closure(n) for n in direct}
      import fnmatch
      ins = parse(sys.argv[1])
      CTX = ["requirements.txt", "app.py", "README.md", "tests/test_app.py"]
      def copies(i):
          a = [x for x in i["args"].split() if not x.startswith("--")]
          out = set()
          for s in a[:-1]:
              s = s.rstrip("/")
              for f in CTX:
                  if s in (".", "./*", "*") or f == s or f.startswith(s + "/") or fnmatch.fnmatch(f, s): out.add(f)
          return out
      def first_rebuilt(changed):
          for n, i in enumerate(ins):
              if i["op"] in ("COPY", "ADD") and copies(i) & {changed}: return n
          return len(ins)
      pip = [n for n, i in enumerate(ins) if i["op"] == "RUN" and "pip install" in i["args"] and "requirements.txt" in i["args"]]
      if not pip: fail("keep RUN pip install -r requirements.txt")
      p = pip[0]
      if first_rebuilt("requirements.txt") > p: fail("changing requirements.txt must re-run the pip install: copy it before the install")
      n = first_rebuilt("app.py")
      if n <= p: fail("changing app.py still re-runs pip install; with your order the first invalidated step is line %d, before or at the install (line %d)" % (ins[n]["line"], ins[p]["line"]))
      if not any(i["op"] == "COPY" and copies(i) >= {"app.py"} for i in ins): fail("the application source must still be copied into the image")
      cmd = [i for i in ins if i["op"] == "CMD"]
      if len(cmd) != 1 or jarr(cmd[0]["args"]) is None: fail("keep CMD in exec form")
      PY
    hint_context: |
      Hint 1: A `COPY` layer is invalidated when any file it copies changes, and every later layer is rebuilt with it.
      Hint 2: Copy only `requirements.txt` before the install; copy the rest afterwards.
      Hint 3: COPY requirements.txt . / RUN pip install --no-cache-dir -r requirements.txt / COPY . .
    explanation_context: |
      The check simulates the cache: it edits one file at a time, finds the first instruction whose inputs changed, and asks whether that comes before or after the install. A correct order makes the first edit rebuild everything and the second only the last layers, which is the difference between a two minute and a two second rebuild.
    solution_script: |
      cat > /home/labuser/work/day-23/py/Dockerfile <<'EOT'
      FROM python:3.12-slim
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
    description: |
      `/home/labuser/work/day-23/stages/Dockerfile` has three stages: `deps`, `test` and `runtime`. The runtime stage is built `FROM test`, so pytest and the test files ship in production. Fix it:

      - `runtime` must not depend on `test` (directly or through `COPY --from`) but on `deps`, and it must copy the application source itself
      - `test` stays and keeps running `pytest` (so `docker build --target test` still works)
      - declare `ARG VERSION=dev` inside the `runtime` stage and record it with `LABEL version=$VERSION`
    verification_script: |
      D=/home/labuser/work/day-23; F=$D/stages/Dockerfile
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" <<'PY'
      import re, json, sys, os
      def fail(m):
          print(m); sys.exit(1)
      def parse(path):
          """Dockerfile -> [{op,args,line}]; continuations joined, comments dropped."""
          out, buf, start = [], "", 0
          for i, raw in enumerate(open(path).read().split("\n"), 1):
              s = raw.strip()
              if s.startswith("#") or (not s and not buf):
                  continue
              if not buf:
                  start = i
              if raw.rstrip().endswith("\\"):
                  buf += raw.rstrip()[:-1] + " "
                  continue
              line = (buf + raw).strip(); buf = ""
              op, _, args = line.partition(" ")
              out.append(dict(op=op.upper(), args=args.strip(), line=start))
          return out
      def jarr(args):
          try:
              v = json.loads(args)
              return v if isinstance(v, list) and all(isinstance(x, str) for x in v) else None
          except Exception:
              return None
      def stages(ins):
          st = []
          for i in ins:
              if i["op"] == "FROM":
                  a = [x for x in i["args"].split() if not x.startswith("--")]
                  st.append(dict(name=a[2].lower() if len(a) >= 3 and a[1].lower() == "as" else None, base=a[0], ins=[]))
              elif st:
                  st[-1]["ins"].append(i)
          return st
      def stage_deps(st):
          """stage name -> set of earlier stage names it depends on (FROM <stage>, COPY --from=<stage>), transitive."""
          names = [s["name"] for s in st if s["name"]]
          direct = {}
          for s in st:
              d = set()
              if s["base"].lower() in names: d.add(s["base"].lower())
              for i in s["ins"]:
                  m = re.search(r"--from=(\S+)", i["args"]) if i["op"] == "COPY" else None
                  if m and m.group(1).lower() in names: d.add(m.group(1).lower())
              if s["name"]: direct[s["name"]] = d
          def closure(n, seen=()):
              out = set()
              for x in direct.get(n, ()):
                  if x not in seen: out |= {x} | closure(x, seen + (n,))
              return out
          return {n: closure(n) for n in direct}
      ins = parse(sys.argv[1]); st = stages(ins); by = {s["name"]: s for s in st if s["name"]}
      for n in ("deps", "test", "runtime"):
          if n not in by: fail("keep the three named stages: deps, test, runtime")
      if st[-1]["name"] != "runtime": fail("runtime must be the last stage, so a plain build produces it")
      dp = stage_deps(st)
      if "test" in dp["runtime"]: fail("the runtime stage still inherits from the test stage (pytest and test files would ship); build it from deps")
      if "deps" not in dp["runtime"] and not any(i["op"] == "RUN" and "pip install" in i["args"] for i in by["runtime"]["ins"]): fail("runtime still needs the installed dependencies: derive it from deps")
      if not any(i["op"] == "RUN" and "pytest" in i["args"] for i in by["test"]["ins"]): fail("the test stage must still run pytest (docker build --target test)")
      if "deps" not in dp["test"]: fail("the test stage must build on deps")
      if not any(i["op"] == "COPY" and not i["args"].startswith("--from") for i in by["runtime"]["ins"]): fail("runtime must copy the application source itself")
      if not any(i["op"] == "ARG" and i["args"].split("=")[0].strip() == "VERSION" and "=" in i["args"] for i in by["runtime"]["ins"]): fail("declare ARG VERSION=<default> inside the runtime stage (an ARG before FROM is not visible there)")
      if not any(i["op"] == "LABEL" and re.search(r"\$\{?VERSION\}?", i["args"]) for i in by["runtime"]["ins"]): fail("record the version: LABEL version=$VERSION in the runtime stage")
      cmd = [i for i in by["runtime"]["ins"] if i["op"] == "CMD"]
      if len(cmd) != 1 or jarr(cmd[0]["args"]) is None: fail("keep CMD in exec form")
      PY
    hint_context: |
      Hint 1: Stages form a graph: `FROM stage` and `COPY --from=stage` are the edges. The final image contains everything reachable from the last stage.
      Hint 2: Change `FROM test AS runtime` to build on `deps`, then `COPY app.py .` into it.
      Hint 3: An `ARG` declared before the first `FROM` is not visible inside a stage; redeclare it in the stage: `ARG VERSION=dev` then `LABEL version=$VERSION`.
    explanation_context: |
      Because the stages are a graph, you can build the test stage in CI with `--target test` while production builds the last stage and never pulls test tools in. Build arguments are scoped per stage, which is why the version has to be declared in the stage that uses it. The verifier computes the dependency graph from `FROM` and `COPY --from`.
    solution_script: |
      cat > /home/labuser/work/day-23/stages/Dockerfile <<'EOT'
      FROM python:3.12-slim AS deps
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt

      FROM deps AS test
      COPY . .
      RUN pip install --no-cache-dir pytest==8.3.3 && pytest -q

      FROM deps AS runtime
      ARG VERSION=dev
      LABEL version=$VERSION
      COPY app.py .
      CMD ["python", "app.py"]
      EOT
---

No Docker daemon runs in this lab, so you write the Dockerfiles and the checks reason about them, including a small simulation of the build cache. The ideas are those of a real build.

## Multi-stage builds

A Dockerfile may contain several `FROM` lines. Each starts a **stage**; only the last one becomes the image, the others exist to produce files. The classic case is compiled software: build in a stage with the compiler, copy the result into a small stage that only runs it.

```dockerfile
FROM golang:1.22 AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app .

FROM alpine:3.20
COPY --from=builder /out/app /usr/local/bin/app
CMD ["/usr/local/bin/app"]
```

The final image has no compiler, no source and no module cache. Smaller images pull faster and expose less to attackers.

[[lab-task:1]]

## Cache order, measured

The cache rule is simple: an instruction is reused when it and its inputs are unchanged and every instruction above it was reused. For `COPY` the inputs are the file contents. So list inputs from least to most often changed. Dependency manifests change rarely, source code constantly. Copy the manifest, install, then copy the source. You can check any order by asking "if I change this one file, what is the first instruction that reruns?"

```dockerfile
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
```

[[lab-task:2]]

## Stages as a graph, targets and build arguments

Stages can build on each other (`FROM deps AS test`) and copy from each other (`COPY --from=deps`). The final image is everything the last stage reaches. That lets one Dockerfile serve several jobs: `docker build --target test .` stops at the test stage and runs the tests, a normal build ends at `runtime`. Keep test tools out of the stages the runtime depends on. `ARG` values come from `--build-arg` and are scoped to the stage that declares them, so declare one where you use it.

```dockerfile
FROM deps AS runtime
ARG VERSION=dev
LABEL version=$VERSION
COPY app.py .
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
