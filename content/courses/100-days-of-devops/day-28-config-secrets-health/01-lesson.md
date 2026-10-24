---
kind: lesson
id_key: 100-days/day-28/lesson
course: 100-days-of-devops
section: day-28-config-secrets-health
section_title: "Day 28: Config, secrets and healthchecks"
section_position: 33
title: "Day 28: Configuration from the environment, secrets in files, health before traffic"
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
    D=/home/labuser/work/day-28
    mkdir -p "$D/env" "$D/secrets" "$D/health" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      head -c 12 /dev/urandom | base64 | tr -d '/+=' > "$D/secrets/db_password.txt"
      cp "$D/secrets/db_password.txt" "$D/.orig/pw"
      # alpine stands in for a database image (the lab has no internet to pull postgres)
      cat > "$D/secrets/compose.yaml" <<'EOT'
    services:
      db:
        image: alpine:3.20
        command: ['sh', '-c', 'test -r "$$POSTGRES_PASSWORD_FILE" && echo password file found || echo no password file; sleep 600']
        environment:
          POSTGRES_PASSWORD: PLACEHOLDER
    EOT
      sed -i "s/PLACEHOLDER/$(cat "$D/secrets/db_password.txt")/" "$D/secrets/compose.yaml"
      # db needs about 7 seconds, then creates /shared/ready; app records what it saw at its own start
      cat > "$D/health/compose.yaml" <<'EOT'
    services:
      db:
        image: alpine:3.20
        command: ['sh', '-c', 'rm -f /shared/ready; sleep 7; touch /shared/ready; sleep 600']
        volumes:
          - shared:/shared
      app:
        image: alpine:3.20
        command: ['sh', '-c', 'if [ -f /shared/ready ]; then echo db-was-ready; else echo db-not-ready; fi > /shared/app-saw; sleep 600']
        volumes:
          - shared:/shared
        depends_on:
          - db
    volumes:
      shared:
    EOT
      echo "Real Docker daemon here: docker compose up -d, ps, exec, logs and inspect all work. No internet: only alpine:3.20, busybox:1.36, nginx:1.27-alpine and python:3.12-alpine exist." > "$D/README.txt"
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: env-file
    title: Parameterise a compose file with .env and required variables
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      In `/home/labuser/work/day-28/env` write two files:

      `compose.yaml` with one service `web`: image `nginx:` followed by the variable `NGINX_TAG`, which is **required** (if it is missing, `docker compose config` must stop with an error that names `NGINX_TAG`), and an environment entry `DB_HOST` that defaults to `db` but can be overridden from the shell.

      `.env` that sets `NGINX_TAG=1.27-alpine`.

      Then start it (`docker compose up -d`) and look at what the container really received: `DB_HOST=cache docker compose up -d` followed by `docker compose exec web printenv DB_HOST`.
    verification_script: |
      D=/home/labuser/work/day-28/env
      [ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-28/env/compose.yaml"; exit 1; }
      [ -s "$D/.env" ] || { echo "create /home/labuser/work/day-28/env/.env with NGINX_TAG"; exit 1; }
      P=d28e$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network rm "${P}_default" >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$D/.env" "$T/"
      cfg=$(cd "$T" && env -u NGINX_TAG -u DB_HOST docker compose config --format json 2>&1) || { echo "docker compose config fails with your .env:"; echo "$cfg" | head -3; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'service web: image must be nginx:<NGINX_TAG> with NGINX_TAG from .env, rendering as nginx:1.27-alpine' '.services.web.image=="nginx:1.27-alpine"'
      chk 'web environment DB_HOST must default to db' '.services.web.environment.DB_HOST=="db"'
      mkdir "$T/noenv"; cp "$D/compose.yaml" "$T/noenv/"
      err=$(cd "$T/noenv" && env -u NGINX_TAG docker compose config 2>&1) && { echo "without NGINX_TAG the file must fail loudly: use \${NGINX_TAG:?message} instead of a silent default"; exit 1; }
      echo "$err" | grep -q NGINX_TAG || { echo "the error must name the missing variable NGINX_TAG"; exit 1; }
      H=cache-$RANDOM
      (cd "$T" && env -u NGINX_TAG DB_HOST=$H timeout 40 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
      c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=web")
      [ -n "$c" ] || { echo "the web container is not running after docker compose up -d"; exit 1; }
      [ "$(docker inspect -f '{{.Config.Image}}' "$c")" = "nginx:1.27-alpine" ] || { echo "the container must run nginx:1.27-alpine (tag from .env)"; exit 1; }
      [ "$(docker exec "$c" printenv DB_HOST)" = "$H" ] || { echo "DB_HOST given in the shell must reach the container (the file only supplies a default)"; exit 1; }
    hint_context: |
      Hint 1: Compose substitutes `${VAR}` from the shell environment first and then from a `.env` file next to the compose file.
      Hint 2: `${VAR:-default}` supplies a default when the variable is unset or empty; `${VAR:?message}` makes it an error with your message.
      Hint 3: image: nginx:${NGINX_TAG:?set NGINX_TAG in .env} and DB_HOST: ${DB_HOST:-db}; test without the .env by running `docker compose config` in an empty copy of the folder.
    explanation_context: |
      Compose files are templates. Required variables turn a silent misconfiguration (`nginx:` with an empty tag, or a default `latest`) into an immediate error that tells you what to set. Defaults keep optional settings out of every environment. Precedence is: shell environment, then `.env`, then the default in the file. The checker proves it on a real container: it starts a copy of your project with a DB_HOST you never saw and reads the variable from inside the container.
    solution_script: |
      D=/home/labuser/work/day-28/env
      cat > $D/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:${NGINX_TAG:?set NGINX_TAG in .env}
          environment:
            DB_HOST: ${DB_HOST:-db}
      EOT
      echo "NGINX_TAG=1.27-alpine" > $D/.env
  - id_key: secrets
    title: Move a password out of the environment into a secret file
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-28/secrets/compose.yaml` puts the database password straight into `POSTGRES_PASSWORD` (the service is a stand-in: an alpine container that reports whether it can read `$POSTGRES_PASSWORD_FILE`). Fix it:

      - remove `POSTGRES_PASSWORD`; the container reads its password from the file named by `POSTGRES_PASSWORD_FILE=/run/secrets/db_password`
      - declare a top-level secret `db_password` whose source is the existing file `./db_password.txt`
      - give the secret to the `db` service

      The password must not appear anywhere in the file, in the rendered `docker compose config` output or in `docker inspect` of the container, and `db_password.txt` must stay unchanged. Check it with `docker compose up -d`, `docker compose logs db` and `docker compose exec db cat /run/secrets/db_password`.
    verification_script: |
      D=/home/labuser/work/day-28/secrets
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      pw=$(cat /home/labuser/work/day-28/.orig/pw)
      case "$cfg" in *"$pw"*) echo "the password is still written in clear text in the rendered configuration (environment?): move it to a secret file"; exit 1;; esac
      grep -q "$pw" "$D/compose.yaml" && { echo "compose.yaml still contains the password"; exit 1; }
      chk 'db must not define POSTGRES_PASSWORD at all' '(.services.db.environment // {})|has("POSTGRES_PASSWORD")|not'
      chk 'db must read the password from POSTGRES_PASSWORD_FILE=/run/secrets/db_password' '.services.db.environment.POSTGRES_PASSWORD_FILE=="/run/secrets/db_password"'
      chk 'declare a top-level secret db_password backed by the file ./db_password.txt' '.secrets.db_password.file|endswith("/secrets/db_password.txt")'
      chk 'grant the secret to the db service (secrets: [db_password])' '.services.db.secrets|map(.source)|index("db_password")!=null'
      [ -s "$D/db_password.txt" ] || { echo "db_password.txt must keep its content"; exit 1; }
      [ "$(cat $D/db_password.txt)" = "$pw" ] || { echo "db_password.txt must not change"; exit 1; }
      # runtime: a copy of the project with a password the student never saw
      P=d28s$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network rm "${P}_default" >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$T/"
      fresh=fresh-$RANDOM-$RANDOM-$RANDOM
      printf %s "$fresh" > "$T/db_password.txt"
      (cd "$T" && timeout 40 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails:"; tail -3 "$T/up.log"; exit 1; }
      c=$(docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=db")
      [ -n "$c" ] || { echo "the db container is not running after docker compose up -d"; exit 1; }
      [ "$(docker exec "$c" cat /run/secrets/db_password 2>/dev/null)" = "$fresh" ] || { echo "the secret file must be mounted at /run/secrets/db_password inside db and contain the password from ./db_password.txt"; exit 1; }
      env=$(docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$c")
      case "$env" in *"$fresh"*|*"$pw"*) echo "the password is visible in docker inspect (container environment)"; exit 1;; esac
      grep -qx 'POSTGRES_PASSWORD_FILE=/run/secrets/db_password' <<<"$env" || { echo "the container must have POSTGRES_PASSWORD_FILE=/run/secrets/db_password"; exit 1; }
    hint_context: |
      Hint 1: A file secret is mounted read-only at `/run/secrets/<name>` inside the container.
      Hint 2: Official images such as postgres accept `*_FILE` variables that point at a secret file.
      Hint 3: secrets: db_password: file: ./db_password.txt at the top; `secrets: [db_password]` in the service; `POSTGRES_PASSWORD_FILE: /run/secrets/db_password`.
    explanation_context: |
      Environment variables leak: they appear in `docker inspect`, in `config` output, in crash dumps and are inherited by child processes. A file secret is only mounted where it is granted, with file permissions, and the compose file only holds its path. Never commit the secret file itself; keep it out of the repository with `.gitignore` and `.dockerignore` (day 24). The checker starts your file with a different password and reads it back from inside the container.
    solution_script: |
      cat > /home/labuser/work/day-28/secrets/compose.yaml <<'EOT'
      services:
        db:
          image: alpine:3.20
          command: ['sh', '-c', 'test -r "$$POSTGRES_PASSWORD_FILE" && echo password file found || echo no password file; sleep 600']
          environment:
            POSTGRES_PASSWORD_FILE: /run/secrets/db_password
          secrets:
            - db_password
      secrets:
        db_password:
          file: ./db_password.txt
      EOT
  - id_key: healthcheck
    title: Make the app wait until the database is healthy
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      `/home/labuser/work/day-28/health/compose.yaml` starts `app` as soon as `db` has started. The stand-in database needs about 7 seconds and then creates `/shared/ready`; `app` writes into `/shared/app-saw` whether it found that file when it started. Add a real healthcheck to `db` and make `app` wait for it:

      - `db` health test: `CMD-SHELL` that succeeds only when `/shared/ready` exists
      - `interval` between 1s and 10s, `timeout` shorter than the interval, at least 3 `retries`, and a `start_period`
      - `app` depends on `db` with `condition: service_healthy`

      Run `docker compose up -d`, then `docker compose ps` and `docker compose exec app cat /shared/app-saw`; it must say `db-was-ready` (a stale `ready` file from an earlier run is removed whenever db starts).
    verification_script: |
      D=/home/labuser/work/day-28/health
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      python3 - "$cfg" <<'PY' || exit 1
      import json, re, sys
      c = json.loads(sys.argv[1])["services"]
      def fail(m): print(m); sys.exit(1)
      def secs(s):
          if isinstance(s, (int, float)): return s / 1e9
          t = 0
          for n, u in re.findall(r"(\d+)(h|ms|m|s)", s): t += int(n) * {"h": 3600, "m": 60, "s": 1, "ms": 0.001}[u]
          return t
      h = c["db"].get("healthcheck") or fail("db needs a healthcheck")
      t = h.get("test") or fail("healthcheck needs a test")
      if t[0] not in ("CMD", "CMD-SHELL"): fail("test: use CMD or CMD-SHELL")
      if int(h.get("retries", 0)) < 3: fail("retries: at least 3, so one slow answer does not mark the container unhealthy")
      if not h.get("start_period"): fail("start_period: give the database time to initialise before failures count")
      if not h.get("interval") or not h.get("timeout"): fail("set both interval and timeout")
      if secs(h["timeout"]) >= secs(h["interval"]): fail("timeout must be shorter than interval")
      if not 1 <= secs(h["interval"]) <= 10: fail("interval: check every 1 to 10 seconds in this lab")
      d = c["app"].get("depends_on") or {}
      if (d.get("db") or {}).get("condition") != "service_healthy": fail("app must wait for the database to be healthy: depends_on: db: condition: service_healthy")
      PY
      P=d28h$$; T=$(mktemp -d)
      cleanup() {
        docker ps -aq --filter "label=com.docker.compose.project=$P" | xargs -r docker rm -f >/dev/null 2>&1
        docker network rm "${P}_default" >/dev/null 2>&1
        docker volume ls -q --filter "label=com.docker.compose.project=$P" | xargs -r docker volume rm >/dev/null 2>&1
        rm -rf "$T"
      }
      trap cleanup EXIT
      cp "$D/compose.yaml" "$T/"
      (cd "$T" && timeout 60 docker compose -p "$P" up -d >"$T/up.log" 2>&1) || { echo "docker compose up fails or db never turns healthy:"; tail -3 "$T/up.log"; exit 1; }
      cid() { docker ps -q --filter "label=com.docker.compose.project=$P" --filter "label=com.docker.compose.service=$1"; }
      db=$(cid db); app=$(cid app)
      [ -n "$db" ] && [ -n "$app" ] || { echo "both db and app must be running after docker compose up -d"; exit 1; }
      [ "$(docker inspect -f '{{.State.Health.Status}}' "$db")" = healthy ] || { echo "db must report healthy"; exit 1; }
      saw=
      for i in 1 2 3 4 5 6; do saw=$(docker exec "$app" cat /shared/app-saw 2>/dev/null) && [ -n "$saw" ] && break; sleep 0.5; done
      [ "$saw" = db-was-ready ] || { echo "app started before the database was ready: the health test must succeed only once /shared/ready exists (a test such as true is healthy at once)"; exit 1; }
    hint_context: |
      Hint 1: `depends_on` as a list only waits for the container to start; the long form can wait for `service_healthy`.
      Hint 2: The probe must ask the service itself: `test -f /shared/ready` exits 0 only when the database says it is ready.
      Hint 3: healthcheck: test, interval, timeout, retries, start_period; depends_on: db: condition: service_healthy
    explanation_context: |
      A running process is not a ready service. A healthcheck lets the engine ask the service itself, and `service_healthy` turns that into start ordering. `start_period` gives slow initialisation a grace window in which failures do not count; `retries` avoids flapping on a single slow answer. The same probe later feeds restart decisions and load balancers. A probe that always succeeds (`true`) is worse than none: it reports healthy while the service is still starting, and the checker catches it because app starts too early.
    solution_script: |
      cat > /home/labuser/work/day-28/health/compose.yaml <<'EOT'
      services:
        db:
          image: alpine:3.20
          command: ['sh', '-c', 'rm -f /shared/ready; sleep 7; touch /shared/ready; sleep 600']
          volumes:
            - shared:/shared
          healthcheck:
            test: ["CMD-SHELL", "test -f /shared/ready"]
            interval: 2s
            timeout: 1s
            retries: 5
            start_period: 10s
        app:
          image: alpine:3.20
          command: ['sh', '-c', 'if [ -f /shared/ready ]; then echo db-was-ready; else echo db-not-ready; fi > /shared/app-saw; sleep 600']
          volumes:
            - shared:/shared
          depends_on:
            db:
              condition: service_healthy
      volumes:
        shared:
      EOT
---

This lab has a real Docker daemon, so everything below runs. The images are already on the machine and there is no internet, so a plain alpine container stands in wherever a lesson would normally use a database image. `docker compose config` shows what Compose understood; `up`, `exec`, `logs` and `inspect` show what actually happened, and the checks look at both.

## Configuration from the environment

Do not bake settings into files per environment. Write `${VARIABLE}` in `compose.yaml` and supply values from the shell or from a `.env` file next to the compose file. The shell wins over `.env`, and `.env` wins over the default written in the file. Two forms matter: `${VAR:-default}` uses a default when the variable is unset or empty, and `${VAR:?message}` stops with an error, so a missing required setting is noticed at once rather than at 3 am.

```yaml
services:
  web:
    image: nginx:${NGINX_TAG:?set NGINX_TAG in .env}
    environment:
      DB_HOST: ${DB_HOST:-db}
```

[[lab-task:1]]

## Secrets are files, not variables

Passwords in `environment:` are visible in `docker inspect`, in `docker compose config` and in logs. A **secret** is delivered as a read-only file under `/run/secrets/`. In Compose you declare it at the top level (from a file or an environment variable on the host), grant it to the services that need it, and point the application at the file. Official database images read `*_FILE` variables for exactly this. Keep the secret file itself out of version control and out of the build context.

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    secrets: [db_password]
secrets:
  db_password:
    file: ./db_password.txt
```

[[lab-task:2]]

## Healthchecks and ordering

A container being up does not mean the service inside accepts requests. A **healthcheck** is a command run periodically inside the container; its exit code (0 healthy, 1 unhealthy) sets the health state, which `docker ps` and `docker inspect` show. `interval` is the time between checks, `timeout` how long one may take, `retries` how many consecutive failures make it unhealthy, and `start_period` a grace period at startup during which failures are not counted. With `depends_on` in long form and `condition: service_healthy`, Compose starts a dependent service only when the dependency is healthy, instead of just started.

```yaml
  db:
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 3s
      retries: 5
      start_period: 15s
  app:
    depends_on:
      db:
        condition: service_healthy
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d28-q1",
      "type": "mcq",
      "prompt": "`image: nginx:${NGINX_TAG:-latest}` is used in production and nobody set NGINX_TAG. What happens, and what is better?",
      "options": [
        {
          "id": "a",
          "text": "It silently deploys latest; use ${NGINX_TAG:?message} so a missing tag is an error"
        },
        {
          "id": "b",
          "text": "Compose refuses to start"
        },
        {
          "id": "c",
          "text": "It uses the tag of the previous deployment"
        },
        {
          "id": "d",
          "text": "It pulls the oldest image"
        }
      ],
      "correct": "a",
      "explanation": ":- is a default; :? is a requirement. For settings that must be chosen, fail loudly."
    },
    {
      "id": "d28-q2",
      "type": "mcq",
      "prompt": "Why is a password in a secret file better than in an environment variable?",
      "options": [
        {
          "id": "a",
          "text": "It is mounted only into the services that are granted it and does not show up in inspect, config output or child process environments"
        },
        {
          "id": "b",
          "text": "Files are encrypted by Docker"
        },
        {
          "id": "c",
          "text": "Environment variables are limited to 8 characters"
        },
        {
          "id": "d",
          "text": "It makes the container faster"
        }
      ],
      "correct": "a",
      "explanation": "A file secret limits who can see it. It is not encryption by itself, so keep the file out of git and images."
    }
  ]
}
```
