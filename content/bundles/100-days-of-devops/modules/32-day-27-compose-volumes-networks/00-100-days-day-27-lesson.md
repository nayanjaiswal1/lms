---
kind: lesson
stable_key: 100-days/day-27/lesson
course: 100-days-of-devops
section: day-27-compose-volumes-networks
section_title: 'Day 27: Compose volumes and networks'
section_position: 32
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 27: Persist data and isolate services with volumes and networks'
estimated_minutes: 50
source:
  - original
---

Run `docker compose down` when you finish a task, so the published ports are free for the next one.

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
