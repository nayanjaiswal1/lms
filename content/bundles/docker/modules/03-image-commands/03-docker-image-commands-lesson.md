---
kind: lesson
stable_key: docker/image-commands/lesson
course: docker
section: image-commands
section_title: Images & Layers
section_position: 3
title: 'Lab: Build, Tag, Save and Load Images'
position: 3
estimated_minutes: 20
source:
  - Docker Command Cheat Sheet.pdf
  - docker_cheatsheet.pdf (Red Hat CLI & Dockerfile cheat sheet)
  - 4855175-docker-cheatsheet-r4v2.pdf (Docker CLI Cheat Sheet)
---

## Why this matters

This lab practises the image life cycle you just read about: build an image,
give it a second tag, carry it through a tar file, and remove one tag without
losing the image. Each task is checked automatically.

## The image you will use

A minimal Dockerfile. You will learn every instruction properly in Section 4;
for now, read it as "start from Alpine, and by default print a message".

```dockerfile
FROM alpine:3.20
CMD ["echo", "hello from myimage"]
```

## Task 1: build an image

```bash
cd ~/work
printf 'FROM alpine:3.20\nCMD ["echo", "hello from myimage"]\n' > Dockerfile

# Build from the Dockerfile in "." and name (tag) the result myimage:latest
docker build --network=host -t myimage:latest .

docker images myimage            # it is listed
docker history myimage:latest    # its layers (lesson 1)
docker run --rm myimage:latest   # prints: hello from myimage
```

**Sandbox note:** any `RUN` step in a Dockerfile starts a temporary build
container. In this nested sandbox that needs `--network=host`, the same reason
running containers here needs `--network host`. This Dockerfile has no `RUN`,
so the flag is optional here; keep it as a habit in labs. On a normal machine
you would just type `docker build -t myimage:latest .`

Two more build flags worth knowing:

```bash
docker build -t myimage:latest --no-cache .           # ignore the build cache
docker build -t myuser/myimage:1.0 path/to/context    # tag with a namespace, other folder
```

[[lab-task:1]]

## Task 2: add a second tag

Recall lesson 2: a tag is a pointer; `docker tag` makes no copy.

```bash
docker tag myimage:latest myimage:v1
docker images myimage     # two rows, SAME image ID
```

[[lab-task:2]]

## Task 3: save to a file and load it back

Recall lesson 3: `save`/`load` move a whole image (layers + metadata) as a tar file.

```bash
docker save -o ~/work/myimage.tar myimage:latest
ls -lh ~/work/myimage.tar
docker load -i ~/work/myimage.tar     # prints: Loaded image: myimage:latest
```

[[lab-task:3]]

## Task 4: remove one tag, keep the image

```bash
docker rmi myimage:v1          # prints: Untagged: myimage:v1
docker images myimage          # only latest remains, same ID as before
docker image prune             # optional: delete dangling <none> images
```

[[lab-task:4]]

## Remember

- `docker build -t name:tag .` turns a Dockerfile into an image.
- `docker tag` adds a pointer; `docker rmi` removes one. Layers go with the last pointer.
- `docker save`/`docker load` carry an image without a registry.
