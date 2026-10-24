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
  environment: mindforge/lab-docker-static:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-25
    mkdir -p "$D"
    # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
    ensure_reg() {
      mkdir -p "$1"
      printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
      if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
        setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
        for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
      fi
    }
    ensure_reg "$D/.registry"
    if [ ! -e "$D/.seeded" ]; then
      skopeo copy oci:/usr/share/lab-static-images/app.oci:app:1.0 oci:"$D/app.oci":app:1.0 >/dev/null
      python3 - "$D/app2.oci" <<'PY'
    import sys; sys.path.insert(0, "/usr/local/lib/mindforge"); import mkimage
    l1 = {"etc/os-release": 'NAME="TinyOS"\nVERSION_ID="1"\n', "bin/sh": "#!shell\n"}
    l2 = {"srv/requirements.txt": "flask==3.0.3\n" * 40, "usr/lib/pkgs.list": mkimage.noise(60000)}
    mkimage.build(sys.argv[1], "app:2.0", {"config": {"User": "1000", "Cmd": ["python3", "/srv/app.py"], "WorkingDir": "/srv", "ExposedPorts": {"8080/tcp": {}}}},
                  [l1, l2, {"srv/app.py": "print('version 2')\n"}],
                  [("ADD rootfs.tar /", False), ("RUN pip install -r requirements.txt", False), ("COPY app.py /srv", False), ('CMD ["python3","/srv/app.py"]', True)])
    PY
      cat > "$D/README.txt" <<'EOT'
    Two images are ready as OCI layouts: app.oci (tag app:1.0) and app2.oci (tag app:2.0).
    The registry is empty and listens on 127.0.0.1:5050 (plain HTTP).
    Push with: skopeo copy --dest-tls-verify=false oci:app.oci:app:1.0 docker://127.0.0.1:5050/team/app:1.0
    Inspect with crane (add --insecure): ls, digest, manifest, tag.
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: push-tags
    title: Push an image under two tags
    points: 25
    is_stateful: true
    description: |
      Two images are ready as OCI layouts in `/home/labuser/work/day-25`: `app.oci` (tag `app:1.0`) and `app2.oci` (tag `app:2.0`). The registry on `127.0.0.1:5050` is empty.

      Push `app.oci` unchanged to `127.0.0.1:5050/team/app` as the tag `1.0`, and make the tag `latest` point at the same image.
    verification_script: |
      D=/home/labuser/work/day-25
      # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
      ensure_reg() {
        mkdir -p "$1"
        printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
        if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
          setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
          for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
        fi
      }
      ensure_reg "$D/.registry"
      R=127.0.0.1:5050/team/app
      want="sha256:$(skopeo inspect --raw oci:$D/app.oci:app:1.0 | sha256sum | cut -d' ' -f1)"
      a=$(crane digest --insecure $R:1.0 2>/dev/null) || { echo "$R:1.0 is not in the registry yet"; exit 1; }
      b=$(crane digest --insecure $R:latest 2>/dev/null) || { echo "the tag latest does not exist yet"; exit 1; }
      [ "$a" = "$want" ] || { echo "the pushed manifest differs from app.oci: push it unchanged"; exit 1; }
      [ "$a" = "$b" ] || { echo "latest must point at the same manifest as 1.0 (one image, two names)"; exit 1; }
    hint_context: |
      Hint 1: `skopeo copy --dest-tls-verify=false oci:app.oci:app:1.0 docker://127.0.0.1:5050/team/app:1.0` uploads the layers, the config and the manifest.
      Hint 2: A second tag is a second name for the same manifest: `crane tag --insecure SOURCE_REF NEWTAG` adds it without uploading anything.
      Hint 3: `crane ls --insecure 127.0.0.1:5050/team/app` lists tags, `crane digest --insecure ...:1.0` and `...:latest` must print the same value.
    explanation_context: |
      A registry stores blobs by digest and manifests by digest. A tag is only a mutable name that points at a manifest digest, so tagging twice does not copy any data. The check compares the registry's manifest digest with the digest of your layout file, which proves the push was unchanged.
    solution_script: |
      D=/home/labuser/work/day-25
      skopeo copy --dest-tls-verify=false oci:$D/app.oci:app:1.0 docker://127.0.0.1:5050/team/app:1.0 >/dev/null
      crane tag --insecure 127.0.0.1:5050/team/app:1.0 latest
  - id_key: pin-digest
    title: Reference the image by digest in a compose file
    points: 25
    is_stateful: true
    description: |
      Write `/home/labuser/work/day-25/compose.yaml` with one service `web` whose image is `127.0.0.1:5050/team/app` pinned to the **digest** of the `1.0` image (`...@sha256:...`), not to a tag.

      `docker compose config` must accept the file.
    verification_script: |
      D=/home/labuser/work/day-25
      # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
      ensure_reg() {
        mkdir -p "$1"
        printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
        if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
          setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
          for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
        fi
      }
      ensure_reg "$D/.registry"
      R=127.0.0.1:5050/team/app
      d=$(crane digest --insecure $R:1.0 2>/dev/null) || { echo "push app:1.0 first (previous task)"; exit 1; }
      [ -s "$D/compose.yaml" ] || { echo "write /home/labuser/work/day-25/compose.yaml"; exit 1; }
      cfg=$(cd "$D" && docker compose -f compose.yaml config --format json 2>&1) || { echo "docker compose config fails:"; echo "$cfg" | head -4; exit 1; }
      img=$(jq -r '.services.web.image // empty' <<<"$cfg")
      [ -n "$img" ] || { echo "the compose file needs a service named web with an image"; exit 1; }
      [ "$img" = "$R@$d" ] || { echo "service web must reference the image by digest: $R@<digest of 1.0>; got: $img"; exit 1; }
      jq -e '.services|length==1' <<<"$cfg" >/dev/null || { echo "keep only the web service"; exit 1; }
    hint_context: |
      Hint 1: `crane digest --insecure 127.0.0.1:5050/team/app:1.0` prints the digest of the manifest behind the tag.
      Hint 2: An image reference by digest looks like `registry/name@sha256:<64 hex>`.
      Hint 3: services:\n  web:\n    image: 127.0.0.1:5050/team/app@sha256:...
    explanation_context: |
      Tags move: somebody can push a different image to `1.0` tomorrow. A digest is the hash of the manifest, so it names exactly one image forever and a pull verifies it. Pinning by digest gives reproducible deployments; the tag can stay as a comment for humans. `docker compose config` resolves and validates the file without a daemon.
    solution_script: |
      D=/home/labuser/work/day-25
      d=$(crane digest --insecure 127.0.0.1:5050/team/app:1.0)
      printf 'services:\n  web:\n    image: 127.0.0.1:5050/team/app@%s\n' "$d" > $D/compose.yaml
  - id_key: promote
    title: Release 2.0 and keep a rollback tag
    points: 25
    is_stateful: true
    description: |
      Release the new image: push `app2.oci` unchanged as `127.0.0.1:5050/team/app:2.0`, move `latest` to it, and create the tag `stable` on the **old** `1.0` image so a rollback target exists.

      At the end: `2.0` and `latest` share one digest, `1.0` and `stable` share another.
    verification_script: |
      D=/home/labuser/work/day-25
      # local registry (CNCF distribution) on 127.0.0.1:5050; storage under the day's hidden .registry
      ensure_reg() {
        mkdir -p "$1"
        printf 'version: 0.1\nstorage:\n  filesystem:\n    rootdirectory: %s\nhttp:\n  addr: 127.0.0.1:5050\n' "$1" > /tmp/reg.yml
        if ! curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1; then
          setsid nohup registry serve /tmp/reg.yml >/tmp/reg.log 2>&1 </dev/null &
          for i in $(seq 1 40); do curl -sf -m 1 http://127.0.0.1:5050/v2/ >/dev/null 2>&1 && break; sleep 0.25; done
        fi
      }
      ensure_reg "$D/.registry"
      R=127.0.0.1:5050/team/app
      dg() { crane digest --insecure $R:$1 2>/dev/null; }
      v1=$(dg 1.0) || { echo "app:1.0 is missing"; exit 1; }
      v2=$(dg 2.0) || { echo "push app2.oci as the tag 2.0"; exit 1; }
      want="sha256:$(skopeo inspect --raw oci:$D/app2.oci:app:2.0 | sha256sum | cut -d' ' -f1)"
      [ "$v2" = "$want" ] || { echo "2.0 must be app2.oci pushed unchanged"; exit 1; }
      [ "$(dg latest)" = "$v2" ] || { echo "latest must now point at 2.0"; exit 1; }
      [ "$(dg stable)" = "$v1" ] || { echo "create the tag stable on the old release (1.0) so a rollback target exists"; exit 1; }
    hint_context: |
      Hint 1: Pushing the new image works exactly like the first push.
      Hint 2: `crane tag` on an existing tag name moves it to the new target.
      Hint 3: skopeo copy ... oci:app2.oci:app:2.0 docker://R:2.0 ; crane tag --insecure R:2.0 latest ; crane tag --insecure R:1.0 stable
    explanation_context: |
      `latest` is just a tag that the publisher moves; it is not guaranteed to be the newest and a client that pulls it gets whatever it pointed to at that moment. Release processes therefore keep immutable version tags, a moving alias for the current release and a named rollback alias. Rolling back is moving the alias, nothing is rebuilt.
    solution_script: |
      D=/home/labuser/work/day-25
      R=127.0.0.1:5050/team/app
      skopeo copy --dest-tls-verify=false oci:$D/app2.oci:app:2.0 docker://$R:2.0 >/dev/null
      crane tag --insecure $R:2.0 latest
      crane tag --insecure $R:1.0 stable
---

This lab has no Docker daemon, so there is no `docker push`. A real registry (the CNCF `registry` program) runs on `127.0.0.1:5050` and you talk to it with `skopeo` and `crane`, which speak the same registry protocol as the Docker CLI. Add `--insecure` to `crane` and `--dest-tls-verify=false` to `skopeo`, because it uses plain HTTP.

## Registries store blobs and manifests

An image reference reads `registry/repository:tag` or `registry/repository@sha256:digest`. The registry keeps content-addressed **blobs** (layers and configs) and **manifests** that list them. Pushing uploads only the blobs the registry does not already have, then the manifest. A **tag** is a name that points at a manifest and can be moved; the **digest** is the sha256 of the manifest and can never point at anything else.

```bash
skopeo copy --dest-tls-verify=false oci:app.oci:app:1.0 docker://127.0.0.1:5050/team/app:1.0
crane ls --insecure 127.0.0.1:5050/team/app
crane digest --insecure 127.0.0.1:5050/team/app:1.0
crane tag --insecure 127.0.0.1:5050/team/app:1.0 latest
```

[[lab-task:1]]

## Pin by digest

If a deployment says `app:1.0` and someone pushes a different image to that tag, the next pull silently changes what you run. Referencing `app@sha256:...` makes the pull verify the content, so you run exactly what you tested. Compose and Kubernetes manifests accept digest references. A common practice is to keep the tag for readability in a comment and deploy the digest.

```yaml
services:
  web:
    image: 127.0.0.1:5050/team/app@sha256:<digest>
```

`docker compose config` renders and validates the file without a daemon.

[[lab-task:2]]

## Promotion and rollback with tags

Use three kinds of tags. A **version** tag (`1.0`, `2.0`) is never moved. A **channel** tag (`latest`, `stable`) is a pointer you move on purpose. A **rollback** tag names the previous good release. Releasing is "push the new version, move the channel"; rolling back is "move the channel back". Nothing is rebuilt or re-uploaded, which is why it is fast and safe.

```bash
crane tag --insecure R:2.0 latest   # move
crane tag --insecure R:1.0 stable   # keep the old release addressable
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
