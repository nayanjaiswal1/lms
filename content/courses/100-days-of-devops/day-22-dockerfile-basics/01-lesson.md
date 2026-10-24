---
kind: lesson
id_key: 100-days/day-22/lesson
course: 100-days-of-devops
section: day-22-dockerfile-basics
section_title: "Day 22: Dockerfile basics"
section_position: 26
title: "Day 22: Writing and linting a Dockerfile"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-static:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-22
    mkdir -p "$D/app" "$D/broken" "$D/cli"
    if [ ! -e "$D/.seeded" ]; then
      printf 'import http.server\nprint("serving on 8080")\n' > "$D/app/app.py"
      printf 'flask==3.0.3\nrequests==2.32.3\n' > "$D/app/requirements.txt"
      cat > "$D/broken/Dockerfile" <<'EOT'
    FROM ubuntu:latest
    RUN apt-get update
    RUN apt-get install -y curl python3
    ADD app.py /srv/app.py
    WORKDIR srv
    CMD python3 /srv/app.py
    EOT
      printf 'print("service")\n' > "$D/broken/app.py"
      printf '#!/bin/sh\necho "running with: $@"\n' > "$D/cli/run.sh"
      chmod +x "$D/cli/run.sh"
      echo "No Docker daemon here: hadolint lints Dockerfiles, and the checks read your files." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: app-dockerfile
    title: Write a Dockerfile for the app that caches well
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-22/app` there is a small Python app (`app.py`, `requirements.txt`). Write `/home/labuser/work/day-22/app/Dockerfile` for it:

      - start from a Python 3 image with an explicit tag (not `latest`), for example `python:3.12-slim`
      - an absolute `WORKDIR`
      - copy `requirements.txt` first, install with `pip install -r requirements.txt`, and only then copy the rest of the source
      - document port 8080 with `EXPOSE`
      - start the app with a `CMD` in exec form

      `hadolint` must report nothing at warning level.
    verification_script: |
      D=/home/labuser/work/day-22; F=$D/app/Dockerfile
      [ -s "$F" ] || { echo "write the Dockerfile at /home/labuser/work/day-22/app/Dockerfile"; exit 1; }
      out=$(hadolint --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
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
      ins = parse(sys.argv[1]); st = stages(ins)
      if not st: fail("no FROM instruction")
      if not re.fullmatch(r"python:3[\w.\-]*", st[0]["base"]) or st[0]["base"].endswith(":latest"):
          fail("start FROM a python 3 image with an explicit tag, for example python:3.12-slim")
      ops = [i["op"] for i in ins]
      def idx(pred):
          for n, i in enumerate(ins):
              if pred(i): return n
          return None
      w = idx(lambda i: i["op"] == "WORKDIR")
      if w is None or not ins[w]["args"].startswith("/"): fail("set an absolute WORKDIR")
      cr = idx(lambda i: i["op"] == "COPY" and "requirements.txt" in i["args"])
      pip = idx(lambda i: i["op"] == "RUN" and "pip install" in i["args"] and "requirements.txt" in i["args"])
      cs = idx(lambda i: i["op"] == "COPY" and re.search(r"(^|\s)\.\s+\S+\s*$", i["args"]) is not None)
      if cr is None or pip is None or cs is None: fail("copy requirements.txt, run pip install -r requirements.txt, then copy the rest of the source with COPY . .")
      if not (cr < pip < cs): fail("order matters for the build cache: COPY requirements.txt, then RUN pip install, then COPY . .")
      if not any(i["op"] == "EXPOSE" and re.search(r"\b8080\b", i["args"]) for i in ins): fail("document the port with EXPOSE 8080")
      cmd = [i for i in ins if i["op"] == "CMD"]
      if len(cmd) != 1 or not jarr(cmd[0]["args"]) or "app.py" not in " ".join(jarr(cmd[0]["args"])): fail('CMD must be in exec form and start app.py, for example CMD ["python", "app.py"]')
      PY
    hint_context: |
      Hint 1: Instructions run top to bottom and each `COPY`/`RUN` is one layer; the build cache reuses layers until the first instruction whose inputs changed.
      Hint 2: Copy only `requirements.txt`, run `pip install`, then `COPY . .`: a source edit then reuses the slow dependency layer.
      Hint 3: FROM python:3.12-slim / WORKDIR /app / COPY requirements.txt . / RUN pip install --no-cache-dir -r requirements.txt / COPY . . / EXPOSE 8080 / CMD ["python", "app.py"]
    explanation_context: |
      The build cache is keyed on the instruction and, for COPY, on the content of the files it copies. If the source is copied before the install, every code edit invalidates the install layer and reinstalls all dependencies. Putting the rarely changing input (requirements) first keeps the expensive layer cached. hadolint checks the file against known pitfalls, and the verifier checks the order itself.
    solution_script: |
      cat > /home/labuser/work/day-22/app/Dockerfile <<'EOT'
      FROM python:3.12-slim
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt
      COPY . .
      EXPOSE 8080
      CMD ["python", "app.py"]
      EOT
  - id_key: fix-broken
    title: Repair a Dockerfile full of classic mistakes
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-22/broken/Dockerfile` builds, but it is full of habits that hurt. Run `hadolint` on it and fix the file in place, keeping what it does: Ubuntu base, `curl` and `python3` installed, `app.py` at `/srv/app.py`, started by `python3 /srv/app.py`.

      `hadolint --failure-threshold info --ignore DL3008 broken/Dockerfile` must pass (DL3008 asks to pin package versions, which is out of scope today).
    verification_script: |
      D=/home/labuser/work/day-22; F=$D/broken/Dockerfile
      [ -s "$F" ] || { echo "broken/Dockerfile is missing"; exit 1; }
      out=$(hadolint --failure-threshold info --ignore DL3008 "$F" 2>&1) || { echo "hadolint still reports problems:"; echo "$out" | head -8; exit 1; }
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
      ins = parse(sys.argv[1]); st = stages(ins)
      if len(st) != 1 or not st[0]["base"].startswith("ubuntu:") or st[0]["base"].endswith(":latest"): fail("keep Ubuntu as the base but pin an explicit tag instead of latest")
      runs = " ".join(i["args"] for i in ins if i["op"] == "RUN")
      if "curl" not in runs or "python3" not in runs: fail("the image must still install curl and python3")
      if not any(i["op"] in ("COPY", "ADD") and "app.py" in i["args"] and "/srv/app.py" in i["args"] for i in ins): fail("app.py must still end up at /srv/app.py")
      cmd = [i for i in ins if i["op"] == "CMD"]
      if len(cmd) != 1 or not jarr(cmd[0]["args"]) or "/srv/app.py" not in " ".join(jarr(cmd[0]["args"])): fail("the CMD must still run /srv/app.py, in exec form")
      PY
    hint_context: |
      Hint 1: Run `hadolint broken/Dockerfile` and read each rule id (DL3007, DL3009, DL3015, DL3020, DL3000, DL3025...).
      Hint 2: Join `apt-get update` and `install` in one `RUN`, add `--no-install-recommends`, delete `/var/lib/apt/lists/*` in the same `RUN`; use `COPY` for local files; make `WORKDIR` absolute; write `CMD` as a JSON array.
      Hint 3: Replace `ubuntu:latest` with a tag such as `ubuntu:24.04`, and re-run hadolint until it prints nothing.
    explanation_context: |
      `latest` is a moving target (the same Dockerfile builds different images over time). `apt-get update` in its own layer goes stale in the cache and leaves the package lists in the image. `ADD` also unpacks archives and fetches URLs, so `COPY` states the intent. A relative `WORKDIR` depends on the previous one. Shell-form `CMD` wraps the process in `/bin/sh -c`, so signals such as `SIGTERM` never reach it.
    solution_script: |
      cat > /home/labuser/work/day-22/broken/Dockerfile <<'EOT'
      FROM ubuntu:24.04
      RUN apt-get update \
          && apt-get install -y --no-install-recommends curl python3 \
          && rm -rf /var/lib/apt/lists/*
      COPY app.py /srv/app.py
      WORKDIR /srv
      CMD ["python3", "/srv/app.py"]
      EOT
  - id_key: entrypoint-cmd
    title: Combine ENTRYPOINT and CMD
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-22/cli` there is a script `run.sh`. Write `/home/labuser/work/day-22/cli/Dockerfile` (base `alpine` with an explicit tag) so that the container behaves like a command: `run.sh` is copied to `/usr/local/bin/run.sh`, the **entrypoint** is that script, and the **default arguments** are `--port 8080` so that running the image with other arguments replaces only the port.

      Both instructions must be in exec form.
    verification_script: |
      D=/home/labuser/work/day-22; F=$D/cli/Dockerfile
      [ -s "$F" ] || { echo "write /home/labuser/work/day-22/cli/Dockerfile"; exit 1; }
      out=$(hadolint --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" "$D/cli" <<'PY'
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
      ins = parse(sys.argv[1]); st = stages(ins)
      ep = [i for i in ins if i["op"] == "ENTRYPOINT"]; cm = [i for i in ins if i["op"] == "CMD"]
      if len(ep) != 1 or jarr(ep[0]["args"]) is None: fail("ENTRYPOINT must be present once, in exec form (a JSON array)")
      if len(cm) != 1 or jarr(cm[0]["args"]) is None: fail("CMD must be present once, in exec form (a JSON array)")
      if jarr(ep[0]["args"]) != ["/usr/local/bin/run.sh"]: fail('ENTRYPOINT must be exactly ["/usr/local/bin/run.sh"]')
      if jarr(cm[0]["args"]) != ["--port", "8080"]: fail('CMD must hold only the default arguments: ["--port", "8080"]')
      if not any(i["op"] == "COPY" and "run.sh" in i["args"] and "/usr/local/bin/run.sh" in i["args"] for i in ins): fail("COPY run.sh to /usr/local/bin/run.sh")
      if not st[0]["base"].startswith("alpine:") or st[0]["base"].endswith(":latest"): fail("use an alpine image with an explicit tag")
      if not os.access(os.path.join(sys.argv[2], "run.sh"), os.X_OK): fail("cli/run.sh must stay executable")
      PY
    hint_context: |
      Hint 1: `ENTRYPOINT` is the executable, `CMD` is its default arguments; arguments given to `docker run IMAGE ...` replace `CMD` only.
      Hint 2: Exec form is a JSON array: `ENTRYPOINT ["/usr/local/bin/run.sh"]`. Shell form runs under `/bin/sh -c` and ignores `CMD` arguments.
      Hint 3: COPY run.sh /usr/local/bin/run.sh / ENTRYPOINT ["/usr/local/bin/run.sh"] / CMD ["--port", "8080"]
    explanation_context: |
      Docker joins ENTRYPOINT and CMD into the final command line: `docker run img` starts `run.sh --port 8080`, and `docker run img --port 9000` starts `run.sh --port 9000`. Shell-form ENTRYPOINT would drop CMD completely and wrap the process in a shell. Splitting executable and arguments is the pattern behind images that feel like tools (`docker run ... aws s3 ls`).
    solution_script: |
      cat > /home/labuser/work/day-22/cli/Dockerfile <<'EOT'
      FROM alpine:3.20
      COPY run.sh /usr/local/bin/run.sh
      ENTRYPOINT ["/usr/local/bin/run.sh"]
      CMD ["--port", "8080"]
      EOT
---

This lab has no Docker daemon, so nothing is built here: you write Dockerfiles and a linter, `hadolint`, plus the checks of the lab, tell you whether they are right. The reasoning about layers and cache is the same one a real build follows.

## Instructions, layers and the build cache

A Dockerfile is a recipe read from top to bottom. `FROM` chooses the base image, `WORKDIR` sets the directory for the following steps, `COPY` brings files from the build context, `RUN` executes a command and keeps the resulting filesystem change, `EXPOSE` documents a port, `CMD` sets the default command. Every `RUN`, `COPY` and `ADD` is one layer (day 21), and the build cache reuses a layer as long as the instruction and, for `COPY`, the copied files are unchanged. At the first changed instruction the cache is dropped for everything below it.

That is why the order is a design decision: put what changes rarely (the dependency list) before what changes often (your source).

```dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .
EXPOSE 8080
CMD ["python", "app.py"]
```

[[lab-task:1]]

## Linting: hadolint and the usual mistakes

`hadolint` reads a Dockerfile and reports known problems with a rule id (`DL3xxx`, plus ShellCheck rules for the commands in `RUN`). The recurring ones: an unpinned or `latest` tag (the build changes under you), `apt-get update` alone in a layer (stale cache, lists left in the image), missing `--no-install-recommends`, `ADD` where `COPY` is meant, a relative `WORKDIR`, and shell-form `CMD`. Fixing them makes builds repeatable and images smaller. Rules can be silenced for one line with `# hadolint ignore=DL3008` when you decide on purpose.

```bash
hadolint Dockerfile
hadolint --failure-threshold warning Dockerfile   # exit code 1 only for warning and above
```

[[lab-task:2]]

## ENTRYPOINT, CMD and the two forms

`CMD` is the default command and is replaced entirely by whatever you pass to `docker run IMAGE ...`. `ENTRYPOINT` is the fixed executable; with it, `CMD` becomes its default arguments and the arguments you pass replace only `CMD`. Each instruction has two forms. The **exec form** is a JSON array (`["python", "app.py"]`): the process is started directly and receives signals such as `SIGTERM` when the container stops. The **shell form** (`python app.py`) runs `/bin/sh -c "python app.py"`, so the shell is process 1 and often swallows signals, which means slow, forced stops. Use exec form for both unless you need shell features on purpose.

```dockerfile
ENTRYPOINT ["/usr/local/bin/run.sh"]
CMD ["--port", "8080"]
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d22-q1",
      "type": "mcq",
      "prompt": "You edit one line of app.py and rebuild. The pip install step runs again and takes two minutes. What is the most likely cause?",
      "options": [
        {
          "id": "a",
          "text": "COPY . . comes before RUN pip install, so the changed source invalidates the cache of the install layer"
        },
        {
          "id": "b",
          "text": "pip never uses a cache"
        },
        {
          "id": "c",
          "text": "EXPOSE invalidates the cache"
        },
        {
          "id": "d",
          "text": "The base image was deleted"
        }
      ],
      "correct": "a",
      "explanation": "Copying everything first makes the install layer depend on every source file. Copy the dependency list, install, then copy the source."
    },
    {
      "id": "d22-q2",
      "type": "mcq",
      "prompt": "docker stop takes 10 seconds and then kills the container. The Dockerfile ends with CMD python app.py. What is the likely fix?",
      "options": [
        {
          "id": "a",
          "text": "Use exec form, CMD [\"python\", \"app.py\"], so the app is process 1 and receives SIGTERM"
        },
        {
          "id": "b",
          "text": "Add EXPOSE 8080"
        },
        {
          "id": "c",
          "text": "Use ADD instead of COPY"
        },
        {
          "id": "d",
          "text": "Use a bigger base image"
        }
      ],
      "correct": "a",
      "explanation": "Shell form starts /bin/sh as process 1, which typically does not forward SIGTERM. After the grace period the daemon sends SIGKILL."
    }
  ]
}
```
