---
kind: lesson
stable_key: docker/hands-on-examples/lesson
course: docker
section: hands-on-examples
section_title: Capstone
section_position: 9
title: 'Capstone Lab: Two End-to-End Workflows'
estimated_minutes: 25
source:
  - docker_cheatsheet.pdf (Red Hat CLI & Dockerfile cheat sheet)
---

## Why this matters

Real Docker work is never one command. It is a **chain**: write, build, run,
check, inspect. This capstone strings together commands from every section, so
you practise recognising the chain instead of memorising single flags.

## Mental model: the delivery loop

```
 write (Dockerfile / files)  ->  build  ->  run  ->  verify  ->  inspect / debug
          Section 4               4         2,5        2,8           2,8
```

Both examples use `--network host` and check results from a second
`--network host` container, as in every lab of this course (see the Running
Containers lab for why).

## Example 1: build, run and verify your own image

Recall Section 4: a `RUN` step bakes the page into the image; nginx's own `CMD`
starts the server.

```bash
mkdir -p ~/work && cd ~/work
cat > Dockerfile <<'EOF'
FROM nginx:1.27-alpine
RUN echo "<h1>Built from a Dockerfile</h1>" > /usr/share/nginx/html/index.html
EXPOSE 80
EOF

# Build (sandbox: --network=host because of the RUN step)
docker build --network=host -t mysite .

# Run in the background
docker run -d --name mysite --network host mysite

# Verify from a second container
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:80
```

Expected output of the last command:

```
<h1>Built from a Dockerfile</h1>
```

[[lab-task:1]]

## Example 2: a Python web server with a bind mount

Recall Section 5: a bind mount shows your host folder inside the container,
live. `-w` sets the working directory at run time, like `WORKDIR` at build time.

```bash
# Content to serve, on the "host"
mkdir -p ~/work/www
echo "Server is up" > ~/work/www/index.html

# Run python's built-in web server against that folder:
#   --name pythonweb                   readable name                (Section 2)
#   -v ~/work/www:/var/www/html        bind mount host -> container (Section 5)
#   -w /var/www/html                   working directory            (Section 4, WORKDIR)
#   --network host                     sandbox networking
#   python3 -m http.server 8000        the command (replaces the image's CMD)
docker run -d \
  --name pythonweb \
  -v ~/work/www:/var/www/html \
  -w /var/www/html \
  --network host \
  python:3.12-alpine \
  python3 -m http.server 8000

# Verify
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:8000
```

Expected output: `Server is up`.

[[lab-task:2]]

**After the task is checked**, change the file and fetch again. The new text appears without restarting
anything, because the container reads your folder directly:

```bash
echo "Edited live" > ~/work/www/index.html
docker run --rm --network host busybox:1.36 wget -qO- http://127.0.0.1:8000
```

Inspect it with the Section 2 tools:

```bash
docker ps                                          # it is Up
docker logs pythonweb                              # one line per request
docker inspect -f '{{json .Mounts}}' pythonweb     # the bind mount
docker exec -it pythonweb sh                       # look inside; exit to leave
```

## Remember

- Every real workflow is a chain: write → build → run → verify → inspect.
- Bind mounts give live edits without rebuilds: ideal for development, not for shipping.
- Reading a long `docker run` line is easy once you can name each flag's section.
