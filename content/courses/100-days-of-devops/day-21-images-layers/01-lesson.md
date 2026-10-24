---
kind: lesson
id_key: 100-days/day-21/lesson
course: 100-days-of-devops
section: day-21-images-layers
section_title: "Day 21: Images and layers"
section_position: 25
title: "Day 21: What is inside an image: layers, config and history"
position: 0
estimated_minutes: 40
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-docker-sysbox:27
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-21
    mkdir -p "$D"
    # app:1.0 is built once; which RUN step owns the biggest layer is picked at random
    if ! docker image inspect app:1.0 >/dev/null 2>&1; then
      B=$(mktemp -d)
      big=$((RANDOM % 3))
      for i in 0 1 2; do
        if [ "$i" = "$big" ]; then s[$i]=$((8000000 + RANDOM * 20)); else s[$i]=$((200000 + RANDOM * 20)); fi
      done
      printf 'listen=8080\nmode=production\n' > "$B/app.conf"
      cat > "$B/Dockerfile" <<EOT
    FROM busybox:1.36
    COPY app.conf /opt/app/app.conf
    RUN head -c ${s[0]} /dev/zero | tr '\0' a > /opt/app/cache.dat
    ENV APP_ENV=production
    RUN head -c ${s[1]} /dev/zero | tr '\0' b > /opt/app/assets.dat
    EXPOSE 8080
    RUN head -c ${s[2]} /dev/zero | tr '\0' c > /opt/app/data.dat
    CMD ["sh", "-c", "echo app 1.0; sleep 3600"]
    EOT
      docker build -q -t app:1.0 "$B" >/dev/null
      rm -rf "$B"
    fi
    echo "The image app:1.0 is in this lab's Docker daemon. Inspect it with docker image inspect and docker history." > "$D/README.txt"
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: layers
    title: Count the layers and the metadata-only steps
    points: 25
    is_stateful: true
    description: |
      The image `app:1.0` is already in this lab's Docker daemon. Inspect its layer list and its history, then write two lines to `/home/labuser/work/day-21/layers.txt`:

      ```
      layers=<number of layers in the image>
      metadata-steps=<number of history entries that created no layer>
      ```

      Use `docker image inspect app:1.0` (look at `RootFS`), `docker history app:1.0` and `jq`.
    verification_script: |
      D=/home/labuser/work/day-21
      f=$D/layers.txt
      [ -s "$f" ] || { echo "layers.txt not found: write your two numbers to /home/labuser/work/day-21/layers.txt"; exit 1; }
      docker image inspect app:1.0 >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
      n=$(docker image inspect app:1.0 --format '{{len .RootFS.Layers}}')
      h=$(docker history -q app:1.0 | wc -l)
      m=$((h - n))
      t=$(tr -d ' \t' < "$f")
      echo "$t" | grep -qx "layers=$n" || { echo "the line layers=<number> is missing or wrong: count the entries of RootFS.Layers, not the history lines"; exit 1; }
      echo "$t" | grep -qx "metadata-steps=$m" || { echo "the line metadata-steps=<number> is missing or wrong: count the history entries that did not create a layer"; exit 1; }
    hint_context: |
      Hint 1: `docker image inspect app:1.0 --format '{{json .RootFS.Layers}}'` prints the list of layer digests; count them with `jq length`.
      Hint 2: `docker history app:1.0` lists every build step; steps like ENV, EXPOSE or CMD have size `0B` and created no layer.
      Hint 3: metadata steps = (number of lines of `docker history -q app:1.0`) minus (number of layers).
    explanation_context: |
      An image is a stack of layers (tar files addressed by their sha256 digest) plus a config. Only steps that change the filesystem (`COPY`, `ADD`, `RUN` that writes files) create a layer; `ENV`, `CMD`, `EXPOSE`, `LABEL` only add metadata to the config and a history entry of size 0. So the history is longer than the layer list. The check asks the daemon for both and compares them with your numbers.
    solution_script: |
      D=/home/labuser/work/day-21
      n=$(docker image inspect app:1.0 --format '{{len .RootFS.Layers}}')
      h=$(docker history -q app:1.0 | wc -l)
      printf 'layers=%s\nmetadata-steps=%s\n' "$n" "$((h - n))" > $D/layers.txt
  - id_key: big-layer
    title: Find the instruction behind the largest layer
    points: 25
    is_stateful: true
    description: |
      Which build instruction created the largest layer of `app:1.0`? Read the sizes in `docker history --no-trunc --human=false app:1.0` and write that instruction, as the history shows it, to `/home/labuser/work/day-21/big-layer.txt`.
    verification_script: |
      D=/home/labuser/work/day-21
      f=$D/big-layer.txt
      [ -s "$f" ] || { echo "big-layer.txt not found"; exit 1; }
      docker image inspect app:1.0 >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
      norm() { sed -E 's/ *# buildkit *$//; s#^RUN /bin/sh -c #RUN #' | tr -s ' \t\n' ' ' | sed 's/^ //;s/ $//' | tr A-Z a-z; }
      want=$(docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0 | sort -t'|' -k1,1nr | head -1 | cut -d'|' -f2- | norm)
      got=$(norm < "$f")
      [ "$got" = "$want" ] || { echo "that is not the instruction that created the largest layer (compare the sizes in docker history --no-trunc --human=false app:1.0)"; exit 1; }
    hint_context: |
      Hint 1: `docker history --no-trunc --human=false app:1.0` prints each step with its size in bytes and the full instruction.
      Hint 2: Look at the SIZE column; the biggest number is the layer you want. The newest step is on top.
      Hint 3: `docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0 | sort -t'|' -k1,1nr | head -1`
    explanation_context: |
      `docker history` shows, for every layer, the instruction that made it and how many bytes it added. Knowing which instruction owns the bytes is the first step of shrinking an image (day 24). The lab picks the heavy step at random, so a remembered answer would not work.
    solution_script: |
      D=/home/labuser/work/day-21
      docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0 | sort -t'|' -k1,1nr | head -1 | cut -d'|' -f2- > $D/big-layer.txt
  - id_key: append-layer
    title: Add your own layer on top of app:1.0
    points: 25
    is_stateful: true
    description: |
      Build the image `app:1.1` on top of `app:1.0`: add one file `/srv/hello.txt` containing the text `hello from day 21` (a two-line Dockerfile with `FROM` and `COPY` is enough; keep it anywhere under `/home/labuser/work/day-21`).

      The result must have exactly one more layer than `app:1.0`, and the layers of `app:1.0` must be unchanged (same digests).
    verification_script: |
      O=app:1.0; N=app:1.1
      docker image inspect $N >/dev/null 2>&1 || { echo "the image app:1.1 does not exist yet: build it with docker build -t app:1.1 ..."; exit 1; }
      docker image inspect $O >/dev/null 2>&1 || { echo "the image app:1.0 is gone: restart the lab to get it back"; exit 1; }
      ol=$(docker image inspect $O --format '{{json .RootFS.Layers}}')
      nl=$(docker image inspect $N --format '{{json .RootFS.Layers}}')
      [ "$(echo "$nl" | jq length)" = "$(( $(echo "$ol" | jq length) + 1 ))" ] || { echo "app:1.1 must have exactly one more layer than app:1.0, it has $(echo "$nl" | jq length) layers and app:1.0 has $(echo "$ol" | jq length)"; exit 1; }
      [ "$(echo "$nl" | jq -c '.[:-1]')" = "$(echo "$ol" | jq -c .)" ] || { echo "the layers of app:1.0 must be the first layers of app:1.1, unchanged"; exit 1; }
      out=$(docker run --rm --entrypoint cat $N /srv/hello.txt 2>/dev/null) || { echo "the file /srv/hello.txt is missing in app:1.1"; exit 1; }
      [ "$out" = "hello from day 21" ] || { echo "/srv/hello.txt must contain exactly: hello from day 21"; exit 1; }
    hint_context: |
      Hint 1: Write a Dockerfile that starts with `FROM app:1.0` and copies a file with `COPY`; build it with `docker build -t app:1.1 .`.
      Hint 2: Create the file first: `echo "hello from day 21" > hello.txt`, then `COPY hello.txt /srv/hello.txt`.
      Hint 3: `docker tag app:1.0 app:1.1` only adds a second name for the same image and adds no layer. Compare `docker image inspect --format '{{len .RootFS.Layers}}'` for both tags.
    explanation_context: |
      A new layer does not copy the old ones: the layer list of `app:1.1` holds the digests of `app:1.0` plus one more, and the daemon (and a registry) store each layer once. This is exactly what a Dockerfile `COPY` does when you build. A tag such as `1.1` is just a movable label on an image; the layers and the config are its real identity (day 25).
    solution_script: |
      D=/home/labuser/work/day-21
      mkdir -p $D/v11 && cd $D/v11
      echo "hello from day 21" > hello.txt
      printf 'FROM app:1.0\nCOPY hello.txt /srv/hello.txt\n' > Dockerfile
      docker rmi app:1.1 >/dev/null 2>&1 || true
      docker build -q -t app:1.1 . >/dev/null
---

Today you read an image like a detective. This lab has a real Docker daemon with an image `app:1.0` already built into it. An image is only files plus a config, and `docker image inspect`, `docker history` and `docker save` show all of it: the layers, the config and the build history.

## An image is a config and a stack of layers

An image consists of three kinds of objects. The **config** holds the defaults a container starts with (`Cmd`, `Env`, `User`, `ExposedPorts`, `WorkingDir`) and the build **history**. A **layer** is a tar file with filesystem changes; the container's filesystem is the layers applied in order, each identified by a `sha256` digest. A **manifest** lists the config and the layers; you meet it when you export or push an image.

```bash
docker image inspect app:1.0 | jq '.[0].Config'
docker image inspect app:1.0 | jq '.[0].RootFS.Layers'
docker history app:1.0
docker save app:1.0 | tar -tv        # manifest.json, the config and one tarball per layer
```

Only instructions that change files (`RUN`, `COPY`, `ADD`) produce a layer. `ENV`, `CMD`, `EXPOSE`, `LABEL` and `USER` change the config only, so the history has more entries than the image has layers. In `docker history` those metadata steps show size `0B`.

[[lab-task:1]]

## Size lives in layers

Each layer has a size and a digest. Because layers are immutable and content addressed, two images that share a base share its layers, and the daemon and a registry store them once. The history column `CREATED BY` tells you which instruction made a layer, which is how you find the step that bloats an image: a package or dependency install is usually the largest, and a later `rm` cannot shrink it because deleting a file in a new layer only hides it.

```bash
docker history --no-trunc --human=false app:1.0
docker history --no-trunc --human=false --format '{{.Size}}|{{.CreatedBy}}' app:1.0
```

[[lab-task:2]]

## Adding a layer

Building an image is stacking: take a base, add a layer, write a new config that lists the old layer digests plus the new one. Because the old layers already exist in the daemon, only the new layer is stored. A `COPY` in a Dockerfile boils down to exactly this.

```bash
printf 'FROM app:1.0\nCOPY hello.txt /srv/hello.txt\n' > Dockerfile
docker build -t app:1.1 .
docker image inspect app:1.1 --format '{{len .RootFS.Layers}}'
```

Names are only labels: `docker tag app:1.0 app:1.1` would give the same image two names without adding a layer.

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d21-q1",
      "type": "mcq",
      "prompt": "A Dockerfile has 12 instructions, 4 of them RUN, COPY or ADD. How many layers does the image most likely have?",
      "options": [
        {
          "id": "a",
          "text": "4: only filesystem-changing instructions create layers"
        },
        {
          "id": "b",
          "text": "12: every instruction makes a layer"
        },
        {
          "id": "c",
          "text": "1: Docker squashes everything"
        },
        {
          "id": "d",
          "text": "8: the metadata ones"
        }
      ],
      "correct": "a",
      "explanation": "ENV, CMD, EXPOSE, WORKDIR, USER and similar only change the config. They show up in the history but add no layer."
    },
    {
      "id": "d21-q2",
      "type": "mcq",
      "prompt": "A RUN step downloads a 200 MB archive, and a later RUN step deletes it. Why is the image still 200 MB bigger?",
      "options": [
        {
          "id": "a",
          "text": "The first layer still contains the file; the delete only hides it in a layer above"
        },
        {
          "id": "b",
          "text": "Deleting files is not allowed in images"
        },
        {
          "id": "c",
          "text": "The registry never compresses layers"
        },
        {
          "id": "d",
          "text": "The history keeps a copy outside the layers"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable. Download, use and delete inside one RUN (or in a build stage you throw away) so the bytes never land in a kept layer."
    }
  ]
}
```
