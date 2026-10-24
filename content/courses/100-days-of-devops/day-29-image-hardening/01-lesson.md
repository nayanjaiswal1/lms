---
kind: lesson
id_key: 100-days/day-29/lesson
course: 100-days-of-devops
section: day-29-image-hardening
section_title: "Day 29: Image security and hardening"
section_position: 34
title: "Day 29: Audit an image, harden a Dockerfile and lock down the runtime"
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
    D=/home/labuser/work/day-29
    mkdir -p "$D/harden" "$D/runtime"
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
      skopeo copy --dest-tls-verify=false oci:/usr/share/lab-static-images/app.oci:app:1.0 docker://127.0.0.1:5050/app:1.0 >/dev/null
      printf 'print("service")\n' > "$D/harden/app.py"
      printf 'flask==3.0.3\n' > "$D/harden/requirements.txt"
      printf 'DB_PASSWORD=hunter2\nAPI_TOKEN=abc123\n' > "$D/harden/.env"
      printf 'python:3.12-slim sha256:%s\n' "$(printf 'python:3.12-slim' | sha256sum | cut -d' ' -f1)" > "$D/harden/base-images.lock"
      cat > "$D/runtime/compose.yaml" <<'EOT'
    services:
      app:
        image: 127.0.0.1:5050/app:1.0
        privileged: true
        cap_add: [SYS_ADMIN]
        volumes:
          - /var/run/docker.sock:/var/run/docker.sock
        ports: ["8080:8080"]
    EOT
      cat > "$D/README.txt" <<'EOT'
    audit: the image 127.0.0.1:5050/app:1.0 (crane/skopeo --insecure / --tls-verify=false)
    harden: write harden/Dockerfile; harden/base-images.lock lists the approved base image digest
    runtime: harden runtime/compose.yaml
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: audit
    title: Audit an image for a root user and leaked secrets
    points: 25
    is_stateful: true
    description: |
      The registry on `127.0.0.1:5050` holds `app:1.0`. Review it as a security engineer, using only `crane`/`skopeo` and `jq` (and `tar` on layer blobs), and write every finding to `/home/labuser/work/day-29/audit.txt`, one per line, in this exact form:

      ```
      user=root
      secret-env=<NAME of an environment variable that holds a secret>
      secret-file=<path of a secret file inside a layer>
      ```

      Report only real findings: a line that is not a finding fails the check, and so does a missing one.
    verification_script: |
      D=/home/labuser/work/day-29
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
      [ -s "$D/audit.txt" ] || { echo "write your findings to /home/labuser/work/day-29/audit.txt"; exit 1; }
      python3 - "$D/audit.txt" <<'PY'
      import json, re, subprocess, sys, tarfile, io
      R = "127.0.0.1:5050/app:1.0"
      def crane(*a): return subprocess.run(["crane", "--insecure", *a], capture_output=True, check=True).stdout
      cfg = json.loads(crane("config", R)); man = json.loads(crane("manifest", R))
      want = set()
      if cfg["config"].get("User", "") in ("", "0", "root"): want.add("user=root")
      for e in cfg["config"].get("Env", []):
          k = e.split("=", 1)[0]
          if re.search(r"TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY", k, re.I): want.add("secret-env=" + k)
      for l in man["layers"]:
          data = crane("blob", R.rsplit(":", 1)[0] + "@" + l["digest"])
          try: t = tarfile.open(fileobj=io.BytesIO(data), mode="r:*")
          except Exception: continue
          for n in t.getnames():
              n = n.lstrip("./")
              if re.search(r"(^|/)(\.env|id_rsa|[^/]*\.pem|[^/]*\.key)$", n): want.add("secret-file=" + n)
      got = {re.sub(r"\s+", "", l) for l in open(sys.argv[1]).read().splitlines() if l.strip()}
      if got - want: print("not a finding in this image (check each line against the config and layers): " + ", ".join(sorted(got - want))); sys.exit(1)
      if want - got: print("%d finding(s) missing: look at the user, the environment variables and the files inside the layers" % len(want - got)); sys.exit(1)
      PY
    hint_context: |
      Hint 1: The config holds `User` (empty means root) and `Env`. Look for names such as TOKEN, SECRET, PASSWORD or KEY.
      Hint 2: Files live in the layers: fetch a layer with `crane blob --insecure 127.0.0.1:5050/app@sha256:... | tar -tz` and look for `.env`, keys and certificates.
      Hint 3: There are exactly three findings: the user, one secret variable and one secret file. The file path has no leading slash.
    explanation_context: |
      Secrets leak into images in three places: environment variables set with `ENV` (visible in the config and history), files copied by `COPY . .` (a `.env` stays in its layer even if a later layer deletes it) and build arguments. A scanner automates this, but the data is all in the manifest, the config and the layers, as you just saw. Running as root is the third classic finding: a bug in the app is then a root process.
    solution_script: |
      D=/home/labuser/work/day-29
      printf 'user=root\nsecret-env=API_TOKEN\nsecret-file=srv/.env\n' > $D/audit.txt
  - id_key: dockerfile
    title: Write a hardened Dockerfile
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-29/harden` write the `Dockerfile` for the app (`app.py`, `requirements.txt`) with these properties:

      - the final `FROM` is the **approved base pinned by digest**: image and digest are in `base-images.lock`
      - a dedicated user is created in the image and the image ends with `USER` and a **numeric** id of 1000 or more
      - a `HEALTHCHECK`, `COPY` (not `ADD`), exec-form `CMD`, no secret in `ENV` or `ARG`
      - the secret file `.env` in the folder must not be sent to the builder (write `.dockerignore`)

      `hadolint` must report nothing at warning level.
    verification_script: |
      D=/home/labuser/work/day-29/harden; F=$D/Dockerfile
      [ -s "$F" ] || { echo "write /home/labuser/work/day-29/harden/Dockerfile"; exit 1; }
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
      import os, re, sys
      def _rx(p):
          out, i = "", 0
          while i < len(p):
              if p.startswith("**/", i): out += "(?:.*/)?"; i += 3
              elif p.startswith("**", i): out += ".*"; i += 2
              elif p[i] == "*": out += "[^/]*"; i += 1
              elif p[i] == "?": out += "[^/]"; i += 1
              else: out += re.escape(p[i]); i += 1
          return re.compile("^" + out + "$")
      def _rules(path):
          r = []
          if os.path.exists(path):
              for l in open(path).read().splitlines():
                  l = l.strip()
                  if not l or l.startswith("#"): continue
                  neg = l.startswith("!")
                  if neg: l = l[1:].strip()
                  r.append((neg, _rx(os.path.normpath(l.lstrip("/")))))
          return r
      def sent(root):
          """Files of the build context that are sent to the builder. Same rules as .dockerignore:
          patterns are relative to the context root, the last matching line wins, a match on a parent
          directory covers its contents, Dockerfile and .dockerignore are always sent."""
          rs = _rules(os.path.join(root, ".dockerignore")); out = []
          for d, ds, fs in os.walk(root):
              for f in fs:
                  rel = os.path.relpath(os.path.join(d, f), root)
                  if rel in (".dockerignore", "Dockerfile"):
                      out.append(rel); continue
                  parts = rel.split("/"); cands = ["/".join(parts[:k]) for k in range(1, len(parts) + 1)]
                  ex = False
                  for neg, r in rs:
                      if any(r.match(c) for c in cands): ex = not neg
                  if not ex: out.append(rel)
          return sorted(out)
      ins = parse(sys.argv[1]); st = stages(ins); D = sys.argv[2]
      lock = open(D + "/base-images.lock").read().split()
      if not st or st[-1]["base"] != lock[0] + "@" + lock[1]: fail("the final FROM must be the approved base pinned by digest: FROM %s@%s" % (lock[0], lock[1]))
      users = [i["args"] for i in st[-1]["ins"] if i["op"] == "USER"]
      if not users or not re.fullmatch(r"(\d+)(:\d+)?", users[-1]) or int(users[-1].split(":")[0]) < 1000: fail("finish with USER <numeric id of 1000 or more> so the container never runs as root (a numeric id also works with runAsNonRoot)")
      if not any(i["op"] == "HEALTHCHECK" and "NONE" not in i["args"] for i in st[-1]["ins"]): fail("add a HEALTHCHECK")
      for i in ins:
          if i["op"] in ("ENV", "ARG") and re.search(r"TOKEN|SECRET|PASSWORD|API_?KEY", i["args"], re.I): fail("line %d: never put secrets in ENV or ARG; they stay in the image history" % i["line"])
          if i["op"] == "ADD": fail("line %d: use COPY, ADD can fetch URLs and unpack archives" % i["line"])
      if not any(i["op"] == "RUN" and re.search(r"useradd|adduser", i["args"]) for i in st[-1]["ins"]): fail("create the user in the image (useradd or adduser) before USER")
      if ".env" in sent(D): fail(".env would be sent to the builder: add it to .dockerignore")
      cmd = [i for i in st[-1]["ins"] if i["op"] in ("CMD", "ENTRYPOINT")]
      if not cmd or any(jarr(i["args"]) is None for i in cmd): fail("keep CMD or ENTRYPOINT in exec form")
      PY
    hint_context: |
      Hint 1: `FROM name@sha256:...` pins the exact base image. Copy the two words of `base-images.lock`.
      Hint 2: `RUN useradd --uid 10001 ...` then `USER 10001`: Kubernetes' `runAsNonRoot` can only verify a numeric user.
      Hint 3: `.dockerignore` with `.env`; secrets reach the app at run time (day 28), never the build.
    explanation_context: |
      Hardening an image is a short list: pin the base by digest so it cannot change under you, run as an unprivileged user, keep secrets out of every layer, include a healthcheck, and ship only what the program needs. Digest pins come from a trusted list (an internal registry or `base-images.lock`), not from whatever the tag points at today.
    solution_script: |
      D=/home/labuser/work/day-29/harden
      read -r IMG DG < $D/base-images.lock
      cat > $D/Dockerfile <<EOT
      FROM $IMG@$DG
      RUN useradd --uid 10001 --no-create-home --shell /usr/sbin/nologin app
      WORKDIR /app
      COPY requirements.txt .
      RUN pip install --no-cache-dir -r requirements.txt
      COPY --chown=10001:10001 app.py .
      USER 10001
      HEALTHCHECK --interval=30s --timeout=3s CMD ["python", "-c", "import sys; sys.exit(0)"]
      CMD ["python", "app.py"]
      EOT
      printf '.env\n.git\n' > $D/.dockerignore
  - id_key: runtime
    title: Lock down the container at run time
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-29/runtime/compose.yaml` runs the app as a privileged root container with the Docker socket mounted. Rewrite the `app` service (same image, still publishing 8080) so that:

      - it is not `privileged`, has no `cap_add`, and drops all capabilities (`cap_drop: [ALL]`)
      - the Docker socket is not mounted
      - it runs as user `10001:10001`, with a `read_only` root filesystem and a `tmpfs` on `/tmp`
      - `no-new-privileges:true` is set, `pids_limit` is at most 200 and a `mem_limit` is set
    verification_script: |
      D=/home/labuser/work/day-29/runtime
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'keep one service named app' '(.services|keys)==["app"]'
      chk 'remove privileged: true' '(.services.app.privileged // false)==false'
      chk 'remove cap_add and drop every capability: cap_drop: [ALL]' '(.services.app.cap_add // [])==[] and ((.services.app.cap_drop // [])|index("ALL")!=null)'
      chk 'never mount the docker socket into a container' '((.services.app.volumes // [])|map(.source // "")|map(test("docker.sock"))|any)|not'
      chk 'run as a non-root user: user: "10001:10001"' '(.services.app.user // "")|test("^[1-9][0-9]{3,}")'
      chk 'make the root filesystem read only: read_only: true' '.services.app.read_only==true'
      chk 'block privilege gain: security_opt: [no-new-privileges:true]' '(.services.app.security_opt // [])|index("no-new-privileges:true")!=null'
      chk 'give scratch space with a tmpfs at /tmp' '((.services.app.volumes // [])|map(select(.type=="tmpfs" and .target=="/tmp"))|length==1) or ((.services.app.tmpfs // [])|index("/tmp")!=null)'
      chk 'limit processes: pids_limit between 1 and 200' '(.services.app.pids_limit // 0)|(.>=1 and .<=200)'
      chk 'limit memory: mem_limit (for example 256m)' '(.services.app.mem_limit // 0|tonumber)>0'
      chk 'keep publishing 8080' '.services.app.ports|map(select(.target==8080))|length==1'
    hint_context: |
      Hint 1: `privileged: true` gives the container nearly all host capabilities; the Docker socket is root on the host.
      Hint 2: Compose options: `cap_drop`, `read_only`, `tmpfs`, `security_opt`, `user`, `pids_limit`, `mem_limit`.
      Hint 3: Check with `docker compose config`; each missing control is named by the checker.
    explanation_context: |
      Defence in depth for a running container: no extra capabilities, a read-only root filesystem so an attacker cannot drop tools, `no-new-privileges` so setuid binaries do not escalate, resource limits so one container cannot starve the host, and above all no Docker socket or privileged mode, either of which hands over the whole machine. Kubernetes has the same controls in a pod's `securityContext` (day 90).
    solution_script: |
      cat > /home/labuser/work/day-29/runtime/compose.yaml <<'EOT'
      services:
        app:
          image: 127.0.0.1:5050/app:1.0
          user: "10001:10001"
          read_only: true
          cap_drop: [ALL]
          security_opt:
            - no-new-privileges:true
          tmpfs:
            - /tmp
          pids_limit: 100
          mem_limit: 256m
          ports: ["8080:8080"]
      EOT
---

This lab has no Docker daemon, so there are no scanners or containers to run. The security work here is reading data (image configs, layers, Dockerfiles, compose files) that is fully available without one.

## Reading an image as an auditor

An image tells you everything about how it will run: `crane config` shows the user, environment, entrypoint and history, and `crane blob ... | tar -t` lists the files in a layer. Look for four things. The **user**: an empty `User` means root. **Secrets in the environment**: names such as `TOKEN`, `PASSWORD`, `API_KEY`. **Secret files**: `.env`, private keys, certificates inside layers. Deleting a file in a later layer does not remove it from the earlier one. And the **base image**: old or unpinned.

```bash
crane config --insecure 127.0.0.1:5050/app:1.0 | jq '.config.User, .config.Env'
crane blob --insecure 127.0.0.1:5050/app@sha256:<layer> | tar -tz
```

[[lab-task:1]]

## A hardened Dockerfile

Pin the base image by digest (`FROM name@sha256:...`) so the build cannot silently change, and take the digest from an approved list. Create an unprivileged user and switch to it with a **numeric** `USER` so orchestrators can verify it. Use `COPY` rather than `ADD`. Add a `HEALTHCHECK`. Never put secrets in `ENV` or `ARG`: both end up in the image history; pass them at run time (day 28). Keep secret-bearing files out of the context with `.dockerignore` (day 24).

```dockerfile
FROM python:3.12-slim@sha256:<approved digest>
RUN useradd --uid 10001 --no-create-home app
COPY --chown=10001:10001 app.py .
USER 10001
```

[[lab-task:2]]

## Runtime controls in Compose

Even a good image can be run badly. The main controls: `cap_drop: [ALL]` (add back only what you need), `read_only: true` plus a `tmpfs` for scratch paths, `security_opt: ["no-new-privileges:true"]`, a non-root `user`, and `pids_limit` and `mem_limit` against runaway processes. Two settings are never acceptable in normal workloads: `privileged: true` and a mounted `/var/run/docker.sock`, because either one gives the container control of the host.

```yaml
services:
  app:
    user: "10001:10001"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    tmpfs: ["/tmp"]
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d29-q1",
      "type": "mcq",
      "prompt": "A Dockerfile runs `COPY . .` (which copies .env) and a later step runs `RUN rm .env`. Is the secret gone from the image?",
      "options": [
        {
          "id": "a",
          "text": "No: it stays in the earlier layer and can be extracted; keep it out of the build context instead"
        },
        {
          "id": "b",
          "text": "Yes, rm removes it everywhere"
        },
        {
          "id": "c",
          "text": "Only if the image is squashed by the registry"
        },
        {
          "id": "d",
          "text": "Yes, but only on the next tag"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable; the delete is recorded in a later layer. Use .dockerignore and run-time secrets."
    },
    {
      "id": "d29-q2",
      "type": "mcq",
      "prompt": "Why is mounting /var/run/docker.sock into a container dangerous?",
      "options": [
        {
          "id": "a",
          "text": "Whoever can talk to the socket can start privileged containers and take over the host"
        },
        {
          "id": "b",
          "text": "It slows down networking"
        },
        {
          "id": "c",
          "text": "It disables logging"
        },
        {
          "id": "d",
          "text": "It only exposes read-only metrics"
        }
      ],
      "correct": "a",
      "explanation": "The Docker API is root-equivalent on the host. Treat access to the socket as root."
    }
  ]
}
```
