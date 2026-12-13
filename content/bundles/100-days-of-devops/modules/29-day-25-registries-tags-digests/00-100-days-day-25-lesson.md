---
kind: lesson
stable_key: 100-days/day-25/lesson
course: 100-days-of-devops
section: day-25-registries-tags-digests
section_title: 'Day 25: Registries, tags and digests'
section_position: 29
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 25: Push, pin and promote images in a registry'
estimated_minutes: 45
source:
  - original
---

## Registries store blobs and manifests

An image reference reads `registry/repository:tag` or `registry/repository@sha256:digest`. The registry keeps content-addressed **blobs** (layers and configs) and **manifests** that list them. Pushing uploads only the blobs the registry does not already have, then the manifest. A **tag** is a name that points at a manifest and can be moved; the **digest** is the sha256 of the manifest and can never point at anything else.

```bash
docker tag app:1.0 localhost:5000/team/app:1.0
docker push localhost:5000/team/app:1.0
curl -s localhost:5000/v2/team/app/tags/list
curl -sI -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json' \
  localhost:5000/v2/team/app/manifests/1.0 | grep -i docker-content-digest
docker tag app:1.0 localhost:5000/team/app:latest && docker push localhost:5000/team/app:latest
```

The registry speaks plain HTTP; `curl` against `/v2/` is how every client talks to it, and the `Docker-Content-Digest` header is the digest of the manifest.

[[lab-task:1]]

## Pin by digest

If a deployment says `app:1.0` and someone pushes a different image to that tag, the next pull silently changes what you run. Referencing `app@sha256:...` makes the pull verify the content, so you run exactly what you tested. Compose and Kubernetes manifests accept digest references. A common practice is to keep the tag for readability in a comment and deploy the digest.

```yaml
services:
  web:
    image: localhost:5000/team/app@sha256:<digest>
```

`docker compose up -d` starts it and `docker compose logs web` shows what the container printed.

[[lab-task:2]]

## Promotion and rollback with tags

Use three kinds of tags. A **version** tag (`1.0`, `2.0`) is never moved. A **channel** tag (`latest`, `stable`) is a pointer you move on purpose. A **rollback** tag names the previous good release. Releasing is "push the new version, move the channel"; rolling back is "move the channel back". Nothing is rebuilt or re-uploaded, which is why it is fast and safe.

```bash
docker tag app:2.0 localhost:5000/team/app:latest && docker push localhost:5000/team/app:latest   # move
docker tag app:1.0 localhost:5000/team/app:stable && docker push localhost:5000/team/app:stable   # keep the old release addressable
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d25-q1",
      "type": "mcq",
      "prompt": "Why is `image: app@sha256:9f1c...` safer than `image: app:1.0` in production?",
      "options": [
        {
          "id": "a",
          "text": "A digest names exactly one manifest and the pull verifies it, while a tag can be moved to another image"
        },
        {
          "id": "b",
          "text": "Digests make the image smaller"
        },
        {
          "id": "c",
          "text": "Tags are not allowed in production registries"
        },
        {
          "id": "d",
          "text": "A digest pulls faster because it skips layers"
        }
      ],
      "correct": "a",
      "explanation": "Content addressing makes the reference immutable. Tags are mutable pointers."
    },
    {
      "id": "d25-q2",
      "type": "mcq",
      "prompt": "You pushed a hotfix and `latest` now points at it, but a host that pulled yesterday still runs the old code. What is the lesson?",
      "options": [
        {
          "id": "a",
          "text": "A tag is a moving pointer resolved at pull time; deployments should reference a version tag or digest and an explicit rollout"
        },
        {
          "id": "b",
          "text": "Registries cache tags for 24 hours"
        },
        {
          "id": "c",
          "text": "latest always means the oldest image"
        },
        {
          "id": "d",
          "text": "Hosts never refresh images"
        }
      ],
      "correct": "a",
      "explanation": "Moving a tag changes what future pulls get, not what is already running."
    }
  ]
}
```
