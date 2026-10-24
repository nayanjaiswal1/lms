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
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 65
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-29
    mkdir -p "$D/harden" "$D/runtime"
    for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
    # the "approved" base image: python:3.12-alpine mirrored into the lab registry, which gives it a digest
    if ! curl -sf http://localhost:5000/v2/base/python/tags/list | grep -q '3.12-alpine'; then
      docker tag python:3.12-alpine localhost:5000/base/python:3.12-alpine
      docker push -q localhost:5000/base/python:3.12-alpine >/dev/null
    fi
    DG=$(curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' http://localhost:5000/v2/base/python/manifests/3.12-alpine | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
    printf 'localhost:5000/base/python %s\n' "$DG" > "$D/harden/base-images.lock"
    if [ ! -e "$D/.seeded" ]; then
      # the image to audit: a random secret variable and secret file per lab, plus harmless decoys
      ENVS=(STRIPE_SECRET SMTP_PASSWD PAYMENTS_API_KEY)
      FILES=(etc/app/tls.key opt/deploy/id_rsa home/app/.env)
      K=${ENVS[$((RANDOM % 3))]}; F=${FILES[$((RANDOM % 3))]}
      B=$(mktemp -d)
      mkdir -p "$B/payload/$(dirname "$F")" "$B/payload/srv"
      printf 'material=%s\n' "$(openssl rand -hex 8)" > "$B/payload/$F"
      printf 'listen=8080\n' > "$B/payload/srv/app.conf"
      cat > "$B/Dockerfile" <<EOT
    FROM alpine:3.20
    ENV APP_ENV=production LOG_LEVEL=info $K=$(openssl rand -hex 8)
    COPY payload/ /
    RUN rm -f /$F
    CMD ["sleep", "600"]
    EOT
      docker build -q -t app:1.0 "$B" >/dev/null
      rm -rf "$B"
      cat > "$D/harden/app.py" <<'EOT'
    from http.server import BaseHTTPRequestHandler, HTTPServer
    import os


    class H(BaseHTTPRequestHandler):
        def do_GET(self):
            body = ("uid=%d" % os.getuid()).encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)


    HTTPServer(("", 8080), H).serve_forever()
    EOT
      printf 'DB_PASSWORD=%s\nAPI_TOKEN=%s\n' "$(openssl rand -hex 6)" "$(openssl rand -hex 6)" > "$D/harden/.env"
      cat > "$D/runtime/server.py" <<'EOT'
    import http.server, json, os


    def probe(path):
        try:
            with open(os.path.join(path, "probe-%d" % os.getpid()), "w"):
                pass
            os.remove(os.path.join(path, "probe-%d" % os.getpid()))
            return True
        except OSError:
            return False


    class H(http.server.BaseHTTPRequestHandler):
        def do_GET(self):
            st = dict(l.split(":\t", 1) for l in open("/proc/self/status").read().splitlines() if ":\t" in l)
            body = json.dumps({
                "uid": os.getuid(),
                "cap_eff": st["CapEff"].strip(),
                "no_new_privs": st["NoNewPrivs"].strip(),
                "root_fs_writable": probe("/var/tmp"),
                "tmp_writable": probe("/tmp"),
                "docker_sock": os.path.exists("/var/run/docker.sock"),
            }).encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)


    http.server.HTTPServer(("", 8080), H).serve_forever()
    EOT
      cat > "$D/runtime/compose.yaml" <<'EOT'
    services:
      app:
        image: python:3.12-alpine
        command: ["python", "/srv/server.py"]
        privileged: true
        cap_add: [SYS_ADMIN]
        volumes:
          - /var/run/docker.sock:/var/run/docker.sock
          - ./server.py:/srv/server.py:ro
        ports: ["8080:8080"]
    EOT
      cat > "$D/README.txt" <<'EOT'
    audit: the image app:1.0 is already on this machine (docker image inspect, docker history, docker save | tar)
    harden: write harden/Dockerfile and harden/.dockerignore; harden/base-images.lock lists the approved base image and its digest
    runtime: harden runtime/compose.yaml
    EOT
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: audit
    title: Audit an image for a root user and leaked secrets
    points: 25
    is_stateful: true
    verify_timeout_seconds: 30
    description: |
      The image `app:1.0` is on this machine (`docker images`). Review it as a security engineer, using only `docker` (`image inspect`, `history`, `save`), `jq` and `tar`, and write every finding to `/home/labuser/work/day-29/audit.txt`, one per line, in this exact form:

      ```
      user=root
      secret-env=<NAME of an environment variable that holds a secret>
      secret-file=<path of a secret file inside a layer>
      ```

      Report only real findings: a line that is not a finding fails the check, and so does a missing one. The secret file is not in the final filesystem, so `docker run` will not show it.
    verification_script: |
      D=/home/labuser/work/day-29
      [ -s "$D/audit.txt" ] || { echo "write your findings to /home/labuser/work/day-29/audit.txt"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      docker save -o "$T/img.tar" app:1.0 || { echo "image app:1.0 is missing: run the lab setup again"; exit 1; }
      python3 - "$D/audit.txt" "$T/img.tar" <<'PY'
      import json, re, subprocess, sys, tarfile
      cfg = json.loads(subprocess.run(["docker", "image", "inspect", "app:1.0"], capture_output=True, check=True).stdout)[0]["Config"]
      want = set()
      if cfg.get("User", "") in ("", "0", "root"): want.add("user=root")
      for e in cfg.get("Env") or []:
          k = e.split("=", 1)[0]
          if re.search(r"TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY", k, re.I): want.add("secret-env=" + k)
      t = tarfile.open(sys.argv[2])
      for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
          for n in tarfile.open(fileobj=t.extractfile(l)).getnames():
              n = re.sub(r"^\./", "", n)
              if re.search(r"(^|/)(\.env|id_rsa|[^/]*\.pem|[^/]*\.key)$", n): want.add("secret-file=" + n)
      got = {re.sub(r"\s+", "", l) for l in open(sys.argv[1]).read().splitlines() if l.strip()}
      if got - want: print("not a finding in this image (check each line against the config and layers): " + ", ".join(sorted(got - want))); sys.exit(1)
      if want - got: print("%d finding(s) missing: look at the user, the environment variables and the files inside the layers" % len(want - got)); sys.exit(1)
      PY
    hint_context: |
      Hint 1: `docker image inspect app:1.0 | jq '.[0].Config | {User, Env}'` shows the user (empty means root) and the environment. Look for names such as TOKEN, SECRET, PASSWORD or KEY.
      Hint 2: Files live in the layers: `docker save app:1.0 -o app.tar`, then `tar -tf app.tar` and `tar -xOf app.tar manifest.json` list the layer archives; list each one with `tar -tf` after extracting it. `docker history` shows which step added or removed what.
      Hint 3: There are exactly three findings: the user, one secret variable and one secret file. The file path has no leading slash, and the file was deleted by a later step but is still inside an earlier layer.
    explanation_context: |
      Secrets leak into images in three places: environment variables set with `ENV` (visible in the config and history), files copied by `COPY . .` (a `.env` stays in its layer even if a later layer deletes it) and build arguments. A scanner automates this, but the data is all in the image config and the layers, as you just saw. Running as root is the third classic finding: a bug in the app is then a root process. The secret names are different in every lab, so the answer comes from the image on this machine, not from memory.
    solution_script: |
      D=/home/labuser/work/day-29
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      docker save -o "$T/img.tar" app:1.0
      python3 - "$D/audit.txt" "$T/img.tar" <<'PY'
      import json, re, subprocess, sys, tarfile
      cfg = json.loads(subprocess.run(["docker", "image", "inspect", "app:1.0"], capture_output=True, check=True).stdout)[0]["Config"]
      out = []
      if cfg.get("User", "") in ("", "0", "root"): out.append("user=root")
      out += ["secret-env=" + e.split("=", 1)[0] for e in cfg.get("Env") or [] if re.search(r"TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY", e.split("=", 1)[0])]
      t = tarfile.open(sys.argv[2])
      for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
          out += ["secret-file=" + re.sub(r"^\./", "", n) for n in tarfile.open(fileobj=t.extractfile(l)).getnames() if re.search(r"(^|/)(\.env|id_rsa|[^/]*\.pem|[^/]*\.key)$", n)]
      open(sys.argv[1], "w").write("\n".join(out) + "\n")
      PY
  - id_key: dockerfile
    title: Write a hardened Dockerfile
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      In `/home/labuser/work/day-29/harden` write the `Dockerfile` for the app (`app.py`, a small web server on port 8080) with these properties:

      - the final `FROM` is the **approved base pinned by digest**: image and digest are in `base-images.lock`
      - a dedicated user is created in the image and the image ends with `USER` and a **numeric** id of 1000 or more
      - a `HEALTHCHECK` that really asks the app (busybox `wget` is in the base), `COPY` (not `ADD`), exec-form `CMD`, no secret in `ENV` or `ARG`
      - the secret file `.env` in the folder must not be sent to the builder (write `.dockerignore`)

      `hadolint` must report nothing at warning level, and `docker build -t hardened .` must produce an image whose container answers on 8080 as that user and reports `healthy`. The offline lab cannot `pip install`, so the app uses only the standard library.
    verification_script: |
      D=/home/labuser/work/day-29/harden; F=$D/Dockerfile
      [ -s "$F" ] || { echo "write /home/labuser/work/day-29/harden/Dockerfile"; exit 1; }
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      read -r IMG DG < "$D/base-images.lock"
      last=$(grep -iE '^[[:space:]]*FROM[[:space:]]' "$F" | tail -1 | awk '{for(i=2;i<=NF;i++) if ($i !~ /^--/) {print $i; exit}}')
      [ "$last" = "$IMG@$DG" ] || { echo "the final FROM must be the approved base pinned by digest: FROM $IMG@$DG"; exit 1; }
      grep -iE '^[[:space:]]*(ENV|ARG)[[:space:]].*(TOKEN|SECRET|PASSWORD|PASSWD|API_?KEY)' "$F" && { echo "never put secrets in ENV or ARG; they stay in the image history"; exit 1; }
      grep -iE '^[[:space:]]*ADD[[:space:]]' "$F" && { echo "use COPY, ADD can fetch URLs and unpack archives"; exit 1; }
      P=d29v$$; T=$(mktemp -d)
      cleanup() { docker rm -f "$P" >/dev/null 2>&1; docker rmi -f "$P:t" "$P:ctx" >/dev/null 2>&1; rm -rf "$T"; }
      trap cleanup EXIT
      # 1) what the builder is sent: build a probe image from a copy of the folder with the student's .dockerignore
      cp -a "$D" "$T/ctx"; printf 'FROM alpine:3.20\nCOPY . /ctx\n' > "$T/ctx/Dockerfile"
      docker build -q -t "$P:ctx" "$T/ctx" >/dev/null 2>&1 || { echo "the probe build failed: keep the folder buildable"; exit 1; }
      docker run --rm --entrypoint sh "$P:ctx" -c 'test ! -e /ctx/.env' || { echo ".env would be sent to the builder: add it to .dockerignore"; exit 1; }
      # 2) the student's own Dockerfile, built for real
      docker build -q -t "$P:t" "$D" >"$T/build.log" 2>&1 || { echo "docker build fails:"; tail -4 "$T/build.log"; exit 1; }
      docker save -o "$T/img.tar" "$P:t"
      python3 - "$T/img.tar" "$P:t" <<'PY' || exit 1
      import json, re, subprocess, sys, tarfile
      def fail(m): print(m); sys.exit(1)
      ins = lambda r: json.loads(subprocess.run(["docker", "image", "inspect", r], capture_output=True, check=True).stdout)[0]
      img = ins(sys.argv[2]); cfg = img["Config"]
      u = (cfg.get("User") or "").split(":")[0]
      if not u.isdigit() or int(u) < 1000: fail("finish with USER <numeric id of 1000 or more> so the container never runs as root (a numeric id also works with runAsNonRoot)")
      hc = cfg.get("Healthcheck") or {}
      if not hc.get("Test") or hc["Test"][0] == "NONE": fail("add a HEALTHCHECK")
      cmd = (cfg.get("Entrypoint") or []) + (cfg.get("Cmd") or [])
      if not cmd or cmd[0] in ("/bin/sh", "sh", "bash") : fail("keep CMD or ENTRYPOINT in exec form (JSON array) so the app is PID 1 and gets signals")
      base = ins("python:3.12-alpine")["RootFS"]["Layers"]
      if img["RootFS"]["Layers"][:len(base)] != base: fail("the image is not built on the approved base")
      env = " ".join(cfg.get("Env") or [])
      secrets = [l.split("=", 1)[1] for l in open("/home/labuser/work/day-29/harden/.env").read().split() if "=" in l]
      hist = subprocess.run(["docker", "history", "--no-trunc", "--format", "{{.CreatedBy}}", sys.argv[2]], capture_output=True, text=True).stdout
      if any(s in env or s in hist for s in secrets): fail("a secret value is baked into the image environment or history")
      t = tarfile.open(sys.argv[1])
      for l in json.load(t.extractfile("manifest.json"))[0]["Layers"]:
          for n in tarfile.open(fileobj=t.extractfile(l)).getnames():
              if re.search(r"(^|/)\.env$", n): fail("a .env file is inside an image layer (%s): keep it out of the build" % n)
      PY
      # 3) run it
      docker run -d --name "$P" --health-interval 1s --health-timeout 2s --health-retries 3 -p 18029:8080 "$P:t" >/dev/null || { echo "the container does not start"; exit 1; }
      ok=
      for i in $(seq 1 20); do
        [ "$(docker inspect -f '{{.State.Health.Status}}' "$P")" = healthy ] && ok=1 && break
        [ "$(docker inspect -f '{{.State.Running}}' "$P")" = true ] || break
        sleep 0.5
      done
      [ -n "$ok" ] || { echo "the container never became healthy (docker inspect shows the probe output): the HEALTHCHECK must succeed against the running app"; exit 1; }
      body=$(curl -s -m 3 localhost:18029) || { echo "nothing answers on port 8080 inside the container"; exit 1; }
      uid=${body#uid=}
      [ "$uid" -ge 1000 ] 2>/dev/null || { echo "the app must run as an unprivileged user (it reported: $body)"; exit 1; }
    hint_context: |
      Hint 1: `FROM name@sha256:...` pins the exact base image. Copy the two words of `base-images.lock`, joined with `@`.
      Hint 2: busybox `adduser -D -u 10001 app`, then `USER 10001`: Kubernetes' `runAsNonRoot` can only verify a numeric user. A healthcheck such as `wget -qO- http://127.0.0.1:8080/ || exit 1` asks the app itself.
      Hint 3: `.dockerignore` with `.env`; secrets reach the app at run time (day 28), never the build. Debug with `docker build -t hardened .`, `docker run -d --name h -p 8080:8080 hardened`, `docker inspect h | jq '.[0].State.Health'`.
    explanation_context: |
      Hardening an image is a short list: pin the base by digest so it cannot change under you, run as an unprivileged user, keep secrets out of every layer, include a healthcheck, and ship only what the program needs. Digest pins come from a trusted list (an internal registry or `base-images.lock`), not from whatever the tag points at today. The checker builds your Dockerfile with the real daemon and inspects the result: the user, the health state, the layers and the process that answers on the port.
    solution_script: |
      D=/home/labuser/work/day-29/harden
      read -r IMG DG < $D/base-images.lock
      cat > $D/Dockerfile <<EOT
      FROM $IMG@$DG
      RUN adduser -D -H -u 10001 app
      WORKDIR /app
      COPY --chown=10001:10001 app.py .
      USER 10001
      HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/ >/dev/null || exit 1
      CMD ["python", "app.py"]
      EOT
      printf '.env\n.git\n' > $D/.dockerignore
  - id_key: runtime
    title: Lock down the container at run time
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-29/runtime/compose.yaml` runs a small status server (`server.py`, mounted read-only) as a privileged root container with the Docker socket mounted. Rewrite the `app` service (same image, still publishing 8080, still mounting `server.py` at `/srv/server.py`) so that:

      - it is not `privileged`, has no `cap_add`, and drops all capabilities (`cap_drop: [ALL]`)
      - the Docker socket is not mounted
      - it runs as user `10001:10001`, with a `read_only` root filesystem and a `tmpfs` on `/tmp`
      - `no-new-privileges:true` is set, `pids_limit` is at most 200 and a `mem_limit` is set

      Start it with `docker compose up -d` and read what the server reports with `curl localhost:8080` (user, capabilities, writable paths).
    verification_script: |
      D=/home/labuser/work/day-29/runtime
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      jq -e '(.services|keys)==["app"] and (.services.app.ports|map(select(.target==8080))|length==1)' <<<"$cfg" >/dev/null || { echo "keep one service named app that publishes container port 8080"; exit 1; }
      P=d29r$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network rm "${P}_default" >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$D/server.py" "$T/"
      printf 'services:\n  app:\n    ports: !override ["18029:8080"]\n' > "$T/override.yaml"
      (cd "$T" && timeout 40 docker compose -p "$P" -f compose.yaml -f override.yaml up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
      c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=app")
      [ -n "$c" ] || { echo "the app container is not running (docker compose logs app): a read-only root needs the tmpfs and the server must still start"; exit 1; }
      ins=$(docker inspect "$c" | jq '.[0]')
      chk() { jq -e "$2" <<<"$ins" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'remove privileged: true' '.HostConfig.Privileged==false'
      chk 'remove cap_add and drop every capability: cap_drop: [ALL]' '((.HostConfig.CapAdd // [])==[]) and ((.HostConfig.CapDrop // [])|index("ALL")!=null)'
      chk 'never mount the docker socket into a container' '[.Mounts[].Source|select(test("docker.sock"))]|length==0'
      chk 'run as a non-root user: user: "10001:10001"' '.Config.User|test("^10001")'
      chk 'make the root filesystem read only: read_only: true' '.HostConfig.ReadonlyRootfs==true'
      chk 'block privilege gain: security_opt: [no-new-privileges:true]' '(.HostConfig.SecurityOpt // [])|map(select(startswith("no-new-privileges")))|length>0'
      chk 'give scratch space with a tmpfs at /tmp' '(.HostConfig.Tmpfs // {})|has("/tmp")'
      chk 'limit processes: pids_limit between 1 and 200' '(.HostConfig.PidsLimit // 0)|(.>=1 and .<=200)'
      chk 'limit memory: mem_limit (for example 256m)' '(.HostConfig.Memory // 0)>0'
      chk 'keep the same image (python:3.12-alpine)' '.Config.Image=="python:3.12-alpine"'
      # what the process itself sees
      st=
      for i in $(seq 1 20); do st=$(curl -s -m 2 localhost:18029) && [ -n "$st" ] && break; sleep 0.5; done
      [ -n "$st" ] || { echo "the server does not answer on 8080 (docker compose logs app)"; exit 1; }
      jq -e '.uid==10001' <<<"$st" >/dev/null || { echo "the process must run as uid 10001"; exit 1; }
      jq -e '.cap_eff=="0000000000000000"' <<<"$st" >/dev/null || { echo "the process still has capabilities: cap_drop: [ALL]"; exit 1; }
      jq -e '.no_new_privs=="1"' <<<"$st" >/dev/null || { echo "no-new-privileges is not in effect"; exit 1; }
      jq -e '.root_fs_writable==false and .tmp_writable==true' <<<"$st" >/dev/null || { echo "the root filesystem must be read only while /tmp stays writable (tmpfs)"; exit 1; }
      jq -e '.docker_sock==false' <<<"$st" >/dev/null || { echo "the docker socket is still visible inside the container"; exit 1; }
    hint_context: |
      Hint 1: `privileged: true` gives the container nearly all host capabilities; the Docker socket is root on the host.
      Hint 2: Compose options: `cap_drop`, `read_only`, `tmpfs`, `security_opt`, `user`, `pids_limit`, `mem_limit`.
      Hint 3: Keep the `./server.py:/srv/server.py:ro` mount. After `docker compose up -d`, `curl localhost:8080` shows what the process sees and `docker inspect` the settings; the checker names each missing control.
    explanation_context: |
      Defence in depth for a running container: no extra capabilities, a read-only root filesystem so an attacker cannot drop tools, `no-new-privileges` so setuid binaries do not escalate, resource limits so one container cannot starve the host, and above all no Docker socket or privileged mode, either of which hands over the whole machine. The checker starts your file and compares the daemon's record (`docker inspect`) with what the process reports about itself (capability set, uid, writable paths). Kubernetes has the same controls in a pod's `securityContext` (day 90).
    solution_script: |
      cat > /home/labuser/work/day-29/runtime/compose.yaml <<'EOT'
      services:
        app:
          image: python:3.12-alpine
          command: ["python", "/srv/server.py"]
          user: "10001:10001"
          read_only: true
          cap_drop: [ALL]
          security_opt:
            - no-new-privileges:true
          tmpfs:
            - /tmp
          pids_limit: 100
          mem_limit: 256m
          volumes:
            - ./server.py:/srv/server.py:ro
          ports: ["8080:8080"]
      EOT
---

This lab has a real Docker daemon, so you can read images, build them and run them. There is no internet: the images are already on the machine, and the "approved" base image for the second task lives in the lab's own registry on `localhost:5000`.

## Reading an image as an auditor

An image tells you everything about how it will run: `docker image inspect` shows the user, environment, entrypoint and healthcheck, `docker history` shows the steps that built it, and `docker save` gives you the layers as archives you can list with `tar`. Look for four things. The **user**: an empty `User` means root. **Secrets in the environment**: names such as `TOKEN`, `PASSWORD`, `API_KEY`. **Secret files**: `.env`, private keys, certificates inside layers. Deleting a file in a later layer does not remove it from the earlier one. And the **base image**: old or unpinned.

```bash
docker image inspect app:1.0 | jq '.[0].Config | {User, Env}'
docker history --no-trunc app:1.0
docker save app:1.0 -o app.tar && tar -tf app.tar
```

[[lab-task:1]]

## A hardened Dockerfile

Pin the base image by digest (`FROM name@sha256:...`) so the build cannot silently change, and take the digest from an approved list. Create an unprivileged user and switch to it with a **numeric** `USER` so orchestrators can verify it. Use `COPY` rather than `ADD`. Add a `HEALTHCHECK`. Never put secrets in `ENV` or `ARG`: both end up in the image history; pass them at run time (day 28). Keep secret-bearing files out of the context with `.dockerignore` (day 24).

```dockerfile
FROM localhost:5000/base/python@sha256:<approved digest>
RUN adduser -D -H -u 10001 app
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
