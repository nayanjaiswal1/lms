---
kind: lesson
stable_key: 100-days/day-26/lesson
course: 100-days-of-devops
section: day-26-compose-services
section_title: 'Day 26: Compose services'
section_position: 31
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 26: Describe a stack with Compose: services, profiles and overrides'
estimated_minutes: 50
source:
  - original
---

Free the published ports (`docker compose down`) before the next task.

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
