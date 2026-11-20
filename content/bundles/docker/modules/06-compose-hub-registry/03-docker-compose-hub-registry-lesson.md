---
kind: lesson
stable_key: docker/compose-hub-registry/lesson
course: docker
section: compose-hub-registry
section_title: Compose & Registries
section_position: 6
title: 'Lab: Compose Up and a Registry Round Trip'
position: 3
estimated_minutes: 20
source:
  - Docker Command Cheat Sheet.pdf
  - 4855175-docker-cheatsheet-r4v2.pdf (Docker CLI Cheat Sheet)
---

## Why this matters

Two skills from this section, done for real: bring up a service from a
`compose.yaml`, and push and pull an image through a registry.

## Sandbox notes

- Compose's equivalent of `--network host` is `network_mode: host`. This lab's
  nested Docker needs it for the same reason as every other lab here.
- The sandbox has no internet, so you cannot push to Docker Hub. Instead a
  private registry (the official `registry:2` image) runs at `localhost:5000`,
  with no login. Push and pull work exactly as with Hub; only the host differs.
- `docker push`/`pull`/`build` are carried out by the Docker daemon, which
  shares a network with that registry, so `localhost:5000` works directly from
  your terminal.

## Task 1: bring up a service with Compose

```bash
mkdir -p ~/work-compose && cd ~/work-compose
cat > compose.yaml <<'EOF'
services:
  web:
    image: nginx:1.27-alpine
    network_mode: host          # sandbox: instead of ports: ["8080:80"]
    volumes:
      - webdata:/usr/share/nginx/html

volumes:
  webdata:
EOF

docker compose up -d     # creates the volume and the container, starts it
docker compose ps        # web is running
docker compose logs web  # nginx startup lines
```

On a normal machine you would write `ports: ["8080:80"]` instead of
`network_mode: host` and open `http://localhost:8080`.

Check it serves:

```bash
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:80 | head -n 4
```

When you are done (after the task is checked), `docker compose down` stops and
removes it. `docker compose down -v` would also delete the `webdata` volume.

[[lab-task:1]]

## Task 2: push and pull through the registry

```bash
# Name an existing image for the local registry
docker tag alpine:3.20 localhost:5000/myimage:latest

# Upload it
docker push localhost:5000/myimage:latest

# Delete your local copy so the next pull must really download it
docker rmi localhost:5000/myimage:latest

# Download it back
docker pull localhost:5000/myimage:latest
```

Expected end of the pull output:

```
Status: Downloaded newer image for localhost:5000/myimage:latest
```

With Docker Hub the flow is identical, plus a login:
`docker login -u myuser`, `docker tag myimage:latest myuser/myimage:latest`,
`docker push myuser/myimage:latest`.

[[lab-task:2]]

## Remember

- `docker compose up -d` / `ps` / `logs` / `down` is the daily Compose loop.
- Registry flow: tag with the registry host → push → (elsewhere) pull.
