---
kind: lesson
id_key: 100-days/day-27/lesson
course: 100-days-of-devops
section: day-27-compose-volumes-networks
section_title: "Day 27: Compose volumes and networks"
section_position: 32
title: "Day 27: Persist data and isolate services with volumes and networks"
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
    D=/home/labuser/work/day-27
    mkdir -p "$D/volumes/site" "$D/networks" "$D/anchors" "$D/.orig/labdb"
    if [ ! -e "$D/.seeded" ]; then
      echo "<h1>hello</h1>" > "$D/volumes/site/index.html"
      cat > "$D/.orig/labdb/Dockerfile" <<'EOT'
    FROM busybox:1.36
    CMD ["sh", "-c", "mkdir -p /var/lib/lab-db; n=$(cat /var/lib/lab-db/count 2>/dev/null || echo 0); echo $((n+1)) > /var/lib/lab-db/count; while true; do echo db-ok | nc -l -p 5432; done"]
    EOT
      cat > "$D/networks/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        ports: ["8080:80"]
      api:
        image: python:3.12-alpine
        command: ["python", "-m", "http.server", "5000"]
      db:
        image: lab-db:1
    EOT
      cat > "$D/anchors/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"
      api:
        image: busybox:1.36
        command: ["sleep", "3600"]
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"
      worker:
        image: busybox:1.36
        command: ["sleep", "3600"]
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"
    EOT
      (cd "$D/anchors" && docker compose config --format json | jq -S .services > "$D/.orig/anchors.json")
      cat > "$D/README.txt" <<'EOT'
    Real Docker daemon. lab-db:1 is a tiny stand-in database already built here: it counts its starts in
    /var/lib/lab-db/count and answers "db-ok" on port 5432. Only alpine, busybox, nginx and python-alpine exist otherwise.
    EOT
      touch "$D/.seeded"
    fi
    docker image inspect lab-db:1 >/dev/null 2>&1 || docker build -q -t lab-db:1 "$D/.orig/labdb" >/dev/null 2>&1
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: volumes
    title: Persist the database and mount the site read-only
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      In `/home/labuser/work/day-27/volumes` there is a folder `site` with a web page. Write `compose.yaml` with two services:

      - `db`: image `lab-db:1` (a stand-in database that counts how often it started in `/var/lib/lab-db/count`); its data directory `/var/lib/lab-db` lives on a **named volume** `dbdata` (declared at the top level)
      - `web`: `nginx:1.27-alpine`; `./site` is **bind mounted read-only** at `/usr/share/nginx/html`, and a **tmpfs** is mounted at `/var/cache/nginx`

      Try it: `docker compose up -d`, `docker compose exec db cat /var/lib/lab-db/count`, then `docker compose down` and `up -d` again. Run `docker compose down -v` when you are done.
    verification_script: |
      D=/home/labuser/work/day-27
      [ -s "$D/volumes/compose.yaml" ] || { echo "write /home/labuser/work/day-27/volumes/compose.yaml"; exit 1; }
      cd "$D/volumes"
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'define two services: db and web' '(.services|keys)==["db","web"]'
      chk 'db: image lab-db:1' '.services.db.image=="lab-db:1"'
      chk 'web: image nginx with a version tag' '.services.web.image|test("^nginx:[0-9]")'
      chk 'declare a named volume dbdata at the top level of the file' '.volumes|has("dbdata")'
      chk 'db must mount the named volume dbdata at /var/lib/lab-db' '.services.db.volumes|map(select(.type=="volume" and .source=="dbdata" and .target=="/var/lib/lab-db"))|length==1'
      chk 'web must bind mount ./site at /usr/share/nginx/html' '.services.web.volumes|map(select(.type=="bind" and (.source|endswith("/volumes/site")) and .target=="/usr/share/nginx/html"))|length==1'
      chk 'the bind mount must be read only (read_only: true)' '.services.web.volumes|map(select(.type=="bind"))[0].read_only==true'
      chk 'web needs a tmpfs at /var/cache/nginx for its scratch files' '.services.web.volumes|map(select(.type=="tmpfs" and .target=="/var/cache/nginx"))|length==1'
      P=mf27-vol; probe=probe-$$.txt
      trap 'rm -f "$D/volumes/site/$probe"; docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
      count() { for i in $(seq 1 20); do c=$(docker compose -p $P exec -T db cat /var/lib/lab-db/count 2>/dev/null) && [ -n "$c" ] && { echo "$c"; return; }; sleep 0.5; done; }
      docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
      [ "$(count)" = 1 ] || { echo "the db did not start with a fresh data directory"; exit 1; }
      docker compose -p $P down -t 0 >/dev/null 2>&1
      docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails after down"; exit 1; }
      [ "$(count)" = 2 ] || { echo "the data did not survive docker compose down: the db must keep /var/lib/lab-db on the named volume"; exit 1; }
      tok=$RANDOM$RANDOM; echo "token-$tok" > "$D/volumes/site/$probe"
      got=""; for i in $(seq 1 20); do got=$(docker compose -p $P exec -T web wget -qO- -T 2 "http://localhost/$probe" 2>/dev/null) && [ -n "$got" ] && break; sleep 0.5; done
      [ "$got" = "token-$tok" ] || { echo "nginx does not serve the live content of ./site (bind mount at /usr/share/nginx/html)"; exit 1; }
      docker compose -p $P exec -T web sh -c 'echo x > /usr/share/nginx/html/should-fail' >/dev/null 2>&1 && { echo "the site mount must be read only"; exit 1; }
      docker compose -p $P exec -T web grep -q '^tmpfs /var/cache/nginx ' /proc/mounts || { echo "/var/cache/nginx must be a tmpfs mount"; exit 1; }
    hint_context: |
      Hint 1: A named volume is managed by Docker and survives `docker compose down`; a bind mount maps a host path; tmpfs lives in memory only.
      Hint 2: Short syntax: `dbdata:/var/lib/lab-db` (named), `./site:/usr/share/nginx/html:ro` (bind, read-only). Declare `volumes: dbdata:` at the top.
      Hint 3: For tmpfs use the long syntax: `- type: tmpfs` and `target: /var/cache/nginx`. Check with `docker compose config`, then `up -d`, `down`, `up -d` and read the count.
    explanation_context: |
      Container filesystems are disposable, so state needs a volume. A named volume is the right place for a database: Docker owns its location and lifecycle. A bind mount is for files you edit on the host (here the site content), and `:ro` stops the container from changing them. tmpfs gives scratch space that never touches the disk and disappears with the container. The check starts a throwaway copy of your project, restarts it and watches the database counter survive, edits a file in `site/` and reads it through nginx, and tries to write into the read-only mount.
    solution_script: |
      cd /home/labuser/work/day-27/volumes
      docker compose down -t 0 -v >/dev/null 2>&1 || true
      cat > compose.yaml <<'EOT'
      services:
        db:
          image: lab-db:1
          volumes:
            - dbdata:/var/lib/lab-db
        web:
          image: nginx:1.27-alpine
          volumes:
            - ./site:/usr/share/nginx/html:ro
            - type: tmpfs
              target: /var/cache/nginx
      volumes:
        dbdata:
      EOT
  - id_key: networks
    title: Isolate the database on an internal network
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      `/home/labuser/work/day-27/networks/compose.yaml` has `web`, `api` and `db` on Compose's one default network, so the web server can talk to the database (try `docker compose up -d` and `docker compose exec web nc -w 2 db 5432`). Rework it:

      - network `frontend` for `web` and `api`; network `backend` for `api` and `db`
      - `backend` is `internal: true` (no route to the outside)
      - `web` only on `frontend`, `db` only on `backend`, `api` on both
      - `web` keeps publishing 8080 to 80; `db` publishes nothing

      Afterwards `web` must not reach `db` at all, while `api` still does. Run `docker compose down` when you are done.
    verification_script: |
      D=/home/labuser/work/day-27
      cd "$D/networks"
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'keep the three services web, api and db' '(.services|keys)==["api","db","web"]'
      chk 'declare two networks, frontend and backend (and no others)' '(.networks|keys)==["backend","frontend"]'
      chk 'backend must be internal: true so it has no route to the outside' '.networks.backend.internal==true'
      chk 'frontend must not be internal' '(.networks.frontend.internal // false)==false'
      chk 'web must be attached to frontend only' '(.services.web.networks|keys)==["frontend"]'
      chk 'api must be attached to both frontend and backend' '(.services.api.networks|keys)==["backend","frontend"]'
      chk 'db must be attached to backend only' '(.services.db.networks|keys)==["backend"]'
      chk 'web must still publish 8080 to 80' '.services.web.ports|map(select(.published=="8080" and .target==80))|length==1'
      chk 'db must not publish any port' '(.services.db.ports // [])|length==0'
      P=mf27-net
      trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
      docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
      docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
      ex() { docker compose -p $P exec -T "$@" 2>/dev/null; }
      got=""; for i in $(seq 1 20); do got=$(ex api sh -c 'nc -w 2 db 5432 </dev/null') && [ "$got" = db-ok ] && break; sleep 0.5; done
      [ "$got" = db-ok ] || { echo "api cannot reach db:5432 (they must share the backend network)"; exit 1; }
      [ "$(ex web sh -c 'nc -w 2 db 5432 </dev/null')" != db-ok ] || { echo "web can still reach db: they must not share a network"; exit 1; }
      ok=""; for i in $(seq 1 20); do ex web wget -qO- -T 2 http://api:5000/ >/dev/null && { ok=1; break; }; sleep 0.5; done
      [ -n "$ok" ] || { echo "web cannot reach api:5000 (they must share the frontend network)"; exit 1; }
      [ "$(curl -s -o /dev/null -m 3 -w '%{http_code}' localhost:8080)" = 200 ] || { echo "web does not answer on localhost:8080"; exit 1; }
      [ "$(docker network inspect ${P}_backend --format '{{.Internal}}')" = true ] || { echo "the backend network is not internal in the daemon"; exit 1; }
      ex db ip route | grep -q default && { echo "db has a default route: backend must be internal"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: List `networks:` under each service to choose where it is attached, and define the networks at the top level.
      Hint 2: Services on a shared network reach each other by service name; services with no network in common cannot talk at all.
      Hint 3: `internal: true` on a network blocks traffic leaving it.
    explanation_context: |
      Networks are the cheap firewall of Compose: a service can only reach services it shares a network with. Putting the database on a network that only the API joins means a bug or break-in in the web tier cannot reach it directly. An internal network additionally has no gateway, so even the database itself cannot call out. The check really starts the stack, connects from inside the containers, and looks at the routing table of the database.
    solution_script: |
      cd /home/labuser/work/day-27/networks
      docker compose down -t 0 >/dev/null 2>&1 || true
      cat > compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports: ["8080:80"]
          networks: [frontend]
        api:
          image: python:3.12-alpine
          command: ["python", "-m", "http.server", "5000"]
          networks: [frontend, backend]
        db:
          image: lab-db:1
          networks: [backend]
      networks:
        frontend:
        backend:
          internal: true
      EOT
  - id_key: anchors
    title: Remove duplication with YAML anchors and extension fields
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      `/home/labuser/work/day-27/anchors/compose.yaml` repeats the same `restart` and `logging` block in three services. Refactor it so the shared block is written **once**, in a top-level `x-` extension key with a YAML anchor, and merged into every service with `<<: *name`.

      The rendered services (`docker compose config`) must come out exactly as before, and the containers the daemon starts must really have that restart policy and log rotation (`docker inspect`).
    verification_script: |
      D=/home/labuser/work/day-27; cd "$D/anchors"
      f=compose.yaml
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      code=$(grep -v '^[[:space:]]*#' $f)
      [ "$(grep -c 'max-size' <<<"$code")" = 1 ] || { echo "the logging options must be written once (found $(grep -c 'max-size' <<<"$code") times): use an anchor under an x- key and merge it with <<: *name"; exit 1; }
      grep -q '^x-[A-Za-z0-9_-]*:' <<<"$code" || { echo "put the shared block under a top-level x- extension key"; exit 1; }
      grep -q '&' <<<"$code" && grep -q '<<:' <<<"$code" || { echo "define an anchor (&name) and merge it into each service with <<: *name"; exit 1; }
      [ "$(jq -S .services <<<"$cfg" | sha256sum)" = "$(sha256sum < "$D/.orig/anchors.json")" ] || { echo "the rendered services changed: the refactor must not change the result (compare docker compose config before and after)"; exit 1; }
      P=mf27-anch
      trap 'docker compose -p $P down -t 0 -v >/dev/null 2>&1' EXIT
      docker ps -aq --filter publish=8080 | xargs -r docker rm -f >/dev/null 2>&1
      docker compose -p $P up -d >/dev/null 2>&1 || { echo "docker compose up fails"; exit 1; }
      for s in web api worker; do
        cid=$(docker compose -p $P ps -q $s)
        [ -n "$cid" ] || { echo "service $s did not start"; exit 1; }
        [ "$(docker inspect "$cid" --format '{{.HostConfig.RestartPolicy.Name}} {{index .HostConfig.LogConfig.Config "max-size"}} {{index .HostConfig.LogConfig.Config "max-file"}} {{.HostConfig.LogConfig.Type}}')" = "unless-stopped 10m 3 json-file" ] || { echo "$s does not run with restart unless-stopped and json-file rotation 10m x 3"; exit 1; }
      done
    hint_context: |
      Hint 1: Top-level keys starting with `x-` are ignored by Compose, so they are a safe home for shared fragments.
      Hint 2: Define `x-common: &common` with the shared keys, and write `<<: *common` inside each service.
      Hint 3: Run `docker compose config` before and after: the services must be identical (the check compares them), and `docker inspect` shows what the daemon applied.
    explanation_context: |
      Anchors (`&name`), aliases (`*name`) and the merge key (`<<`) are plain YAML, resolved before Compose reads the file. Shared limits, logging and restart policy then change in one place. Because the refactor must not change behaviour, the right test is to compare the rendered `config` output before and after, and to look at what the daemon applied to the running containers.
    solution_script: |
      cd /home/labuser/work/day-27/anchors
      docker compose down -t 0 >/dev/null 2>&1 || true
      cat > compose.yaml <<'EOT'
      x-common: &common
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"

      services:
        web:
          <<: *common
          image: nginx:1.27-alpine
        api:
          <<: *common
          image: busybox:1.36
          command: ["sleep", "3600"]
        worker:
          <<: *common
          image: busybox:1.36
          command: ["sleep", "3600"]
      EOT
---

This lab runs a real Docker daemon, so volumes are created, networks are built and containers run. `docker compose config` still renders the model, and `docker compose up -d`, `exec`, `ps` and `down` show what the daemon did with it. `lab-db:1` is a small stand-in database already built in this lab; the other images are `nginx`, `busybox` and `python` (there is no internet). Run `docker compose down` when you finish a task, so the published ports are free for the next one.

## Volumes: where state lives

A container's filesystem is thrown away with the container. Data that must survive needs a **mount**. Compose has three kinds. A **named volume** is created and managed by Docker (declared under top-level `volumes:`) and is the normal home of database files. A **bind mount** maps a host path into the container, good for source code or content you edit by hand; add `:ro` to make it read only. A **tmpfs** mount is in-memory scratch space.

```yaml
services:
  db:
    image: postgres:16-alpine
    volumes:
      - pgdata:/var/lib/postgresql/data
  web:
    image: nginx:1.27-alpine
    volumes:
      - ./site:/usr/share/nginx/html:ro
      - type: tmpfs
        target: /var/cache/nginx
volumes:
  pgdata:
```

`docker compose down` keeps named volumes; `down -v` deletes them. (The example shows the classic Postgres setup; the lab uses its stand-in database with the same layout.)

[[lab-task:1]]

## Networks: who can talk to whom

By default all services of a project share one network and resolve each other by service name. Declaring your own networks restricts that: a service only reaches the services that share a network with it. The classic layout is a `frontend` network for the public tier and a `backend` network for data, with the API on both. Mark the back network `internal: true` and nothing on it can reach the outside world. Only `ports:` publishes anything to the host.

```yaml
networks:
  frontend:
  backend:
    internal: true
```

[[lab-task:2]]

## Keep files DRY: anchors and extension fields

Compose files are YAML, so you can reuse fragments. A top-level key starting with `x-` is ignored by Compose and can hold a shared block marked with an anchor (`&common`). Each service then merges it with `<<: *common` and adds its own keys. Anything you set in the service wins over the merged value. After a refactor like this, compare the output of `docker compose config` before and after: if it did not change, nothing changed.

```yaml
x-common: &common
  restart: unless-stopped

services:
  web:
    <<: *common
    image: nginx:1.27-alpine
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d27-q1",
      "type": "mcq",
      "prompt": "After `docker compose down` and `up`, the database is empty again. The compose file has `volumes: - ./pgdata:/var/lib/postgresql/data`. What is the most likely mistake?",
      "options": [
        {
          "id": "a",
          "text": "Nothing about down; the host path ./pgdata was deleted or recreated, or down -v was used (a named volume would be safer)"
        },
        {
          "id": "b",
          "text": "Bind mounts are always empty"
        },
        {
          "id": "c",
          "text": "Compose deletes mounts on every up"
        },
        {
          "id": "d",
          "text": "Postgres needs tmpfs"
        }
      ],
      "correct": "a",
      "explanation": "A bind mount keeps data only as long as the host directory does. A named volume is managed by Docker and removed only on explicit request."
    },
    {
      "id": "d27-q2",
      "type": "mcq",
      "prompt": "web and db are on different user-defined networks with no common network. Can web connect to db:5432?",
      "options": [
        {
          "id": "a",
          "text": "No: services only reach those that share a network with them"
        },
        {
          "id": "b",
          "text": "Yes, by the service name"
        },
        {
          "id": "c",
          "text": "Yes, if db has restart: always"
        },
        {
          "id": "d",
          "text": "Only through the host"
        }
      ],
      "correct": "a",
      "explanation": "Name resolution and routing are per network. Isolation is the point of separate networks."
    }
  ]
}
```
