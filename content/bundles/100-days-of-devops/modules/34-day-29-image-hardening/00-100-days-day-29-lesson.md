---
kind: lesson
stable_key: 100-days/day-29/lesson
course: 100-days-of-devops
section: day-29-image-hardening
section_title: 'Day 29: Image security and hardening'
section_position: 34
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 29: Audit an image, harden a Dockerfile and lock down the runtime'
estimated_minutes: 55
source:
  - original
---

This lab has a real Docker daemon, so you can read images, build them and run them. There is no internet: the images are already on the machine, and the "approved" base image for the second task lives in the lab's own registry on `localhost:5000`.

## Reading an image as an auditor

An image tells you everything about how it will run: `docker image inspect` shows the user, environment, entrypoint and healthcheck, `docker history` shows the steps that built it, and `docker save` gives you the layers as archives you can list with `tar`. Look for four things. The **user**: an empty `User` means root. **Secrets in the environment**: names such as `TOKEN`, `PASSWORD`, `API_KEY`. **Secret files**: `.env`, private keys, certificates inside layers. Deleting a file in a later layer does not remove it from the earlier one. And the **base image**: old or unpinned.

```bash
docker image inspect app:1.0 | jq '.[0].Config | {User, Env}'
docker history --no-trunc app:1.0
docker save app:1.0 -o app.tar && tar -tf app.tar
```

[[lab-task:1]]

## A hardened Dockerfile

Pin the base image by digest (`FROM name@sha256:...`) so the build cannot silently change, and take the digest from an approved list. Create an unprivileged user and switch to it with a **numeric** `USER` so orchestrators can verify it. Use `COPY` rather than `ADD`. Add a `HEALTHCHECK`. Never put secrets in `ENV` or `ARG`: both end up in the image history; pass them at run time (day 28). Keep secret-bearing files out of the context with `.dockerignore` (day 24).

```dockerfile
FROM localhost:5000/base/python@sha256:<approved digest>
RUN adduser -D -H -u 10001 app
COPY --chown=10001:10001 app.py .
USER 10001
```

[[lab-task:2]]

## Runtime controls in Compose

Even a good image can be run badly. The main controls: `cap_drop: [ALL]` (add back only what you need), `read_only: true` plus a `tmpfs` for scratch paths, `security_opt: ["no-new-privileges:true"]`, a non-root `user`, and `pids_limit` and `mem_limit` against runaway processes. Two settings are never acceptable in normal workloads: `privileged: true` and a mounted `/var/run/docker.sock`, because either one gives the container control of the host.

```yaml
services:
  app:
    user: "10001:10001"
    read_only: true
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    tmpfs: ["/tmp"]
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d29-q1",
      "type": "mcq",
      "prompt": "A Dockerfile runs `COPY . .` (which copies .env) and a later step runs `RUN rm .env`. Is the secret gone from the image?",
      "options": [
        {
          "id": "a",
          "text": "No: it stays in the earlier layer and can be extracted; keep it out of the build context instead"
        },
        {
          "id": "b",
          "text": "Yes, rm removes it everywhere"
        },
        {
          "id": "c",
          "text": "Only if the image is squashed by the registry"
        },
        {
          "id": "d",
          "text": "Yes, but only on the next tag"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable; the delete is recorded in a later layer. Use .dockerignore and run-time secrets."
    },
    {
      "id": "d29-q2",
      "type": "mcq",
      "prompt": "Why is mounting /var/run/docker.sock into a container dangerous?",
      "options": [
        {
          "id": "a",
          "text": "Whoever can talk to the socket can start privileged containers and take over the host"
        },
        {
          "id": "b",
          "text": "It slows down networking"
        },
        {
          "id": "c",
          "text": "It disables logging"
        },
        {
          "id": "d",
          "text": "It only exposes read-only metrics"
        }
      ],
      "correct": "a",
      "explanation": "The Docker API is root-equivalent on the host. Treat access to the socket as root."
    }
  ]
}
```
