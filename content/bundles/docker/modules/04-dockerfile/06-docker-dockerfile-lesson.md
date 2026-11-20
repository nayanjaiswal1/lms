---
kind: lesson
stable_key: docker/dockerfile/lesson
course: docker
section: dockerfile
section_title: Writing Dockerfiles
section_position: 4
title: 'Lab: Write, Build and Run a Dockerfile'
position: 6
estimated_minutes: 20
source:
  - docker_cheatsheet.pdf (Red Hat CLI & Dockerfile cheat sheet)
---

## Why this matters

You have read how `RUN`, `CMD`, layers and the cache work. Now write a
Dockerfile, build it, and prove the result serves your own page. Each task is
checked automatically.

## The Dockerfile

A custom nginx image that serves a page baked in at build time:

```dockerfile
# Base image: nginx already installed and configured
FROM nginx:1.27-alpine

# Build time: write a custom page into the image (this becomes a layer)
RUN echo "<h1>Built from a Dockerfile</h1>" > /usr/share/nginx/html/index.html

# Documentation: the container listens on 80
EXPOSE 80

# No CMD needed: nginx:1.27-alpine already sets one that starts nginx in the foreground
```

Recall from lesson 1: `RUN` executes **once, at build time**, and its result is
saved in a layer. `CMD`/`ENTRYPOINT` decide what runs **at container start**
and add no files.

## Task 1: write the Dockerfile

The quickest way from a plain shell is a heredoc:

```bash
cd ~/work
cat > Dockerfile <<'EOF'
FROM nginx:1.27-alpine
RUN echo "<h1>Built from a Dockerfile</h1>" > /usr/share/nginx/html/index.html
EXPOSE 80
EOF
cat Dockerfile     # check it
```

[[lab-task:1]]

## Task 2: build the image

```bash
cd ~/work
docker build --network=host -t mysite:latest .
docker history mysite:latest    # your RUN line is the newest layer
```

**Sandbox note:** the `RUN` step starts a temporary build container, and in
this nested sandbox that needs `--network=host`. On a normal machine:
`docker build -t mysite:latest .`

Build it a second time and notice every step says `CACHED` (lesson 4).

[[lab-task:2]]

## Task 3: run it and confirm your page

```bash
# Sandbox: --network host instead of -p (see the Running Containers lab)
docker run -d --name mysite --network host mysite:latest

# Fetch the page from a second --network host container
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:80
```

Expected output:

```
<h1>Built from a Dockerfile</h1>
```

On a normal machine you would run `docker run -d -p 8080:80 mysite` and open
`http://localhost:8080`.

[[lab-task:3]]

## Remember

- Write → build → run → verify is the loop for every image you make.
- `RUN` bakes results into the image; `CMD` is inherited from the base if you do not set one.
- A second identical build is fully `CACHED`.
