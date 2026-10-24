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
  environment: mindforge/lab-docker-static:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-27
    mkdir -p "$D/volumes/site" "$D/networks" "$D/anchors" "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      echo "<h1>hello</h1>" > "$D/volumes/site/index.html"
      cat > "$D/networks/compose.yaml" <<'EOT'
    services:
      web:
        image: nginx:1.27-alpine
        ports: ["8080:80"]
      api:
        image: python:3.12-slim
        command: ["python", "-m", "http.server", "5000"]
      db:
        image: postgres:16-alpine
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
        image: python:3.12-slim
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"
      worker:
        image: python:3.12-slim
        restart: unless-stopped
        logging:
          driver: json-file
          options:
            max-size: "10m"
            max-file: "3"
    EOT
      (cd "$D/anchors" && docker compose config --format json | jq -S .services > "$D/.orig/anchors.json")
      echo "No Docker daemon here: docker compose config renders the model the daemon would use." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: volumes
    title: Persist the database and mount the site read-only
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-27/volumes` there is a folder `site` with a web page. Write `compose.yaml` with two services:

      - `db`: `postgres` with a version tag; its data directory `/var/lib/postgresql/data` lives on a **named volume** `pgdata` (declared at the top level)
      - `web`: `nginx` with a version tag; `./site` is **bind mounted read-only** at `/usr/share/nginx/html`, and a **tmpfs** is mounted at `/var/cache/nginx`
    verification_script: |
      D=/home/labuser/work/day-27
      [ -s "$D/volumes/compose.yaml" ] || { echo "write /home/labuser/work/day-27/volumes/compose.yaml"; exit 1; }
      cfg=$(cd "$D/volumes" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      chk() { jq -e "$2" <<<"$cfg" >/dev/null 2>&1 || { echo "$1"; exit 1; }; }
      chk 'define two services: db and web' '(.services|keys)==["db","web"]'
      chk 'db: image postgres with a version tag' '.services.db.image|test("^postgres:[0-9]")'
      chk 'web: image nginx with a version tag' '.services.web.image|test("^nginx:[0-9]")'
      chk 'declare a named volume pgdata at the top level of the file' '.volumes|has("pgdata")'
      chk 'db must mount the named volume pgdata at /var/lib/postgresql/data' '.services.db.volumes|map(select(.type=="volume" and .source=="pgdata" and .target=="/var/lib/postgresql/data"))|length==1'
      chk 'web must bind mount ./site at /usr/share/nginx/html' '.services.web.volumes|map(select(.type=="bind" and (.source|endswith("/volumes/site")) and .target=="/usr/share/nginx/html"))|length==1'
      chk 'the bind mount must be read only (read_only: true)' '.services.web.volumes|map(select(.type=="bind"))[0].read_only==true'
      chk 'web needs a tmpfs at /var/cache/nginx for its scratch files' '.services.web.volumes|map(select(.type=="tmpfs" and .target=="/var/cache/nginx"))|length==1'
    hint_context: |
      Hint 1: A named volume is managed by Docker and survives `docker compose down`; a bind mount maps a host path; tmpfs lives in memory only.
      Hint 2: Short syntax: `pgdata:/var/lib/postgresql/data` (named), `./site:/usr/share/nginx/html:ro` (bind, read-only). Declare `volumes: pgdata:` at the top.
      Hint 3: For tmpfs use the long syntax: `- type: tmpfs` and `target: /var/cache/nginx`. Check with `docker compose config`.
    explanation_context: |
      Container filesystems are disposable, so state needs a volume. A named volume is the right place for a database: Docker owns its location and lifecycle. A bind mount is for files you edit on the host (here the site content), and `:ro` stops the container from changing them. tmpfs gives scratch space that never touches the disk and disappears with the container.
    solution_script: |
      cat > /home/labuser/work/day-27/volumes/compose.yaml <<'EOT'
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
      EOT
  - id_key: networks
    title: Isolate the database on an internal network
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-27/networks/compose.yaml` has `web`, `api` and `db` on Compose's one default network, so the web server can talk to the database. Rework it:

      - network `frontend` for `web` and `api`; network `backend` for `api` and `db`
      - `backend` is `internal: true` (no route to the outside)
      - `web` only on `frontend`, `db` only on `backend`, `api` on both
      - `web` keeps publishing 8080 to 80; `db` publishes nothing
    verification_script: |
      D=/home/labuser/work/day-27
      cfg=$(cd "$D/networks" && docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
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
    hint_context: |
      Hint 1: List `networks:` under each service to choose where it is attached, and define the networks at the top level.
      Hint 2: Services on a shared network reach each other by service name; services with no network in common cannot talk at all.
      Hint 3: `internal: true` on a network blocks traffic leaving it.
    explanation_context: |
      Networks are the cheap firewall of Compose: a service can only reach services it shares a network with. Putting the database on a network that only the API joins means a bug or break-in in the web tier cannot reach it directly. An internal network additionally has no gateway, so even the database itself cannot call out.
    solution_script: |
      cat > /home/labuser/work/day-27/networks/compose.yaml <<'EOT'
      services:
        web:
          image: nginx:1.27-alpine
          ports: ["8080:80"]
          networks: [frontend]
        api:
          image: python:3.12-slim
          command: ["python", "-m", "http.server", "5000"]
          networks: [frontend, backend]
        db:
          image: postgres:16-alpine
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
    description: |
      `/home/labuser/work/day-27/anchors/compose.yaml` repeats the same `restart` and `logging` block in three services. Refactor it so the shared block is written **once**, in a top-level `x-` extension key with a YAML anchor, and merged into every service with `<<: *name`.

      The rendered services (`docker compose config`) must come out exactly as before.
    verification_script: |
      D=/home/labuser/work/day-27; cd "$D/anchors"
      f=compose.yaml
      cfg=$(docker compose config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      [ "$(grep -c 'max-size' $f)" = 1 ] || { echo "the logging options must be written once (found $(grep -c 'max-size' $f) times): use an anchor under an x- key and merge it with <<: *name"; exit 1; }
      grep -q '^x-[A-Za-z0-9_-]*:' $f || { echo "put the shared block under a top-level x- extension key"; exit 1; }
      grep -q '&' $f && grep -q '<<:' $f || { echo "define an anchor (&name) and merge it into each service with <<: *name"; exit 1; }
      [ "$(jq -S .services <<<"$cfg" | sha256sum)" = "$(sha256sum < "$D/.orig/anchors.json")" ] || { echo "the rendered services changed: the refactor must not change the result (compare docker compose config before and after)"; exit 1; }
    hint_context: |
      Hint 1: Top-level keys starting with `x-` are ignored by Compose, so they are a safe home for shared fragments.
      Hint 2: Define `x-common: &common` with the shared keys, and write `<<: *common` inside each service.
      Hint 3: Run `docker compose config` before and after: the services must be identical (the check compares them).
    explanation_context: |
      Anchors (`&name`), aliases (`*name`) and the merge key (`<<`) are plain YAML, resolved before Compose reads the file. Shared limits, logging and restart policy then change in one place. Because the refactor must not change behaviour, the right test is to compare the rendered `config` output before and after.
    solution_script: |
      cat > /home/labuser/work/day-27/anchors/compose.yaml <<'EOT'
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
          image: python:3.12-slim
        worker:
          <<: *common
          image: python:3.12-slim
      EOT
---

No Docker daemon runs in this lab, so no volume is created and no network is built. `docker compose config` renders the model that the daemon would act on, which is enough to check every decision in this lesson.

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

`docker compose down` keeps named volumes; `down -v` deletes them.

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
