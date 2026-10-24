---
kind: lesson
id_key: 100-days/day-26/lesson
course: 100-days-of-devops
section: day-26-compose-services
section_title: "Day 26: Compose services"
section_position: 31
title: "Day 26: Describe a stack with Compose: services, profiles and overrides"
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
    D=/home/labuser/work/day-26
    mkdir -p "$D/stack/api" "$D/profiles" "$D/layers" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      printf 'print("api")\n' > "$D/stack/api/app.py"
      printf 'FROM python:3.12-slim\nWORKDIR /app\nCOPY app.py .\nCMD ["python", "app.py"]\n' > "$D/stack/api/Dockerfile"
      cat > "$D/profiles/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        ports:
          - "8080:80"
      db:
        image: postgres:16-alpine
        environment:
          POSTGRES_PASSWORD_FILE: /run/secrets/pw
    EOT
      cat > "$D/layers/compose.yaml" <<'EOT'
    services:
      web:
        image: registry.local/myapp:1.0
        ports:
          - "8080:80"
        environment:
          LOG_LEVEL: info
          FEATURE_X: "on"
    EOT
      sha256sum "$D/layers/compose.yaml" > "$D/.orig/layers.sha"
      echo "No Docker daemon here: docker compose config validates and renders files without one." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: stack
    title: Write a three-service stack
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-26/stack` there is an `api/` directory with a Dockerfile. Write `stack/compose.yaml` with three services:

      - `web`: `nginx` with a version tag, host port 8080 to container port 80, depends on `api`
      - `api`: built from `./api`, environment `APP_ENV=production`, depends on `cache`
      - `cache`: `redis` with a version tag

      Only `web` publishes a port. Every service has `restart: unless-stopped`.

      `docker compose config` must accept the file.
    verification_script: |
      D=/home/labuser/work/day-26
      [ -s "$D/stack/compose.yaml" ] || { echo "write /home/labuser/work/day-26/stack/compose.yaml"; exit 1; }
      cfg=$(cd "$D/stack" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'define exactly three services: web, api, cache' '(.services|keys)==["api","cache","web"]'
      chk 'web: image nginx with a version tag (not latest), for example nginx:1.27-alpine' '.services.web.image|test("^nginx:[0-9]")'
      chk 'cache: image redis with a version tag' '.services.cache.image|test("^redis:[0-9]")'
      chk 'web must publish host port 8080 to container port 80' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
      chk 'api must be built from the local ./api directory (build: ./api)' '.services.api.build.context|endswith("/stack/api")'
      chk 'web must depend on api' '.services.web.depends_on|has("api")'
      chk 'api must depend on cache' '.services.api.depends_on|has("cache")'
      chk 'the cache must not publish a port to the host: only web is public' '[.services.cache.ports,.services.api.ports]|map(.//[])|map(length)|add==0'
      chk 'every service needs restart: unless-stopped' '[.services[].restart]|all(.=="unless-stopped")'
      chk 'api needs APP_ENV=production in its environment' '.services.api.environment.APP_ENV=="production"'
    hint_context: |
      Hint 1: `docker compose config` (run in the folder) validates the file and prints the resolved result, which is what the checks read.
      Hint 2: `build: ./api` builds from a directory; `depends_on` can be a list of service names; `ports: ["8080:80"]` is host:container.
      Hint 3: services: web (image nginx:1.27-alpine, ports, depends_on [api], restart), api (build ./api, environment, depends_on [cache], restart), cache (image redis:7.4-alpine, restart)
    explanation_context: |
      A Compose file describes the whole application as data: which services exist, how they are built or pulled, which ports are public and which services need which. Publishing only the entry point keeps the cache and API reachable from other services but not from the host. `depends_on` orders startup; whether the dependency is ready is a separate question (day 28).
    solution_script: |
      cat > /home/labuser/work/day-26/stack/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports:
            - "8080:80"
          depends_on:
            - api
          restart: unless-stopped
        api:
          build: ./api
          environment:
            APP_ENV: production
          depends_on:
            - cache
          restart: unless-stopped
        cache:
          image: redis:7.4-alpine
          restart: unless-stopped
      EOT
  - id_key: profiles
    title: Add an optional debug service with a profile
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-26/profiles/compose.yaml` defines `web` and `db`. Add a third service `debug`: image `busybox` with a version tag, command `sleep 3600`, that exists **only** when you pass `--profile debug`.

      `docker compose config` must still list just `web` and `db`, while `docker compose --profile debug config` lists all three.
    verification_script: |
      D=/home/labuser/work/day-26
      cd "$D/profiles"
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'web and db must stay in the default set of services' '(.services|keys)==["db","web"]'
      cfg=$(docker compose --profile debug config --format json 2>&1) || { echo "docker compose --profile debug config fails"; exit 1; }
      chk 'add a service named debug that only exists with --profile debug' '(.services|keys)==["db","debug","web"]'
      chk 'debug must use a busybox image with a version tag' '.services.debug.image|test("^busybox:[0-9]")'
      chk 'debug must never restart on its own (restart: "no")' '(.services.debug.restart // "no")=="no"'
      chk 'debug must run a long sleep so you can attach: command sleep ...' '.services.debug.command|tostring|test("sleep")'
      chk 'web and db must keep their original images' '.services.web.image=="nginx:1.27-alpine" and .services.db.image=="postgres:16-alpine"'
    hint_context: |
      Hint 1: A service with a `profiles:` list is skipped unless one of its profiles is enabled.
      Hint 2: `docker compose config` shows the services that would start; add `--profile debug` and compare.
      Hint 3: debug: image: busybox:1.36 / profiles: ["debug"] / command: ["sleep", "3600"]
    explanation_context: |
      Profiles keep tools such as debug containers, seed jobs and admin UIs in the same file without starting them by default. A service without `profiles` always starts; a service with them starts only when one is enabled with `--profile` or `COMPOSE_PROFILES`.
    solution_script: |
      cat > /home/labuser/work/day-26/profiles/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports:
            - "8080:80"
        db:
          image: postgres:16-alpine
          environment:
            POSTGRES_PASSWORD_FILE: /run/secrets/pw
        debug:
          image: busybox:1.36
          profiles: ["debug"]
          command: ["sleep", "3600"]
      EOT
  - id_key: override
    title: Layer a production file over the base file
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-26/layers/compose.yaml` is the development file. Do not edit it. Write `layers/compose.prod.yaml` so that

      `docker compose -f compose.yaml -f compose.prod.yaml config` shows service `web` with:

      - image `registry.local/myapp:1.1`
      - published ports **only** `80:80` (the development `8080:80` must be gone)
      - `LOG_LEVEL=warn` while `FEATURE_X=on` from the base file is kept
      - `restart: always` and a memory limit of 256m (`deploy.resources.limits.memory`)
    verification_script: |
      D=/home/labuser/work/day-26
      cd "$D/layers"
      sha256sum -c "$D/.orig/layers.sha" >/dev/null 2>&1 || { echo "do not edit compose.yaml: put your changes in compose.prod.yaml"; exit 1; }
      [ -s compose.prod.yaml ] || { echo "write /home/labuser/work/day-26/layers/compose.prod.yaml"; exit 1; }
      cfg=$(docker compose -f compose.yaml -f compose.prod.yaml config --format json 2>&1) || { echo "docker compose -f compose.yaml -f compose.prod.yaml config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'web image must become registry.local/myapp:1.1' '.services.web.image=="registry.local/myapp:1.1"'
      chk 'ports must be exactly 80 to 80 (the dev mapping 8080:80 has to be replaced, not extended)' '.services.web.ports|length==1 and .[0].published=="80" and .[0].target==80'
      chk 'LOG_LEVEL must be warn' '.services.web.environment.LOG_LEVEL=="warn"'
      chk 'FEATURE_X from the base file must survive the merge' '.services.web.environment.FEATURE_X=="on"'
      chk 'web needs restart: always' '.services.web.restart=="always"'
      chk 'limit web memory to 256m: deploy.resources.limits.memory' '.services.web.deploy.resources.limits.memory|tostring|test("^(268435456|256M)$")'
    hint_context: |
      Hint 1: With several `-f` files, Compose merges them in order: single values are replaced, maps (like `environment`) are merged key by key, lists (like `ports`) are appended.
      Hint 2: To replace a list instead of extending it, tag it: `ports: !override` followed by the new list.
      Hint 3: Run the `config` command with both files after each edit and read the result.
    explanation_context: |
      Merging rules are the whole trick of layered Compose files. Scalars from the later file win, maps combine, and sequences append, which is why a naive override leaves the old host port in place. `!override` (and `!reset`) change that per key. The result is one base file and small environment-specific layers instead of copies that drift apart.
    solution_script: |
      cat > /home/labuser/work/day-26/layers/compose.prod.yaml <<'EOT'
      services:
        web:
          image: registry.local/myapp:1.1
          ports: !override
            - "80:80"
          environment:
            LOG_LEVEL: warn
          restart: always
          deploy:
            resources:
              limits:
                memory: 256m
      EOT
---

This lab has no Docker daemon, so nothing starts. `docker compose config` still reads, validates and renders a Compose file completely, and that rendered model is exactly what a daemon would act on, so the checks read it.

## Services, ports and dependencies

A Compose file (`compose.yaml`) lists **services**. A service is either pulled (`image:`) or built (`build:`), and may declare published ports (`host:container`), environment, restart policy and dependencies. Services on the same Compose network reach each other by service name; only `ports:` makes something reachable from the host, so publish the entry point and keep the rest private.

```yaml
services:
  web:
    image: nginx:1.27-alpine
    ports: ["8080:80"]
    depends_on: [api]
    restart: unless-stopped
  api:
    build: ./api
    environment:
      APP_ENV: production
```

`docker compose config` validates the file and prints the resolved model (`--format json` for scripts). Always pin an image tag; an untagged image means `latest`.

[[lab-task:1]]

## Profiles

Not every service should start every time. A service with `profiles: [debug]` is skipped unless that profile is activated with `docker compose --profile debug up` or `COMPOSE_PROFILES=debug`. Use profiles for debug shells, one-off jobs and optional tools in the same file as the stack.

```yaml
  debug:
    image: busybox:1.36
    profiles: ["debug"]
    command: ["sleep", "3600"]
```

[[lab-task:2]]

## Layering files

Give `-f` more than once and Compose merges the files in order. **Single values** (image, restart) are replaced by the later file. **Maps** (`environment`, `labels`) are merged key by key. **Lists** (`ports`, `volumes`) are appended, so a later file adds to the ports instead of replacing them. Mark a key `!override` to replace it entirely or `!reset` to drop it. A base file plus `compose.prod.yaml` avoids copying whole files per environment.

```yaml
services:
  web:
    image: registry.local/myapp:1.1
    ports: !override
      - "80:80"
```

```bash
docker compose -f compose.yaml -f compose.prod.yaml config
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d26-q1",
      "type": "mcq",
      "prompt": "The base file publishes 8080:80 and your override file also lists 80:80 for the same service. What does `config` show?",
      "options": [
        {
          "id": "a",
          "text": "Both ports: lists are appended unless the key is marked !override"
        },
        {
          "id": "b",
          "text": "Only 80:80, the later file always wins"
        },
        {
          "id": "c",
          "text": "An error about duplicate keys"
        },
        {
          "id": "d",
          "text": "Only 8080:80"
        }
      ],
      "correct": "a",
      "explanation": "Scalars are replaced, maps merge, lists append. Use !override to replace a list."
    },
    {
      "id": "d26-q2",
      "type": "mcq",
      "prompt": "Which services does a plain `docker compose up` start?",
      "options": [
        {
          "id": "a",
          "text": "All services that have no profiles, plus those whose profile was enabled"
        },
        {
          "id": "b",
          "text": "Every service in the file"
        },
        {
          "id": "c",
          "text": "Only services with depends_on"
        },
        {
          "id": "d",
          "text": "Only the first service"
        }
      ],
      "correct": "a",
      "explanation": "Profiled services stay off until their profile is activated."
    }
  ]
}
```
