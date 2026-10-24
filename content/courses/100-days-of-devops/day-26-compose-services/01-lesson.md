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
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-26
    mkdir -p "$D/stack/api" "$D/profiles" "$D/layers" "$D/.orig/myapp"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/stack/api/app.py" <<'EOT'
    import os, socket
    from http.server import BaseHTTPRequestHandler, HTTPServer


    def cache_reply():
        try:
            with socket.create_connection(("cache", 6379), timeout=2) as s:
                return s.recv(16).decode().strip()
        except OSError:
            return "down"


    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            body = f"env={os.environ.get('APP_ENV', 'unset')} cache={cache_reply()}\n".encode()
            self.send_response(200)
            self.send_header("Content-Length", str(len(body)))
            self.end_headers()
            self.wfile.write(body)

        def log_message(self, *args):
            pass


    HTTPServer(("", 5000), Handler).serve_forever()
    EOT
      printf 'FROM python:3.12-alpine\nWORKDIR /app\nCOPY app.py .\nCMD ["python", "app.py"]\n' > "$D/stack/api/Dockerfile"
      cat > "$D/profiles/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        ports:
          - "8080:80"
      worker:
        image: busybox:1.36
        command: ["sh", "-c", "echo worker up; sleep 3600"]
    EOT
      cat > "$D/layers/compose.yaml" <<'EOT'
    services:
      web:
        image: localhost:5000/myapp:1.0
        ports:
          - "8080:80"
        environment:
          LOG_LEVEL: info
          FEATURE_X: "on"
    EOT
      sha256sum "$D/layers/compose.yaml" > "$D/.orig/layers.sha"
      cat > "$D/.orig/myapp/Dockerfile" <<'EOT'
    FROM busybox:1.36
    ARG VERSION
    ENV VERSION=$VERSION
    CMD ["sh", "-c", "mkdir -p /www && echo \"version=$VERSION level=$LOG_LEVEL feature=$FEATURE_X\" > /www/index.html && exec httpd -f -p 80 -h /www"]
    EOT
      cat > "$D/README.txt" <<'EOT'
    stack/    write compose.yaml here (api/ has the app and its Dockerfile)
    profiles/ compose.yaml with web and worker
    layers/   compose.yaml is the development file; images localhost:5000/myapp:1.0 and :1.1 are in the lab registry
    Only alpine, busybox, nginx and python-alpine images exist locally (no internet).
    EOT
      touch "$D/.seeded"
    fi
    # the app image for the layering task: two versions in the lab registry on localhost:5000
    for i in $(seq 1 40); do curl -sf -m 1 http://localhost:5000/v2/ >/dev/null 2>&1 && break; sleep 0.5; done
    for v in 1.0 1.1; do
      docker build -q --build-arg VERSION=$v -t localhost:5000/myapp:$v "$D/.orig/myapp" >/dev/null 2>&1
      docker push -q localhost:5000/myapp:$v >/dev/null 2>&1
    done
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: stack
    title: Write a three-service stack
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      In `/home/labuser/work/day-26/stack` there is an `api/` directory with a small Python app and its Dockerfile. It answers `env=<APP_ENV> cache=<reply of the cache service>`. Write `stack/compose.yaml` with three services:

      - `web`: `nginx:1.27-alpine`, host port 8080 to container port 80, depends on `api`
      - `api`: built from `./api`, environment `APP_ENV=production`, depends on `cache`
      - `cache`: image `busybox:1.36` running `sh -c 'while true; do echo PONG | nc -l -p 6379; done'` (a stand-in for Redis, which is not available offline)

      Only `web` publishes a port. Every service has `restart: unless-stopped`.

      Start it with `docker compose up -d --build`, ask the API through the web container (`docker compose exec web wget -qO- http://api:5000/`) and look at `docker compose ps`. Run `docker compose down` when you are done.
    verification_script: |
      D=/home/labuser/work/day-26
      [ -s "$D/stack/compose.yaml" ] || { echo "write /home/labuser/work/day-26/stack/compose.yaml"; exit 1; }
      cd "$D/stack"
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'define exactly three services: web, api, cache' '(.services|keys)==["api","cache","web"]'
      chk 'web: image nginx with a version tag (not latest), for example nginx:1.27-alpine' '.services.web.image|test("^nginx:[0-9]")'
      chk 'cache: image busybox with a version tag' '.services.cache.image|test("^busybox:[0-9]")'
      chk 'web must publish host port 8080 to container port 80' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
      chk 'api must be built from the local ./api directory (build: ./api)' '.services.api.build.context|endswith("/stack/api")'
      chk 'web must depend on api' '.services.web.depends_on|has("api")'
      chk 'api must depend on cache' '.services.api.depends_on|has("cache")'
      chk 'the cache must not publish a port to the host: only web is public' '[.services.cache.ports,.services.api.ports]|map(.//[])|map(length)|add==0'
      chk 'every service needs restart: unless-stopped' '[.services[].restart]|all(.=="unless-stopped")'
      chk 'api needs APP_ENV=production in its environment' '.services.api.environment.APP_ENV=="production"'
      P=mf26-stack
      trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
      docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
      out=$(docker compose -p $P up -d --build 2>&1) || { echo "docker compose up fails:"; echo "$out" | tail -4; exit 1; }
      want="env=production cache=PONG"; got=""
      for i in $(seq 1 20); do
        got=$(docker compose -p $P exec -T web wget -qO- -T 3 http://api:5000/ 2>/dev/null) && [ "$got" = "$want" ] && break
        sleep 0.5
      done
      [ "$got" = "$want" ] || { echo "asking api from the web container returned '$got', expected '$want' (api env, network and the cache service must all work)"; exit 1; }
      [ "$(curl -s -o /dev/null -m 3 -w '%{http_code}' localhost:8080)" = 200 ] || { echo "web does not answer on localhost:8080"; exit 1; }
      id() { docker compose -p $P ps -q "$1"; }
      for s in web api cache; do
        [ "$(docker inspect "$(id $s)" --format '{{.HostConfig.RestartPolicy.Name}}')" = unless-stopped ] || { echo "$s does not run with restart unless-stopped"; exit 1; }
      done
      [ -z "$(docker port "$(id cache)")$(docker port "$(id api)")" ] || { echo "only web may publish a port"; exit 1; }
      st() { docker inspect "$(id $1)" --format '{{.State.StartedAt}}'; }
      c=$(st cache); a=$(st api); w=$(st web)
      { [[ "$c" < "$a" || "$c" == "$a" ]] && [[ "$a" < "$w" || "$a" == "$w" ]]; } || { echo "startup order is wrong: cache, then api, then web (depends_on)"; exit 1; }
    hint_context: |
      Hint 1: `docker compose config` (run in the folder) prints the resolved file; `docker compose up -d --build` builds `api` and starts everything, `docker compose ps` shows what runs.
      Hint 2: `build: ./api` builds from a directory; `depends_on` can be a list of service names; `ports: ["8080:80"]` is host:container. The cache command is a list: `["sh", "-c", "while true; do echo PONG | nc -l -p 6379; done"]`.
      Hint 3: services: web (image nginx:1.27-alpine, ports, depends_on [api], restart), api (build ./api, environment, depends_on [cache], restart), cache (image busybox:1.36, command, restart)
    explanation_context: |
      A Compose file describes the whole application as data: which services exist, how they are built or pulled, which ports are public and which services need which. Publishing only the entry point keeps the cache and API reachable from other services but not from the host. `depends_on` orders startup; whether the dependency is ready is a separate question (day 28). The check starts your file as a throwaway project, asks the API from inside the web container (so the service names, the environment and the cache all have to work) and reads restart policy, ports and start order from the daemon.
    solution_script: |
      cd /home/labuser/work/day-26/stack
      docker compose -p stack down -t 0 >/dev/null 2>&1 || true
      cat > compose.yaml <<'EOT'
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
          image: busybox:1.36
          command: ["sh", "-c", "while true; do echo PONG | nc -l -p 6379; done"]
          restart: unless-stopped
      EOT
  - id_key: profiles
    title: Add an optional debug service with a profile
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-26/profiles/compose.yaml` defines `web` and `worker`. Add a third service `debug`: image `busybox:1.36`, command `sleep 3600`, that exists **only** when you pass `--profile debug`.

      `docker compose up -d` must start just `web` and `worker`, while `docker compose --profile debug up -d` also starts `debug`. Stop everything with `docker compose --profile debug down`.
    verification_script: |
      D=/home/labuser/work/day-26
      cd "$D/profiles"
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'web and worker must stay in the default set of services' '(.services|keys)==["web","worker"]'
      cfg=$(docker compose --profile debug config --format json 2>&1) || { echo "docker compose --profile debug config fails"; exit 1; }
      chk 'add a service named debug that only exists with --profile debug' '(.services|keys)==["debug","web","worker"]'
      chk 'debug must use busybox:1.36' '.services.debug.image=="busybox:1.36"'
      chk 'debug must run a long sleep so you can attach: command sleep ...' '.services.debug.command|tostring|test("sleep")'
      chk 'web and worker must keep their original images' '.services.web.image=="nginx:1.27-alpine" and .services.worker.image=="busybox:1.36"'
      P=mf26-prof
      trap 'docker compose -p $P --profile debug down -t 0 >/dev/null 2>&1' EXIT
      docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
      svcs() { docker ps -a --filter label=com.docker.compose.project=$P --format '{{.Label "com.docker.compose.service"}}' | sort | paste -sd' ' -; }
      docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
      [ "$(svcs)" = "web worker" ] || { echo "a plain docker compose up must start only web and worker, it started: $(svcs)"; exit 1; }
      docker compose -p $P --profile debug up -d >/dev/null 2>&1 || { echo "docker compose --profile debug up fails"; exit 1; }
      [ "$(svcs)" = "debug web worker" ] || { echo "--profile debug must add the debug container, running now: $(svcs)"; exit 1; }
      cid=$(docker compose -p $P --profile debug ps -q debug)
      [ "$(docker inspect "$cid" --format '{{.State.Running}}')" = true ] || { echo "the debug container is not running"; exit 1; }
      docker inspect "$cid" --format '{{.Config.Cmd}}' | grep -q sleep || { echo "the debug container does not run sleep"; exit 1; }
      [ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}}')" != always ] || { echo "debug must not restart on its own"; exit 1; }
    hint_context: |
      Hint 1: A service with a `profiles:` list is skipped unless one of its profiles is enabled.
      Hint 2: `docker compose config --services` shows the services that would start; add `--profile debug` and compare. `docker compose ps` shows what really runs.
      Hint 3: debug: image: busybox:1.36 / profiles: ["debug"] / command: ["sleep", "3600"]
    explanation_context: |
      Profiles keep tools such as debug containers, seed jobs and admin UIs in the same file without starting them by default. A service without `profiles` always starts; a service with them starts only when one is enabled with `--profile` or `COMPOSE_PROFILES`. The check really starts the file twice and counts the containers the daemon has.
    solution_script: |
      cd /home/labuser/work/day-26/profiles
      docker compose --profile debug down -t 0 >/dev/null 2>&1 || true
      cat > compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports:
            - "8080:80"
        worker:
          image: busybox:1.36
          command: ["sh", "-c", "echo worker up; sleep 3600"]
        debug:
          image: busybox:1.36
          profiles: ["debug"]
          command: ["sleep", "3600"]
      EOT
  - id_key: override
    title: Layer a production file over the base file
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-26/layers/compose.yaml` is the development file. Do not edit it. The lab registry holds two versions of the app image: `localhost:5000/myapp:1.0` and `localhost:5000/myapp:1.1`. It serves one line, `version=... level=... feature=...`, from the environment it gets.

      Write `layers/compose.prod.yaml` so that

      `docker compose -f compose.yaml -f compose.prod.yaml up -d` runs service `web` with:

      - image `localhost:5000/myapp:1.1`
      - published ports **only** `80:80` (the development `8080:80` must be gone)
      - `LOG_LEVEL=warn` while `FEATURE_X=on` from the base file is kept
      - `restart: always` and a memory limit of 256m (`deploy.resources.limits.memory`)

      Look at the result with `curl localhost:80` and `docker compose ... config`; stop it with `docker compose -f compose.yaml -f compose.prod.yaml down`.
    verification_script: |
      D=/home/labuser/work/day-26
      cd "$D/layers"
      sha256sum -c "$D/.orig/layers.sha" >/dev/null 2>&1 || { echo "do not edit compose.yaml: put your changes in compose.prod.yaml"; exit 1; }
      [ -s compose.prod.yaml ] || { echo "write /home/labuser/work/day-26/layers/compose.prod.yaml"; exit 1; }
      F="-f compose.yaml -f compose.prod.yaml"
      cfg=$(docker compose $F config --format json 2>&1) || { echo "docker compose $F config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'web image must become localhost:5000/myapp:1.1' '.services.web.image=="localhost:5000/myapp:1.1"'
      chk 'ports must be exactly 80 to 80 (the dev mapping 8080:80 has to be replaced, not extended)' '.services.web.ports|length==1 and .[0].published=="80" and .[0].target==80'
      chk 'LOG_LEVEL must be warn' '.services.web.environment.LOG_LEVEL=="warn"'
      chk 'FEATURE_X from the base file must survive the merge' '.services.web.environment.FEATURE_X=="on"'
      chk 'web needs restart: always' '.services.web.restart=="always"'
      chk 'limit web memory to 256m: deploy.resources.limits.memory' '.services.web.deploy.resources.limits.memory|tostring|test("^(268435456|256M)$")'
      P=mf26-layers
      trap 'docker compose -p $P $F down -t 0 -v >/dev/null 2>&1' EXIT
      { docker ps -aq --filter publish=8080; docker ps -aq --filter publish=80; } | xargs -r docker rm -f >/dev/null 2>&1
      out=$(docker compose -p $P $F up -d 2>&1) || { echo "docker compose up fails:"; echo "$out" | tail -4; exit 1; }
      got=""
      for i in $(seq 1 20); do got=$(curl -s -m 2 localhost:80) && [ -n "$got" ] && break; sleep 0.5; done
      [ "$got" = "version=1.1 level=warn feature=on" ] || { echo "localhost:80 answers '$got', expected 'version=1.1 level=warn feature=on'"; exit 1; }
      curl -s -m 2 -o /dev/null localhost:8080 && { echo "the development port 8080 is still published"; exit 1; }
      cid=$(docker compose -p $P $F ps -q web)
      [ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}} {{.HostConfig.Memory}}')" = "always 268435456" ] || { echo "the running container needs restart always and a 256m memory limit"; exit 1; }
    hint_context: |
      Hint 1: With several `-f` files, Compose merges them in order: single values are replaced, maps (like `environment`) are merged key by key, lists (like `ports`) are appended.
      Hint 2: To replace a list instead of extending it, tag it: `ports: !override` followed by the new list.
      Hint 3: Run the `config` command with both files after each edit and read the result, then `up -d` and `curl localhost:80`.
    explanation_context: |
      Merging rules are the whole trick of layered Compose files. Scalars from the later file win, maps combine, and sequences append, which is why a naive override leaves the old host port in place. `!override` (and `!reset`) change that per key. The result is one base file and small environment-specific layers instead of copies that drift apart. The check starts the layered result and reads what the container answers and how the daemon configured it.
    solution_script: |
      cd /home/labuser/work/day-26/layers
      docker compose -f compose.yaml down -t 0 >/dev/null 2>&1 || true
      cat > compose.prod.yaml <<'EOT'
      services:
        web:
          image: localhost:5000/myapp:1.1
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

This lab runs a real Docker daemon, so Compose really builds and starts what you describe. `docker compose config` still renders the resolved model, and `docker compose up -d`, `ps`, `exec`, `logs` and `down` work on the result. Only `alpine`, `busybox`, `nginx` and `python` images exist locally and there is no internet, so some services below are small stand-ins. Free the published ports (`docker compose down`) before the next task.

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

`docker compose config` validates the file and prints the resolved model (`--format json` for scripts). `docker compose up -d --build` builds and starts it, `docker compose ps` lists the containers and `docker compose exec web ...` runs a command inside one. Always pin an image tag; an untagged image means `latest`.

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
    image: localhost:5000/myapp:1.1
    ports: !override
      - "80:80"
```

```bash
docker compose -f compose.yaml -f compose.prod.yaml config
docker compose -f compose.yaml -f compose.prod.yaml up -d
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
