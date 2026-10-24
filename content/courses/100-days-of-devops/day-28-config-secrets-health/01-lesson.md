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
  environment: mindforge/lab-docker-static:1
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
      cat > "$D/secrets/compose.yaml" <<'EOT'
    services:
      db:
        image: postgres:16-alpine
        environment:
          POSTGRES_PASSWORD: PLACEHOLDER
    EOT
      sed -i "s/PLACEHOLDER/$(cat "$D/secrets/db_password.txt")/" "$D/secrets/compose.yaml"
      cat > "$D/health/compose.yaml" <<'EOT'
    services:
      db:
        image: postgres:16-alpine
        environment:
          POSTGRES_PASSWORD_FILE: /run/secrets/pw
      app:
        image: registry.local/app:2.3
        depends_on:
          - db
    EOT
      echo "No Docker daemon here: docker compose config interpolates variables and validates files." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: env-file
    title: Parameterise a compose file with .env and required variables
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-28/env` write two files:

      `compose.yaml` with one service `web`: image `nginx:` followed by the variable `NGINX_TAG`, which is **required** (if it is missing, `docker compose config` must stop with an error that names `NGINX_TAG`), and an environment entry `DB_HOST` that defaults to `db` but can be overridden from the shell.

      `.env` that sets `NGINX_TAG=1.27-alpine`.
    verification_script: |
      D=/home/labuser/work/day-28/env
      [ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-28/env/compose.yaml"; exit 1; }
      [ -s "$D/.env" ] || { echo "create /home/labuser/work/day-28/env/.env with NGINX_TAG"; exit 1; }
      cfg=$(cd "$D" && env -u NGINX_TAG -u DB_HOST docker compose config --format json 2>&1) || { echo "docker compose config fails with your .env:"; echo "$cfg" | head -3; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'service web: image must be nginx:<NGINX_TAG> with NGINX_TAG from .env, rendering as nginx:1.27-alpine' '.services.web.image=="nginx:1.27-alpine"'
      chk 'web environment DB_HOST must default to db' '.services.web.environment.DB_HOST=="db"'
      T=$(mktemp -d); cp "$D/compose.yaml" "$T/"
      err=$(cd "$T" && env -u NGINX_TAG docker compose config 2>&1) && { echo "without NGINX_TAG the file must fail loudly: use \${NGINX_TAG:?message} instead of a silent default"; exit 1; }
      echo "$err" | grep -q NGINX_TAG || { echo "the error must name the missing variable NGINX_TAG"; exit 1; }
      cfg=$(cd "$D" && env -u NGINX_TAG DB_HOST=db.internal docker compose config --format json 2>&1)
      chk 'DB_HOST from the shell environment must override the default' '.services.web.environment.DB_HOST=="db.internal"'
    hint_context: |
      Hint 1: Compose substitutes `${VAR}` from the shell environment first and then from a `.env` file next to the compose file.
      Hint 2: `${VAR:-default}` supplies a default when the variable is unset or empty; `${VAR:?message}` makes it an error with your message.
      Hint 3: image: nginx:${NGINX_TAG:?set NGINX_TAG in .env} and DB_HOST: ${DB_HOST:-db}; test without the .env by running `docker compose config` in an empty copy of the folder.
    explanation_context: |
      Compose files are templates. Required variables turn a silent misconfiguration (`nginx:` with an empty tag, or a default `latest`) into an immediate error that tells you what to set. Defaults keep optional settings out of every environment. Precedence is: shell environment, then `.env`, then the default in the file.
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
    description: |
      `/home/labuser/work/day-28/secrets/compose.yaml` puts the database password straight into `POSTGRES_PASSWORD`. Fix it:

      - remove `POSTGRES_PASSWORD`; the container reads its password from the file named by `POSTGRES_PASSWORD_FILE=/run/secrets/db_password`
      - declare a top-level secret `db_password` whose source is the existing file `./db_password.txt`
      - give the secret to the `db` service

      The password must not appear anywhere in the file or in the rendered `docker compose config` output, and `db_password.txt` must stay unchanged.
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
    hint_context: |
      Hint 1: A file secret is mounted read-only at `/run/secrets/<name>` inside the container.
      Hint 2: Official images such as postgres accept `*_FILE` variables that point at a secret file.
      Hint 3: secrets: db_password: file: ./db_password.txt at the top; `secrets: [db_password]` in the service; `POSTGRES_PASSWORD_FILE: /run/secrets/db_password`.
    explanation_context: |
      Environment variables leak: they appear in `docker inspect`, in `config` output, in crash dumps and are inherited by child processes. A file secret is only mounted where it is granted, with file permissions, and the compose file only holds its path. Never commit the secret file itself; keep it out of the repository with `.gitignore` and `.dockerignore` (day 24).
    solution_script: |
      cat > /home/labuser/work/day-28/secrets/compose.yaml <<'EOT'
      services:
        db:
          image: postgres:16-alpine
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
    description: |
      `/home/labuser/work/day-28/health/compose.yaml` starts `app` as soon as `db` has started, before Postgres accepts connections. Add a healthcheck to `db` and make `app` wait for it:

      - `db` health test: `CMD-SHELL` with `pg_isready`
      - `interval` between 5s and 30s, `timeout` shorter than the interval, at least 3 `retries`, and a `start_period`
      - `app` depends on `db` with `condition: service_healthy`
    verification_script: |
      D=/home/labuser/work/day-28/health
      cfg=$(cd "$D" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      python3 - "$cfg" <<'PY'
      import json, re, sys
      c = json.loads(sys.argv[1])["services"]
      def fail(m): print(m); sys.exit(1)
      def secs(s):
          if isinstance(s, (int, float)): return s / 1e9
          t = 0
          for n, u in re.findall(r"(\d+)(h|m|s|ms)", s): t += int(n) * {"h": 3600, "m": 60, "s": 1, "ms": 0.001}[u]
          return t
      h = c["db"].get("healthcheck") or fail("db needs a healthcheck")
      t = h.get("test") or fail("healthcheck needs a test")
      if t[0] not in ("CMD", "CMD-SHELL") or "pg_isready" not in " ".join(t): fail("test: use CMD-SHELL with pg_isready to ask Postgres itself")
      if int(h.get("retries", 0)) < 3: fail("retries: at least 3, so one slow answer does not mark the container unhealthy")
      if not h.get("start_period"): fail("start_period: give the database time to initialise before failures count")
      if not h.get("interval") or not h.get("timeout"): fail("set both interval and timeout")
      if secs(h["timeout"]) >= secs(h["interval"]): fail("timeout must be shorter than interval")
      if secs(h["interval"]) > 30: fail("interval over 30s makes startup slow: check every 5 to 30 seconds")
      d = c["app"].get("depends_on") or {}
      if (d.get("db") or {}).get("condition") != "service_healthy": fail("app must wait for the database to be healthy: depends_on: db: condition: service_healthy")
      if c["app"]["image"] != "registry.local/app:2.3": fail("keep the app image")
      PY
    hint_context: |
      Hint 1: `depends_on` as a list only waits for the container to start; the long form can wait for `service_healthy`.
      Hint 2: `pg_isready -U postgres` exits 0 when the server accepts connections.
      Hint 3: healthcheck: test, interval, timeout, retries, start_period; depends_on: db: condition: service_healthy
    explanation_context: |
      A running process is not a ready service. A healthcheck lets the engine ask the service itself, and `service_healthy` turns that into start ordering. `start_period` gives slow initialisation a grace window in which failures do not count; `retries` avoids flapping on a single slow answer. The same probe later feeds restart decisions and load balancers.
    solution_script: |
      cat > /home/labuser/work/day-28/health/compose.yaml <<'EOT'
      services:
        db:
          image: postgres:16-alpine
          environment:
            POSTGRES_PASSWORD_FILE: /run/secrets/pw
          healthcheck:
            test: ["CMD-SHELL", "pg_isready -U postgres"]
            interval: 10s
            timeout: 3s
            retries: 5
            start_period: 15s
        app:
          image: registry.local/app:2.3
          depends_on:
            db:
              condition: service_healthy
      EOT
---

There is no Docker daemon in this lab, so nothing runs. `docker compose config` still does the interesting part: it substitutes variables, reads `.env` files and validates the model, and the checks read the result.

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

A container being up does not mean the service inside accepts requests. A **healthcheck** is a command run periodically inside the container; its exit code (0 healthy, 1 unhealthy) sets the health state. `interval` is the time between checks, `timeout` how long one may take, `retries` how many consecutive failures make it unhealthy, and `start_period` a grace period at startup during which failures are not counted. With `depends_on` in long form and `condition: service_healthy`, Compose starts a dependent service only when the dependency is healthy, instead of just started.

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
