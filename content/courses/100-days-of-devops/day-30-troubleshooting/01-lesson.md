---
kind: lesson
id_key: 100-days/day-30/lesson
course: 100-days-of-devops
section: day-30-troubleshooting
section_title: "Day 30: Docker troubleshooting checklist"
section_position: 35
title: "Day 30: Repair a broken Dockerfile, a broken compose file and bad image references"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-static:1
  max_duration: 65
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-30
    mkdir -p "$D/build/app_src" "$D/stack" "$D/release"
    # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
    ensure_reg() {
      mkdir -p "$1"
      printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
      if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
        setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
        for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
      fi
    }
    ensure_reg "$D/.registry"
    if [ ! -e "$D/.seeded" ]; then
      printf 'flask==3.0.3\n' > "$D/build/requirements.txt"
      printf 'print("service")\n' > "$D/build/app_src/main.py"
      cat > "$D/build/Dockerfile" <<'EOT'
    FROM python:3.12-slim as base
    WORKDIR app
    COPY requirements.txt /app
    RUN pip install --no-cache-dir -r requirement.txt
    COPY src/ .
    EXPOSE 80808
    CMD python main.py
    EOT
      cat > "$D/stack/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        ports: ["8080:80"]
        depends_on: [api, cachee]
        restart: sometimes
      api:
        image: registry.local/api:3.1
        ports: ["8080:5000"]
        networks: [backnet]
        depends_on:
          db:
            condition: service_healthy
      db:
        image: postgres:16-alpine
        environment:
          POSTGRES_PASSWORD: ${DB_PASS}
        volumes:
          - data:/var/lib/postgresql/data
    EOT
      python3 - <<'PY'
    import sys; sys.path.insert(0, "/usr/local/lib/mindforge"); import mkimage
    l1 = {"etc/os-release": "x\n", "bin/sh": "#!shell\n"}
    mkimage.build("/tmp/svc209.oci", "svc:2.0.9", {"config": {"Cmd": ["/bin/sh"]}}, [l1, {"srv/app": "v209\n"}], [("ADD rootfs.tar /", False), ("COPY app /srv", False)])
    mkimage.build("/tmp/svc210.oci", "svc:2.1.0", {"config": {"Cmd": ["/bin/sh"]}}, [l1, {"srv/app": "v210\n"}], [("ADD rootfs.tar /", False), ("COPY app /srv", False)])
    PY
      R=127.0.0.1:5050/svc
      skopeo copy --dest-tls-verify=false oci:/tmp/svc209.oci:svc:2.0.9 docker://$R:2.0.9 >/dev/null
      skopeo copy --dest-tls-verify=false oci:/tmp/svc210.oci:svc:2.1.0 docker://$R:2.1.0 >/dev/null
      crane tag --insecure $R:2.1.0 2.1 >/dev/null 2>&1
      crane tag --insecure $R:2.0.9 latest >/dev/null 2>&1
      cat > "$D/release/compose.yaml" <<EOT
    services:
      web:
        image: $R:2.1.1
      worker:
        image: $R@sha256:$(printf 'not-the-right-image' | sha256sum | cut -d' ' -f1)
    EOT
      cat > "$D/README.txt" <<'EOT'
    build/    : a Dockerfile that does not work. docker build is not available, so reason like the builder.
    stack/    : a compose file that fails. Fix errors one at a time with: docker compose config
    release/  : image references that do not resolve. Registry: 127.0.0.1:5050 (crane ls|digest --insecure).
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: dockerfile
    title: Repair a Dockerfile that cannot build
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-30/build/Dockerfile` has several defects. There is no `docker build` here, so read it the way the builder does: the folder next to it is the build context.

      Fix the Dockerfile in place so that every `COPY` source exists, the requirements file the `pip install` reads is really in the image at that point, the working directory is absolute, the port is valid (the app listens on 8080), and the command is in exec form and starts `main.py`, which must actually be in the image. `hadolint` must pass at warning level.
    verification_script: |
      D=/home/labuser/work/day-30/build; F=$D/Dockerfile
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" "$D" <<'PY'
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
      import posixpath
      ins = parse(sys.argv[1]); ctx = sys.argv[2]; wd = "/"; image = set()
      def ctxfiles(src):
          p = os.path.join(ctx, src.rstrip("/"))
          if os.path.isdir(p):
              return [(os.path.relpath(os.path.join(d, f), p), True) for d, _, fs in os.walk(p) for f in fs]
          if os.path.isfile(p): return [(os.path.basename(p), False)]
          return None
      if not ins or ins[0]["op"] != "FROM": fail("no FROM")
      for i in ins:
          a = i["args"]
          if i["op"] == "WORKDIR":
              wd = a if a.startswith("/") else posixpath.join(wd, a)
              if not a.startswith("/"): fail("line %d: WORKDIR must be absolute, `WORKDIR %s` would create %s relative to the previous directory" % (i["line"], a, wd))
          elif i["op"] == "COPY":
              parts = [x for x in a.split() if not x.startswith("--")]
              srcs, dst = parts[:-1], parts[-1]
              dst = dst if dst.startswith("/") else posixpath.join(wd, dst)
              dirdst = dst.endswith("/") or posixpath.normpath(dst) == posixpath.normpath(wd) or len(srcs) > 1
              dst = posixpath.normpath(dst)
              for s in srcs:
                  fl = ctxfiles(s)
                  if fl is None: fail("line %d: COPY source `%s` does not exist in the build context (ls the folder)" % (i["line"], s))
                  for rel, isdir in fl:
                      tgt = posixpath.join(dst, rel) if (isdir or dirdst) else dst
                      image.add(posixpath.normpath(tgt))
          elif i["op"] == "RUN":
              m = re.search(r"pip install\b.*?(?:-r|--requirement)\s+(\S+)", a)
              if m:
                  p = m.group(1) if m.group(1).startswith("/") else posixpath.join(wd, m.group(1))
                  if posixpath.normpath(p) not in image: fail("line %d: `pip install -r %s` reads %s, which is not in the image at that point (copy it first, and check the name)" % (i["line"], m.group(1), posixpath.normpath(p)))
          elif i["op"] == "EXPOSE":
              for p in a.split():
                  n = p.split("/")[0]
                  if not n.isdigit() or not 1 <= int(n) <= 65535: fail("line %d: %s is not a valid port (1 to 65535)" % (i["line"], p))
      cmd = [i for i in ins if i["op"] == "CMD"]
      if len(cmd) != 1: fail("one CMD is needed")
      j = jarr(cmd[0]["args"])
      if j is None: fail("CMD must be in exec form (a JSON array) so the app receives signals")
      if j[0].startswith("python") and len(j) > 1:
          p = j[1] if j[1].startswith("/") else posixpath.join(wd, j[1])
          if posixpath.normpath(p) not in image: fail("CMD runs %s, which is not in the image: the file exists in the context, check where COPY puts it" % posixpath.normpath(p))
      else: fail("the program must still start with python and main.py")
      if not any(i["op"] == "EXPOSE" for i in ins): fail("keep an EXPOSE with the right port (the app listens on 8080)")
      if not any(i["op"] == "EXPOSE" and "8080" in i["args"] for i in ins): fail("the app listens on 8080")
      PY
    hint_context: |
      Hint 1: `ls build` shows what the context holds. Compare every `COPY` source and every filename in the Dockerfile with it, letter by letter.
      Hint 2: A relative `WORKDIR` is joined to the previous one (`app` would become `/app` from `/`, but not in general). Use a path that starts with `/`.
      Hint 3: Walk through the file line by line and write down which files exist in the image after each instruction.
    explanation_context: |
      Most failed builds are one of: a path that does not exist in the context (typos, wrong directory, ignored by `.dockerignore`), a file used before it is copied, or a destination different from where the next step looks. Walking the instructions in order and tracking which files exist is what the checker does, and it is the fastest manual method too. Exec form also avoids a shell wrapper that swallows signals (day 22).
    solution_script: |
      cat > /home/labuser/work/day-30/build/Dockerfile <<'EOT'
      FROM python:3.12-slim AS base
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt
      COPY app_src/ .
      EXPOSE 8080
      CMD ["python", "main.py"]
      EOT
  - id_key: compose
    title: Repair a compose file that will not load
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-30/stack/compose.yaml` fails `docker compose config`. Fix it, one error at a time, keeping the three services and their images:

      - the file must load with the variable `DB_PASS` unset (give the database password a sensible local default)
      - every `depends_on` must name a real service, and a dependency with `service_healthy` needs a healthcheck
      - no two services may publish the same host port (`web` stays on 8080)
      - every volume and network that is used must be declared
      - restart policies must be valid
    verification_script: |
      D=/home/labuser/work/day-30/stack
      cfg=$(cd "$D" && env -u DB_PASS docker compose config --format json 2>&1) || { echo "docker compose config still fails:"; echo "$cfg" | head -3; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'keep the three services web, api and db' '(.services|keys)==["api","db","web"]'
      chk 'images must stay as they are' '.services.web.image=="nginx:1.27-alpine" and .services.api.image=="registry.local/api:3.1" and .services.db.image=="postgres:16-alpine"'
      chk 'two services publish the same host port: give every service its own' '[.services[].ports[]?.published]|(length==(unique|length))'
      chk 'web must still be reachable on host port 8080 and api on another published port' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
      chk 'api must still publish container port 5000' '.services.api.ports|map(select(.target==5000))|length==1'
      chk 'the database needs a password that does not break when DB_PASS is unset (use a default or a required-variable message, not an empty value)' '.services.db.environment.POSTGRES_PASSWORD|length>0'
      chk 'db is waited for with service_healthy, so it needs a healthcheck' '.services.db.healthcheck.test|length>0'
      chk 'the named volume must be declared at the top level' '.volumes|has("data")'
    hint_context: |
      Hint 1: `docker compose config` reports the first error it finds; fix it and run it again, repeat until it prints the model.
      Hint 2: Typical messages: `depends on undefined service`, `refers to undefined volume`, `undefined network`, `invalid restart policy`, `required variable ... is missing`.
      Hint 3: A valid restart policy is one of `no`, `always`, `on-failure`, `unless-stopped`. A published host port can belong to only one service.
    explanation_context: |
      Compose validates the model before it touches any container, so `config` is the first tool to reach for. It stops at the first error, which is why the loop is: run, read the message, fix, repeat. Some mistakes validate but fail later (two services on one host port start fine until the second one tries to bind), so read the rendered ports and volumes too.
    solution_script: |
      cat > /home/labuser/work/day-30/stack/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports: ["8080:80"]
          depends_on: [api]
          restart: unless-stopped
        api:
          image: registry.local/api:3.1
          ports: ["8081:5000"]
          networks: [backnet]
          depends_on:
            db:
              condition: service_healthy
        db:
          image: postgres:16-alpine
          environment:
            POSTGRES_PASSWORD: ${DB_PASS:-changeme-local-only}
          healthcheck:
            test: ["CMD-SHELL", "pg_isready -U postgres"]
            interval: 10s
            timeout: 3s
            retries: 5
          volumes:
            - data:/var/lib/postgresql/data
      volumes:
        data:
      networks:
        backnet:
      EOT
  - id_key: images
    title: Fix image references that do not resolve
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-30/release/compose.yaml` references images in the local registry `127.0.0.1:5050/svc`, and neither reference resolves. Find out which tags and digests really exist and fix the file:

      - `web` must use the **newest released version tag** of `svc` (the highest `x.y.z`; `latest` is not a release marker and may be stale)
      - `worker` must be pinned by **digest** to exactly the same image as `web`
    verification_script: |
      D=/home/labuser/work/day-30/release
      # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
      ensure_reg() {
        mkdir -p "$1"
        printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
        if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
          setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
          for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
        fi
      }
      ensure_reg "$D/.registry"
      R=127.0.0.1:5050/svc
      [ -s "$D/compose.yaml" ] || { echo "compose.yaml is missing"; exit 1; }
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -3; exit 1; }
      newest=$(crane ls --insecure $R | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
      dg=$(crane digest --insecure $R:$newest)
      web=$(jq -r '.services.web.image' <<<"$cfg"); worker=$(jq -r '.services.worker.image' <<<"$cfg")
      crane digest --insecure "$web" >/dev/null 2>&1 || { echo "web: $web does not exist in the registry (crane ls --insecure $R shows the real tags)"; exit 1; }
      [ "$web" = "$R:$newest" ] || { echo "web must run the newest released version tag (not latest, which can be stale): the registry knows the version tags, find the highest"; exit 1; }
      [ "$worker" = "$R@$dg" ] || { echo "worker must be pinned by digest to the same image as web ($newest); its digest does not match the registry"; exit 1; }
    hint_context: |
      Hint 1: `crane ls --insecure 127.0.0.1:5050/svc` lists the tags that exist. Sort the version tags as versions, not as text.
      Hint 2: `crane digest --insecure 127.0.0.1:5050/svc:<tag>` prints the digest to pin.
      Hint 3: A tag such as 2.1 can alias an exact version; the exact `x.y.z` tag is the one to deploy.
    explanation_context: |
      "Manifest unknown" almost always means the reference names something the registry does not have: a typo, a tag that was never pushed, or a digest of a different image. The registry is the source of truth, so list it (`crane ls`) and ask it for digests rather than guessing. `latest` is whatever someone last tagged that way, which is why release files should name a version and pin the digest.
    solution_script: |
      D=/home/labuser/work/day-30/release
      R=127.0.0.1:5050/svc
      newest=$(crane ls --insecure $R | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
      printf 'services:\n  web:\n    image: %s:%s\n  worker:\n    image: %s@%s\n' $R $newest $R "$(crane digest --insecure $R:$newest)" > $D/compose.yaml
---

This lab has no Docker daemon. Troubleshooting still works: errors come from reading files and from asking a registry, and the checks below follow the same reasoning a builder or a compose engine does. Use this lesson as a checklist for the first thing to look at when something does not start.

## The Dockerfile that does not build

When a build fails, work through the instructions in order and track the filesystem. For each `COPY`: does the source exist inside the build context, and is it excluded by `.dockerignore`? Where does it land (the destination is relative to the current `WORKDIR`)? For each `RUN`: are the files it reads already in the image at that line? For `CMD`/`ENTRYPOINT`: is the file it starts in the image, at the path you think? Common culprits are typos, a wrong directory, using a file before copying it, a relative `WORKDIR`, and a port or flag that is simply invalid.

```dockerfile
FROM python:3.12-slim AS base
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY app_src/ .
CMD ["python", "main.py"]
```

[[lab-task:1]]

## The compose file that does not load

`docker compose config` is the first step: it validates the model without starting anything and reports the first problem. Fix it and run it again. The usual list: a `depends_on` that names a service that does not exist, a volume or network that is used but not declared at the top level, an invalid `restart` value, a required variable that is not set, and two services publishing the same host port. A `service_healthy` dependency needs a healthcheck on the dependency, or startup waits forever.

```bash
docker compose config            # validate and render
docker compose config --services # which services would run
```

[[lab-task:2]]

## Image references that do not resolve

"manifest unknown" or "not found" means the registry has no such tag or digest. Ask the registry what exists: `crane ls` lists tags, `crane digest` resolves a tag to its digest, `crane manifest` shows what it points to. Compare version tags as versions (`2.10.0` is newer than `2.9.0`; `sort -V` does this), and remember that `latest` is only a label that someone moved. To deploy exactly what you tested, name a version and pin the digest.

```bash
crane ls --insecure 127.0.0.1:5050/svc | sort -V
crane digest --insecure 127.0.0.1:5050/svc:2.1.0
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d30-q1",
      "type": "mcq",
      "prompt": "docker compose config prints `service \"web\" depends on undefined service \"cachee\"`. What is the right first move?",
      "options": [
        {
          "id": "a",
          "text": "Compare the name with the services section: it is a typo, fix it (or remove the dependency) and run config again"
        },
        {
          "id": "b",
          "text": "Delete the volumes"
        },
        {
          "id": "c",
          "text": "Restart the Docker daemon"
        },
        {
          "id": "d",
          "text": "Add privileged: true"
        }
      ],
      "correct": "a",
      "explanation": "The message names the exact problem. Validate first, change one thing, validate again."
    },
    {
      "id": "d30-q2",
      "type": "mcq",
      "prompt": "Why is `sort` without -V a poor way to find the newest of the tags 2.9.0 and 2.10.0?",
      "options": [
        {
          "id": "a",
          "text": "Text order puts 2.10.0 before 2.9.0; version sort compares the numbers"
        },
        {
          "id": "b",
          "text": "sort removes the dots"
        },
        {
          "id": "c",
          "text": "Tags cannot be sorted"
        },
        {
          "id": "d",
          "text": "2.9.0 is always newer"
        }
      ],
      "correct": "a",
      "explanation": "Compare version parts numerically (sort -V)."
    }
  ]
}
```
