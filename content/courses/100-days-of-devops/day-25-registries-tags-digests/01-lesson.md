---
kind: lesson
id_key: 100-days/day-25/lesson
course: 100-days-of-devops
section: day-25-registries-tags-digests
section_title: "Day 25: Registries, tags and digests"
section_position: 29
title: "Day 25: Push, pin and promote images in a registry"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-25
    mkdir -p "$D/app1" "$D/app2"
    if [ ! -e "$D/.seeded" ]; then
      for v in 1 2; do
        printf 'FROM busybox:1.36\nENV APP_VERSION=%s.0\nCMD ["sh","-c","echo app version $APP_VERSION; exec sleep 3600"]\n' "$v" > "$D/app$v/Dockerfile"
      done
      cat > "$D/README.txt" <<'EOT'
    Two images are built and ready locally: app:1.0 and app:2.0.
    A registry (registry:2) listens on localhost:5000 over plain HTTP and is empty.
    Push with docker tag + docker push, inspect it with its HTTP API:
        curl -s localhost:5000/v2/_catalog
        curl -s localhost:5000/v2/team/app/tags/list
    EOT
      touch "$D/.seeded"
    fi
    for v in 1.0 2.0; do
      docker image inspect "app:$v" >/dev/null 2>&1 || docker build -q -t "app:$v" "$D/app${v%%.*}" >/dev/null 2>&1
    done
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: push-tags
    title: Push an image under two tags
    points: 25
    is_stateful: true
    verify_timeout_seconds: 30
    description: |
      Two images are built locally in this lab: `app:1.0` and `app:2.0` (`docker images app`). The registry on `localhost:5000` is empty (`curl -s localhost:5000/v2/_catalog`).

      Push the local image `app:1.0`, unchanged, to `localhost:5000/team/app` as the tag `1.0`, and make the tag `latest` point at the same image.
    verification_script: |
      D=/home/labuser/work/day-25
      R=localhost:5000; N=team/app
      ACC='Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
      dg() { curl -sI -H "$ACC" "http://$R/v2/$N/manifests/$1" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}'; }
      cf() { curl -s -H "$ACC" "http://$R/v2/$N/manifests/$1" | jq -r '.config.digest // empty'; }
      a=$(dg 1.0); [ -n "$a" ] || { echo "$R/$N:1.0 is not in the registry yet"; exit 1; }
      b=$(dg latest); [ -n "$b" ] || { echo "the tag latest does not exist yet"; exit 1; }
      [ "$(cf 1.0)" = "$(docker image inspect app:1.0 --format '{{.Id}}')" ] || { echo "the image behind 1.0 is not the local app:1.0: push app:1.0 unchanged"; exit 1; }
      [ "$a" = "$b" ] || { echo "latest must point at the same manifest as 1.0 (one image, two names)"; exit 1; }
    hint_context: |
      Hint 1: A push needs the registry in the image name: `docker tag app:1.0 localhost:5000/team/app:1.0`, then `docker push localhost:5000/team/app:1.0`.
      Hint 2: A second tag is a second name for the same image: tag the same local image again as `localhost:5000/team/app:latest` and push it. The layers are already there, so almost nothing is uploaded.
      Hint 3: `curl -s localhost:5000/v2/team/app/tags/list` lists the tags; the `Docker-Content-Digest` header of `curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/team/app/manifests/1.0` and of `.../latest` must be equal.
    explanation_context: |
      A registry stores blobs by digest and manifests by digest. A tag is only a mutable name that points at a manifest digest, so tagging twice does not copy any data. The check asks the registry's HTTP API for the manifests and compares the image config behind `1.0` with the local `app:1.0`, which proves the push was unchanged; pushing `app:2.0` under the name `1.0` would not pass.
    solution_script: |
      R=localhost:5000/team/app
      docker tag app:1.0 $R:1.0
      docker tag app:1.0 $R:latest
      docker push -q $R:1.0 >/dev/null
      docker push -q $R:latest >/dev/null
  - id_key: pin-digest
    title: Reference the image by digest in a compose file
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      Write `/home/labuser/work/day-25/compose.yaml` with one service `web` whose image is `localhost:5000/team/app` pinned to the **digest** of the `1.0` image in the registry (`...@sha256:...`), not to a tag.

      `docker compose up -d` must start it, and `docker compose logs web` must print `app version 1.0`. Stop it again with `docker compose down`.
    verification_script: |
      D=/home/labuser/work/day-25
      R=localhost:5000; N=team/app
      ACC='Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
      d=$(curl -sI -H "$ACC" "http://$R/v2/$N/manifests/1.0" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
      [ -n "$d" ] || { echo "push app:1.0 first (previous task)"; exit 1; }
      [ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-25/compose.yaml"; exit 1; }
      cd "$D"
      cfg=$(docker compose -f compose.yaml config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      img=$(jq -r '.services.web.image // empty' <<<"$cfg")
      [ -n "$img" ] || { echo "the compose file needs a service named web with an image"; exit 1; }
      [ "$img" = "$R/$N@$d" ] || { echo "service web must reference the image by digest: $R/$N@<digest of 1.0>; got: $img"; exit 1; }
      jq -e '.services|length==1' <<<"$cfg" >/dev/null || { echo "keep only the web service"; exit 1; }
      P=mf25-pin; trap 'docker compose -p $P -f "$D/compose.yaml" down -t 0 >/dev/null 2>&1' EXIT
      docker compose -p $P -f compose.yaml up -d >/dev/null 2>&1 || { echo "docker compose up fails for this file"; exit 1; }
      cid=$(docker compose -p $P -f compose.yaml ps -q web)
      [ -n "$cid" ] || { echo "the web container is not running"; exit 1; }
      [ "$(docker inspect "$cid" --format '{{.Image}}')" = "$(docker image inspect app:1.0 --format '{{.Id}}')" ] || { echo "the running container is not the 1.0 image"; exit 1; }
      for i in 1 2 3 4 5 6 7 8; do docker logs "$cid" 2>&1 | grep -q 'app version 1.0' && exit 0; sleep 0.5; done
      echo "the container did not print app version 1.0"; exit 1
    hint_context: |
      Hint 1: The digest of the manifest behind a tag is the `Docker-Content-Digest` header of `curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/team/app/manifests/1.0`. `docker images --digests` shows it too.
      Hint 2: An image reference by digest looks like `registry/name@sha256:<64 hex>`.
      Hint 3: services:\n  web:\n    image: localhost:5000/team/app@sha256:...
    explanation_context: |
      Tags move: somebody can push a different image to `1.0` tomorrow. A digest is the hash of the manifest, so it names exactly one image forever and a pull verifies it. Pinning by digest gives reproducible deployments; the tag can stay as a comment for humans. The check starts your file under a throwaway project name and looks at the container the daemon really ran.
    solution_script: |
      D=/home/labuser/work/day-25
      d=$(curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' localhost:5000/v2/team/app/manifests/1.0 | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}')
      printf 'services:\n  web:\n    image: localhost:5000/team/app@%s\n' "$d" > $D/compose.yaml
  - id_key: promote
    title: Release 2.0 and keep a rollback tag
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      Release the new image: push the local `app:2.0` unchanged as `localhost:5000/team/app:2.0`, move `latest` to it, and create the tag `stable` on the **old** `1.0` image so a rollback target exists.

      At the end: `2.0` and `latest` share one digest, `1.0` and `stable` share another.
    verification_script: |
      R=localhost:5000; N=team/app
      ACC='Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json'
      dg() { curl -sI -H "$ACC" "http://$R/v2/$N/manifests/$1" | tr -d '\r' | awk -F': ' 'tolower($1)=="docker-content-digest"{print $2}'; }
      cf() { curl -s -H "$ACC" "http://$R/v2/$N/manifests/$1" | jq -r '.config.digest // empty'; }
      v1=$(dg 1.0); [ -n "$v1" ] || { echo "$N:1.0 is missing"; exit 1; }
      v2=$(dg 2.0); [ -n "$v2" ] || { echo "push app:2.0 as the tag 2.0"; exit 1; }
      [ "$(cf 2.0)" = "$(docker image inspect app:2.0 --format '{{.Id}}')" ] || { echo "2.0 must be the local app:2.0 pushed unchanged"; exit 1; }
      [ "$(cf 1.0)" = "$(docker image inspect app:1.0 --format '{{.Id}}')" ] || { echo "1.0 must still be the original app:1.0"; exit 1; }
      [ "$v1" != "$v2" ] || { echo "1.0 and 2.0 must be two different images"; exit 1; }
      [ "$(dg latest)" = "$v2" ] || { echo "latest must now point at 2.0"; exit 1; }
      [ "$(dg stable)" = "$v1" ] || { echo "create the tag stable on the old release (1.0) so a rollback target exists"; exit 1; }
      pulled=$(docker pull $R/$N:stable 2>&1 | awk '/^Digest:/{print $2}')
      [ "$pulled" = "$v1" ] || { echo "docker pull of the tag stable does not return the 1.0 manifest"; exit 1; }
    hint_context: |
      Hint 1: Pushing the new image works exactly like the first push: tag it with the registry name, then `docker push`.
      Hint 2: Moving a tag is pushing it again from another image: tag the local `app:2.0` as `localhost:5000/team/app:latest` and push, and the registry now points `latest` at 2.0.
      Hint 3: docker tag app:2.0 R:2.0 ; docker tag app:2.0 R:latest ; docker tag app:1.0 R:stable ; push all three (R is localhost:5000/team/app)
    explanation_context: |
      `latest` is just a tag that the publisher moves; it is not guaranteed to be the newest and a client that pulls it gets whatever it pointed to at that moment. Release processes therefore keep immutable version tags, a moving alias for the current release and a named rollback alias. Rolling back is moving the alias, nothing is rebuilt. The check reads the registry's manifests and then pulls `stable` through the daemon, so it only passes when the registry really serves that image.
    solution_script: |
      R=localhost:5000/team/app
      docker tag app:2.0 $R:2.0
      docker tag app:2.0 $R:latest
      docker tag app:1.0 $R:stable
      docker push -q $R:2.0 >/dev/null
      docker push -q $R:latest >/dev/null
      docker push -q $R:stable >/dev/null
---

This lab runs a real Docker daemon and a real registry (`registry:2`) on `localhost:5000`. Docker trusts `localhost` registries over plain HTTP, so `docker push` and `docker pull` just work. Two images, `app:1.0` and `app:2.0`, are already built; there is no internet, so everything you push comes from this machine.

## Registries store blobs and manifests

An image reference reads `registry/repository:tag` or `registry/repository@sha256:digest`. The registry keeps content-addressed **blobs** (layers and configs) and **manifests** that list them. Pushing uploads only the blobs the registry does not already have, then the manifest. A **tag** is a name that points at a manifest and can be moved; the **digest** is the sha256 of the manifest and can never point at anything else.

```bash
docker tag app:1.0 localhost:5000/team/app:1.0
docker push localhost:5000/team/app:1.0
curl -s localhost:5000/v2/team/app/tags/list
curl -sI -H 'Accept: application/vnd.docker.distribution.manifest.v2+json' \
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
