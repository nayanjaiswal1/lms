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
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 65
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-30
    mkdir -p "$D/build/app_src" "$D/build/config" "$D/stack" "$D/release"
    for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
    # three versions of svc in the lab registry; latest was never moved and is stale
    if ! curl -sf http://localhost:5000/v2/svc/tags/list | grep -q '"2.10.0"'; then
      B=$(mktemp -d)
      for V in 2.9.0 2.10.0; do
        printf 'FROM busybox:1.36\nRUN echo "svc v%s" > /version\nCMD ["sh", "-c", "cat /version; sleep 600"]\n' "$V" > "$B/Dockerfile"
        docker build -q -t "localhost:5000/svc:$V" "$B" >/dev/null
      done
      rm -rf "$B"
      docker tag localhost:5000/svc:2.10.0 localhost:5000/svc:2.10
      docker tag localhost:5000/svc:2.9.0 localhost:5000/svc:latest
      docker push -q -a localhost:5000/svc >/dev/null
      # drop the local copies so that compose has to pull from the registry
      docker image rm localhost:5000/svc:2.9.0 localhost:5000/svc:2.10.0 localhost:5000/svc:2.10 localhost:5000/svc:latest >/dev/null
    fi
    if [ ! -e "$D/.seeded" ]; then
      printf 'release=r%s\n' "$(openssl rand -hex 3)" > "$D/build/config/app.conf"
      cat > "$D/build/app_src/main.py" <<'EOT'
    from http.server import BaseHTTPRequestHandler, HTTPServer

    CONF = open("/app/app.conf").read().strip()


    class H(BaseHTTPRequestHandler):
        def do_GET(self):
            body = ("service " + CONF).encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)


    HTTPServer(("", 8080), H).serve_forever()
    EOT
      cat > "$D/build/Dockerfile" <<'EOT'
    FROM python:3.12-alpine as base
    WORKDIR app
    COPY conf/app.conf /app
    RUN python -m py_compile main.py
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
        image: python:3.12-alpine
        command: ["python", "-m", "http.server", "5000"]
        ports: ["8080:5000"]
        networks: [backnet]
        depends_on:
          db:
            condition: service_healthy
      db:
        image: busybox:1.36
        command: ["sh", "-c", "sleep 600"]
        environment:
          DB_PASS: ${DB_PASS}
        volumes:
          - data:/var/lib/db
    EOT
      cat > "$D/release/compose.yaml" <<EOT
    services:
      web:
        image: localhost:5000/svc:2.10.1
      worker:
        image: localhost:5000/svc@sha256:$(printf 'not-the-right-image' | sha256sum | cut -d' ' -f1)
    EOT
      cat > "$D/README.txt" <<'EOT'
    build/    : a Dockerfile that does not build. Run docker build and read the error, then fix it.
    stack/    : a compose file that fails. Fix errors one at a time with: docker compose config, then docker compose up -d
    release/  : image references that do not resolve. The registry is localhost:5000 (curl localhost:5000/v2/svc/tags/list).
    EOT
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: dockerfile
    title: Repair a Dockerfile that cannot build
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-30/build/Dockerfile` has several defects. Try `docker build -t svc-app .` in that folder and read what the builder says, then fix the Dockerfile in place: the folder next to it is the build context, so check each `COPY` source against it.

      After the fix every `COPY` source must exist, `app.conf` must be in the image at `/app/app.conf` and `main.py` in `/app` before anything runs them, the working directory must be absolute, the port must be valid (the app listens on 8080), and the command must be in exec form and start `main.py`. `hadolint` must pass at warning level, and a container from your image must answer on port 8080 with the content of `app.conf`.
    verification_script: |
      D=/home/labuser/work/day-30/build; F=$D/Dockerfile
      out=$(hadolint --no-color --failure-threshold warning "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      P=d30b$$; T=$(mktemp -d)
      cleanup() { docker rm -f "$P" >/dev/null 2>&1; docker rmi -f "$P:t" >/dev/null 2>&1; rm -rf "$T"; }
      trap cleanup EXIT
      # build from a copy whose app.conf has a value the student never saw
      cp -a "$D" "$T/ctx"
      fresh=fresh-$RANDOM-$RANDOM
      printf 'release=%s\n' "$fresh" > "$T/ctx/config/app.conf"
      docker build -q -t "$P:t" "$T/ctx" >"$T/build.log" 2>&1 || { echo "docker build fails:"; tail -4 "$T/build.log"; exit 1; }
      ins=$(docker image inspect "$P:t" | jq '.[0].Config')
      jq -e '(.ExposedPorts // {})|keys==["8080/tcp"]' <<<"$ins" >/dev/null || { echo "EXPOSE the port the app listens on: 8080"; exit 1; }
      jq -e '.Cmd[0]=="python"' <<<"$ins" >/dev/null || { echo "CMD must be in exec form (a JSON array) starting python, so the app receives signals"; exit 1; }
      jq -e '.WorkingDir=="/app"' <<<"$ins" >/dev/null || { echo "the working directory must be /app"; exit 1; }
      docker run -d --name "$P" -p 18030:8080 "$P:t" >/dev/null || { echo "the container does not start"; exit 1; }
      body=
      for i in $(seq 1 20); do body=$(curl -s -m 2 localhost:18030) && [ -n "$body" ] && break; sleep 0.5; done
      [ -n "$body" ] || { echo "nothing answers on port 8080: docker logs shows why"; docker logs "$P" 2>&1 | tail -3; exit 1; }
      case "$body" in *"release=$fresh"*) ;; *) echo "the app answered but app.conf is not the one from the build context at /app/app.conf (got: $body)"; exit 1;; esac
    hint_context: |
      Hint 1: `ls -R build` shows what the context holds. Compare every `COPY` source and every filename in the Dockerfile with it, letter by letter.
      Hint 2: A `RUN` can only use files that an earlier `COPY` put in the image: copy `main.py` before you compile it. Use an absolute `WORKDIR`.
      Hint 3: Walk through the file line by line and write down which files exist in the image after each instruction. The app reads `/app/app.conf`.
    explanation_context: |
      Most failed builds are one of: a path that does not exist in the context (typos, wrong directory, ignored by `.dockerignore`), a file used before it is copied, or a destination different from where the next step looks. The builder stops at the first one, so the loop is: build, read the error, fix, build again. Exec form also avoids a shell wrapper that swallows signals (day 22). The checker rebuilds your Dockerfile from a copy of the folder with a different `app.conf` and asks the running container for it, so only a Dockerfile that really copies the file to the right place passes.
    solution_script: |
      cat > /home/labuser/work/day-30/build/Dockerfile <<'EOT'
      FROM python:3.12-alpine AS base
      WORKDIR /app
      COPY config/app.conf .
      COPY app_src/ .
      RUN python -m py_compile main.py
      EXPOSE 8080
      CMD ["python", "main.py"]
      EOT
  - id_key: compose
    title: Repair a compose file that will not load
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      `/home/labuser/work/day-30/stack/compose.yaml` fails `docker compose config`. Fix it, one error at a time, keeping the three services and their images:

      - the file must load with the variable `DB_PASS` unset (give the database password a sensible local default)
      - every `depends_on` must name a real service, and a dependency with `service_healthy` needs a healthcheck
      - no two services may publish the same host port (`web` stays on 8080)
      - every volume and network that is used must be declared
      - restart policies must be valid

      When `docker compose config` is clean, `docker compose up -d` must start all three services (check with `docker compose ps`) and `curl localhost:8080` must answer.
    verification_script: |
      D=/home/labuser/work/day-30/stack
      cfg=$(cd "$D" && env -u DB_PASS docker compose config --format json 2>&1) || { echo "docker compose config still fails:"; echo "$cfg" | head -3; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'keep the three services web, api and db' '(.services|keys)==["api","db","web"]'
      chk 'images must stay as they are' '.services.web.image=="nginx:1.27-alpine" and .services.api.image=="python:3.12-alpine" and .services.db.image=="busybox:1.36"'
      chk 'two services publish the same host port: give every service its own' '[.services[].ports[]?.published]|(length==(unique|length))'
      chk 'web must still be reachable on host port 8080 and api on another published port' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
      chk 'api must still publish container port 5000' '.services.api.ports|map(select(.target==5000))|length==1'
      chk 'the database needs a password that does not break when DB_PASS is unset (use a default or a required-variable message, not an empty value)' '.services.db.environment.DB_PASS|length>0'
      chk 'db is waited for with service_healthy, so it needs a healthcheck' '.services.db.healthcheck.test|length>0'
      chk 'the named volume must be declared at the top level' '.volumes|has("data")'
      # run a copy on other host ports, so a stack the student already started cannot collide
      P=d30c$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker network rm >/dev/null 2>&1
        docker volume ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker volume rm >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$T/"
      printf 'services:\n  web:\n    ports: !override ["18031:80"]\n  api:\n    ports: !override ["18032:5000"]\n' > "$T/override.yaml"
      (cd "$T" && env -u DB_PASS timeout 80 docker compose -p "$P" -f compose.yaml -f override.yaml up -d --wait --wait-timeout 60 >"$T/up.log" 2>&1) || { echo "docker compose up -d fails or a service never became ready:"; tail -3 "$T/up.log"; exit 1; }
      for s in web api db; do
        [ -n "$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$s" --filter status=running)" ] || { echo "service $s is not running after docker compose up -d"; exit 1; }
      done
      curl -sf -m 3 localhost:18031 | grep -q nginx || { echo "web does not answer with the nginx page"; exit 1; }
      curl -sf -m 3 localhost:18032 >/dev/null || { echo "api does not answer on its published port"; exit 1; }
      [ -n "$(docker exec "$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=db")" printenv DB_PASS)" ] || { echo "the db container must receive a non-empty DB_PASS"; exit 1; }
    hint_context: |
      Hint 1: `docker compose config` reports the first error it finds; fix it and run it again, repeat until it prints the model. Then `docker compose up -d` finds what only the daemon can see.
      Hint 2: Typical messages: `depends on undefined service`, `refers to undefined volume`, `undefined network`, `invalid restart policy`. An undefined variable only warns, but an empty password is no password.
      Hint 3: A valid restart policy is one of `no`, `always`, `on-failure`, `unless-stopped`. A published host port can belong to only one service. A healthcheck for the stand-in database can be as simple as `test: ["CMD-SHELL", "true"]` here; a real one asks the service.
    explanation_context: |
      Compose validates the model before it touches any container, so `config` is the first tool to reach for. It stops at the first error, which is why the loop is: run, read the message, fix, repeat. Some mistakes validate but fail later (two services on one host port start fine until the second one tries to bind), so read the rendered ports and volumes too, and finish with a real `up`. The checker starts a copy of your project on other host ports and talks to it.
    solution_script: |
      cat > /home/labuser/work/day-30/stack/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports: ["8080:80"]
          depends_on: [api]
          restart: unless-stopped
        api:
          image: python:3.12-alpine
          command: ["python", "-m", "http.server", "5000"]
          ports: ["8081:5000"]
          networks: [backnet]
          depends_on:
            db:
              condition: service_healthy
        db:
          image: busybox:1.36
          command: ["sh", "-c", "sleep 600"]
          environment:
            DB_PASS: ${DB_PASS:-changeme-local-only}
          healthcheck:
            test: ["CMD-SHELL", "true"]
            interval: 2s
            timeout: 1s
            retries: 5
          volumes:
            - data:/var/lib/db
      volumes:
        data:
      networks:
        backnet:
      EOT
  - id_key: images
    title: Fix image references that do not resolve
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-30/release/compose.yaml` references images in the local registry `localhost:5000/svc`, and neither reference resolves (try `docker compose pull`). Find out which tags and digests really exist and fix the file:

      - `web` must use the **newest released version tag** of `svc` (the highest `x.y.z`; `latest` is not a release marker and may be stale)
      - `worker` must be pinned by **digest** to exactly the same image as `web`
    verification_script: |
      D=/home/labuser/work/day-30/release
      R=localhost:5000/svc
      [ -s "$D/compose.yaml" ] || { echo "compose.yaml is missing"; exit 1; }
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -3; exit 1; }
      newest=$(curl -sf http://localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
      dg=$(curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' "http://localhost:5000/v2/svc/manifests/$newest" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
      web=$(jq -r '.services.web.image' <<<"$cfg"); worker=$(jq -r '.services.worker.image' <<<"$cfg")
      [ "$web" = "$R:$newest" ] || { echo "web must run the newest released version tag (not latest, which can be stale): the registry knows the version tags, find the highest"; exit 1; }
      [ "$worker" = "$R@$dg" ] || { echo "worker must be pinned by digest to the same image as web ($newest); its digest does not match the registry"; exit 1; }
      # run it: both services must print the version they were built from
      P=d30i$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker network rm >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$T/"
      (cd "$T" && timeout 50 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails (a reference does not resolve?):"; tail -3 "$T/up.log"; exit 1; }
      sleep 1
      for s in web worker; do
        c=$(docker ps -aq --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$s")
        [ "$(docker logs "$c" 2>&1 | head -1)" = "svc v$newest" ] || { echo "service $s does not run svc v$newest"; exit 1; }
      done
    hint_context: |
      Hint 1: `curl -s localhost:5000/v2/svc/tags/list | jq` lists the tags that exist. Sort the version tags as versions, not as text (`sort -V`).
      Hint 2: The digest is in the `Docker-Content-Digest` header of `curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/svc/manifests/<tag>` (also printed as `Digest:` by `docker pull`).
      Hint 3: A tag such as 2.10 can alias an exact version; the exact `x.y.z` tag is the one to deploy.
    explanation_context: |
      "Manifest unknown" almost always means the reference names something the registry does not have: a typo, a tag that was never pushed, or a digest of a different image. The registry is the source of truth, so list it and ask it for digests rather than guessing. `latest` is whatever someone last tagged that way, which is why release files should name a version and pin the digest. The checker starts both services and reads the version each one prints, so a stale tag cannot pass.
    solution_script: |
      D=/home/labuser/work/day-30/release
      R=localhost:5000/svc
      newest=$(curl -sf http://localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | grep -E '^[0-9]+\.[0-9]+\.[0-9]+$' | sort -V | tail -1)
      dg=$(curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' "http://localhost:5000/v2/svc/manifests/$newest" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
      printf 'services:\n  web:\n    image: %s:%s\n  worker:\n    image: %s@%s\n' $R $newest $R "$dg" > $D/compose.yaml
---

This lab has a real Docker daemon, so troubleshooting works the way it does at work: the builder and the compose engine tell you what is wrong, one problem at a time, and the registry answers when you ask what it holds. Use this lesson as a checklist for the first thing to look at when something does not start.

## The Dockerfile that does not build

When a build fails, work through the instructions in order and track the filesystem. For each `COPY`: does the source exist inside the build context, and is it excluded by `.dockerignore`? Where does it land (the destination is relative to the current `WORKDIR`)? For each `RUN`: are the files it reads already in the image at that line? For `CMD`/`ENTRYPOINT`: is the file it starts in the image, at the path you think? Common culprits are typos, a wrong directory, using a file before copying it, a relative `WORKDIR`, and a port or flag that is simply invalid. `docker build` names the failing step; `docker run --rm -it <image> sh` on the last good layer lets you look around.

```dockerfile
FROM python:3.12-alpine AS base
WORKDIR /app
COPY config/app.conf .
COPY app_src/ .
RUN python -m py_compile main.py
CMD ["python", "main.py"]
```

[[lab-task:1]]

## The compose file that does not load

`docker compose config` is the first step: it validates the model without starting anything and reports the first problem. Fix it and run it again. The usual list: a `depends_on` that names a service that does not exist, a volume or network that is used but not declared at the top level, an invalid `restart` value, a required variable that is not set, and two services publishing the same host port. A `service_healthy` dependency needs a healthcheck on the dependency, or startup waits forever. When `config` is clean, `docker compose up -d`, `docker compose ps` and `docker compose logs <service>` show what only the daemon can tell you.

```bash
docker compose config            # validate and render
docker compose config --services # which services would run
docker compose up -d && docker compose ps
```

[[lab-task:2]]

## Image references that do not resolve

"manifest unknown" or "not found" means the registry has no such tag or digest. Ask the registry what exists: its HTTP API lists tags, and the `Docker-Content-Digest` header of a manifest request resolves a tag to its digest. Compare version tags as versions (`2.10.0` is newer than `2.9.0`; `sort -V` does this), and remember that `latest` is only a label that someone moved. To deploy exactly what you tested, name a version and pin the digest.

```bash
curl -s localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | sort -V
curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/svc/manifests/2.10.0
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
