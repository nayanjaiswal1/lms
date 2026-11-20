---
kind: lesson
stable_key: docker/production/lab-production-image
course: docker
section: production
section_title: Production-Ready Containers
section_position: 7
title: 'Lab: Build and Run a Hardened Image'
position: 4
estimated_minutes: 25
source:
  - docker_cheatsheet.pdf (Red Hat CLI & Dockerfile cheat sheet)
---

## Why this matters

This lab combines the whole section into one image and one `docker run`: a
multi-stage build, a non-root user, a healthcheck, resource limits and a
read-only filesystem. It is the shape of a real production container, at toy size.

## Sandbox note

As in every lab here, containers use `--network host` and the build uses
`--network=host`. Everything else is exactly what you would type on a server.

## The Dockerfile

```dockerfile
# ---- build stage: has apk and a full toolset; thrown away ----
FROM alpine:3.20 AS build
RUN mkdir -p /out && echo "<h1>multi-stage ok</h1>" > /out/index.html

# ---- runtime stage: tiny busybox, only the built file ----
FROM busybox:1.36
COPY --from=build /out /www
# run unprivileged
USER 1000:1000
# >1024, so no root needed to bind
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=2s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/ || exit 1
# exec form, foreground
CMD ["httpd", "-f", "-p", "8080", "-h", "/www"]
```

## Task 1: build it

```bash
mkdir -p ~/work/prod && cd ~/work/prod
# write the Dockerfile above (cat > Dockerfile <<'EOF' ... EOF)
docker build --network=host -t webapp:1.0 .

docker images webapp                                   # a few MB
docker image inspect -f '{{.Config.User}}' webapp:1.0  # 1000:1000
docker history webapp:1.0                              # no apk/alpine layers on top of busybox
```

[[lab-task:1]]

## Task 2: run it hardened and limited

```bash
docker run -d --name webapp --network host \
  --memory 64m --cpus 0.5 \
  --read-only \
  webapp:1.0

docker ps --filter name=webapp     # STATUS: Up ... (health: starting), then (healthy)
docker stats --no-stream webapp    # MEM USAGE / LIMIT shows 64MiB
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:8080
```

Expected output of the last command:

```
<h1>multi-stage ok</h1>
```

If `docker run` prints a warning like *"Your kernel does not support memory
limit capabilities ... Limitation discarded"*, the daemon you are talking to
(some rootless setups) has no cgroup control over memory or CPU, so it ignored
that limit. The check accepts that; on a normal Linux server the limits apply.

Extra credit (not graded): run a second copy with `--cap-drop ALL
--security-opt no-new-privileges:true` on another port and confirm it still serves.

[[lab-task:2]]

## Remember

- Multi-stage + non-root + healthcheck are image properties: check them with `docker image inspect`.
- Limits and read-only are run-time properties: check them in `docker inspect` under `HostConfig`.
- `(healthy)` in `docker ps` is the goal, not just `Up`.
