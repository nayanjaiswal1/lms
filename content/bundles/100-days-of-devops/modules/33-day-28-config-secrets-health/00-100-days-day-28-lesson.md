---
kind: lesson
stable_key: 100-days/day-28/lesson
course: 100-days-of-devops
section: day-28-config-secrets-health
section_title: 'Day 28: Config, secrets and healthchecks'
section_position: 33
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 28: Configuration from the environment, secrets in files, health before traffic'
estimated_minutes: 50
source:
  - original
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
