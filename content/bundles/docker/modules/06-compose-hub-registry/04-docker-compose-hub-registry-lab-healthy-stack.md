---
kind: lesson
stable_key: docker/compose-hub-registry/lab-healthy-stack
course: docker
section: compose-hub-registry
section_title: Compose & Registries
section_position: 6
title: 'Lab: A Health-Gated Two-Service Stack'
position: 4
estimated_minutes: 20
source:
  - Docker Command Cheat Sheet.pdf
---

## Why this matters

Lesson 2 showed that `depends_on` alone does not wait for a service to be
**ready**, and that `.env` files parameterise the YAML. This lab makes you see
both happen: Compose holds back `web` until `api` is healthy, then a one-line
`.env` file changes `api`'s configuration without editing the YAML.

## Sandbox note

As in the other labs, services use `network_mode: host` instead of `ports:`.
`api` listens on port 8001 and `web` (nginx) on port 80 of the sandbox network.

## The stack

```yaml
services:
  api:
    image: python:3.12-alpine
    network_mode: host
    command: ["python3", "-m", "http.server", "8001"]   # a tiny web server
    environment:
      APP_ENV: ${APP_ENV:-dev}       # from .env, default "dev"
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8001/"]
      interval: 3s
      timeout: 2s
      retries: 5
  web:
    image: nginx:1.27-alpine
    network_mode: host
    depends_on:
      api:
        condition: service_healthy   # wait for api's healthcheck to pass
```

## Task 1: start it and watch the gate

The folder name matters: it becomes the project name, so containers are named
`stack-api-1` and `stack-web-1`.

```bash
mkdir -p ~/work/stack && cd ~/work/stack
# write compose.yaml (paste the file above, e.g. with cat > compose.yaml <<'EOF' ... EOF)
docker compose up -d
```

Expected output (shortened). Notice `Waiting` then `Healthy` before web starts:

```
 Container stack-api-1  Started
 Container stack-api-1  Waiting
 Container stack-api-1  Healthy
 Container stack-web-1  Started
```

```bash
docker compose ps --format "{{.Service}} {{.State}} {{.Health}}"
```

Expected:

```
api running healthy
web running
```

[[lab-task:1]]

## Task 2: change configuration with `.env`

```bash
cd ~/work/stack
docker compose exec api printenv APP_ENV     # dev (the default)
echo "APP_ENV=staging" > .env
docker compose config | grep APP_ENV         # APP_ENV: staging  (resolved YAML)
docker compose up -d                         # recreates only api
docker compose exec api printenv APP_ENV     # staging
```

[[lab-task:2]]

## Remember

- `condition: service_healthy` + a `healthcheck` = start order that waits for readiness.
- `.env` fills `${VAR:-default}` in the YAML; `docker compose config` shows the result.
- `docker compose up -d` again recreates only what changed.

**Self-check:**

<details>
<summary>1. What would happen to <code>web</code> if <code>api</code>'s healthcheck never passed?</summary>

Compose would keep `web` waiting. Once `api` was marked unhealthy, `up` would fail with a dependency error and `web` would never start.

</details>

<details>
<summary>2. Which command shows the YAML after variable substitution?</summary>

`docker compose config`.

</details>
