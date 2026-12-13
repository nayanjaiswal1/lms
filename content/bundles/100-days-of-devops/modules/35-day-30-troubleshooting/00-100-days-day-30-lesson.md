---
kind: lesson
stable_key: 100-days/day-30/lesson
course: 100-days-of-devops
section: day-30-troubleshooting
section_title: 'Day 30: Docker troubleshooting checklist'
section_position: 35
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 30: Repair a broken Dockerfile, a broken compose file and bad image references'
estimated_minutes: 55
source:
  - original
---

This lab has a real Docker daemon, so troubleshooting works the way it does at work: the builder and the compose engine tell you what is wrong, one problem at a time, and the registry answers when you ask what it holds. Use this lesson as a checklist for the first thing to look at when something does not start.

## The Dockerfile that does not build

When a build fails, work through the instructions in order and track the filesystem. For each `COPY`: does the source exist inside the build context, and is it excluded by `.dockerignore`? Where does it land (the destination is relative to the current `WORKDIR`)? For each `RUN`: are the files it reads already in the image at that line? For `CMD`/`ENTRYPOINT`: is the file it starts in the image, at the path you think? Common culprits are typos, a wrong directory, using a file before copying it, a relative `WORKDIR`, and a port or flag that is simply invalid. `docker build` names the failing step; `docker run --rm -it <image> sh` on the last good layer lets you look around.

```dockerfile
FROM python:3.12-alpine AS base
WORKDIR /app
COPY config/app.conf .
COPY app_src/ .
RUN python -m py_compile main.py
CMD ["python", "main.py"]
```

[[lab-task:1]]

## The compose file that does not load

`docker compose config` is the first step: it validates the model without starting anything and reports the first problem. Fix it and run it again. The usual list: a `depends_on` that names a service that does not exist, a volume or network that is used but not declared at the top level, an invalid `restart` value, a required variable that is not set, and two services publishing the same host port. A `service_healthy` dependency needs a healthcheck on the dependency, or startup waits forever. When `config` is clean, `docker compose up -d`, `docker compose ps` and `docker compose logs <service>` show what only the daemon can tell you.

```bash
docker compose config            # validate and render
docker compose config --services # which services would run
docker compose up -d && docker compose ps
```

[[lab-task:2]]

## Image references that do not resolve

"manifest unknown" or "not found" means the registry has no such tag or digest. Ask the registry what exists: its HTTP API lists tags, and the `Docker-Content-Digest` header of a manifest request resolves a tag to its digest. Compare version tags as versions (`2.10.0` is newer than `2.9.0`; `sort -V` does this), and remember that `latest` is only a label that someone moved. To deploy exactly what you tested, name a version and pin the digest.

```bash
curl -s localhost:5000/v2/svc/tags/list | jq -r '.tags[]' | sort -V
curl -sI -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' localhost:5000/v2/svc/manifests/2.10.0
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d30-q1",
      "type": "mcq",
      "prompt": "docker compose config prints `service \"web\" depends on undefined service \"cachee\"`. What is the right first move?",
      "options": [
        {
          "id": "a",
          "text": "Compare the name with the services section: it is a typo, fix it (or remove the dependency) and run config again"
        },
        {
          "id": "b",
          "text": "Delete the volumes"
        },
        {
          "id": "c",
          "text": "Restart the Docker daemon"
        },
        {
          "id": "d",
          "text": "Add privileged: true"
        }
      ],
      "correct": "a",
      "explanation": "The message names the exact problem. Validate first, change one thing, validate again."
    },
    {
      "id": "d30-q2",
      "type": "mcq",
      "prompt": "Why is `sort` without -V a poor way to find the newest of the tags 2.9.0 and 2.10.0?",
      "options": [
        {
          "id": "a",
          "text": "Text order puts 2.10.0 before 2.9.0; version sort compares the numbers"
        },
        {
          "id": "b",
          "text": "sort removes the dots"
        },
        {
          "id": "c",
          "text": "Tags cannot be sorted"
        },
        {
          "id": "d",
          "text": "2.9.0 is always newer"
        }
      ],
      "correct": "a",
      "explanation": "Compare version parts numerically (sort -V)."
    }
  ]
}
```
