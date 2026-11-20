---
kind: lesson
stable_key: docker/networking-volumes/lesson
course: docker
section: networking-volumes
section_title: Networking & Storage
section_position: 5
title: 'Lab: Networks and Volumes'
position: 2
estimated_minutes: 15
source:
  - Docker Command Cheat Sheet.pdf
  - docker_cheatsheet.pdf (Red Hat CLI & Dockerfile cheat sheet)
---

## Why this matters

Two hands-on checks for this section: create and inspect a network, and prove
with your own eyes that a named volume outlives the container that wrote to it.

## Sandbox note

This sandbox's Docker daemon runs inside its own nested network, and attaching
containers to a **new** bridge network is not reliable here. So Task 1 checks
that you can create and inspect a network correctly. Try the
"two containers resolve each other by name" demo from lesson 1 on your own
machine. Containers in this lab use `--network host`, as in every lab of this course.

## Task 1: create and inspect a custom network

```bash
docker network create mynetwork
docker network ls                     # mynetwork, driver bridge
docker network inspect mynetwork      # subnet, gateway, Driver: "bridge"
docker network inspect -f '{{.Driver}}' mynetwork   # just: bridge
```

On a normal machine you would then attach containers to it:

```bash
docker run --name myserver-net -d --network mynetwork nginx:1.27-alpine
```

[[lab-task:1]]

## Task 2: prove a named volume survives its container

Recall lesson 2: a named volume lives outside any container.

```bash
# 1. Create the volume
docker volume create mydata

# 2. Write a file into it from a throwaway container (--rm deletes the container afterwards)
docker run --rm --network host -v mydata:/data busybox:1.36 \
  sh -c "echo 'still here' > /data/proof.txt"

# 3. The writing container is gone. Read the file from a brand-new container
docker run --rm --network host -v mydata:/data busybox:1.36 cat /data/proof.txt
```

Expected output of step 3:

```
still here
```

The container that wrote the file no longer exists; the volume kept the data.

For comparison, a bind mount uses a host path instead of a volume name:

```bash
mkdir -p ~/work/myfolder
docker run --name myserver-bind -d --network host \
  -v ~/work/myfolder:/usr/share/nginx/html nginx:1.27-alpine
```

[[lab-task:2]]

## Remember

- `docker network create` / `inspect` / `ls` manage networks.
- Data written to a named volume survives `docker rm` and is visible to the next container that mounts it.
