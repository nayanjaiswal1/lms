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
  environment: mindforge/lab-docker-static:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-21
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
      skopeo copy --dest-tls-verify=false oci:/usr/share/lab-static-images/app.oci:app:1.0 docker://127.0.0.1:5050/app:1.0 >/dev/null
      cat > "$D/README.txt" <<'EOT'
    This lab has no Docker daemon. A local registry runs on 127.0.0.1:5050 and holds the
    image app:1.0. Inspect it with: crane manifest|config|blob and skopeo inspect, plus jq.
    Add --insecure to crane commands (plain HTTP).
    EOT
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: layers
    title: Count the layers and the metadata-only steps
    points: 25
    is_stateful: true
    description: |
      The image `app:1.0` is in the local registry on `127.0.0.1:5050`. Inspect its manifest and its config, then write two lines to `/home/labuser/work/day-21/layers.txt`:

      ```
      layers=<number of layers in the manifest>
      metadata-steps=<number of history entries that created no layer>
      ```

      Use `crane manifest --insecure ...`, `crane config --insecure ...` and `jq`.
    verification_script: |
      D=/home/labuser/work/day-21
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
      f=$D/layers.txt
      [ -s "$f" ] || { echo "layers.txt not found: write your two numbers to /home/labuser/work/day-21/layers.txt"; exit 1; }
      R=127.0.0.1:5050/app:1.0
      n=$(crane manifest --insecure $R | jq '.layers|length')
      m=$(crane config --insecure $R | jq '[.history[]|select(.empty_layer==true)]|length')
      t=$(tr -d ' \t' < "$f")
      echo "$t" | grep -qx "layers=$n" || { echo "the line layers=<number> is missing or wrong: count the layers in the manifest, not the history entries"; exit 1; }
      echo "$t" | grep -qx "metadata-steps=$m" || { echo "the line metadata-steps=<number> is missing or wrong: count history entries that created no layer"; exit 1; }
    hint_context: |
      Hint 1: `crane manifest --insecure 127.0.0.1:5050/app:1.0` prints the manifest as JSON; the layers are in `.layers`.
      Hint 2: `crane config --insecure 127.0.0.1:5050/app:1.0` prints the image config; `.history` lists every build step, and steps like ENV or CMD carry `"empty_layer": true`.
      Hint 3: `crane manifest --insecure R | jq '.layers|length'` and `crane config --insecure R | jq '[.history[]|select(.empty_layer==true)]|length'`.
    explanation_context: |
      An image is a stack of layers (tar files addressed by their sha256 digest) plus a config. Only steps that change the filesystem (`ADD`, `COPY`, `RUN`) create a layer; `ENV`, `CMD`, `EXPOSE`, `WORKDIR` only add metadata to the config and a history entry flagged `empty_layer`. So the history is longer than the layer list. The check reads both from the registry and compares them with your numbers.
    solution_script: |
      D=/home/labuser/work/day-21
      R=127.0.0.1:5050/app:1.0
      n=$(crane manifest --insecure $R | jq '.layers|length')
      m=$(crane config --insecure $R | jq '[.history[]|select(.empty_layer==true)]|length')
      printf 'layers=%s\nmetadata-steps=%s\n' "$n" "$m" > $D/layers.txt
  - id_key: big-layer
    title: Find the instruction behind the largest layer
    points: 25
    is_stateful: true
    description: |
      Which build instruction created the largest layer of `app:1.0`? Compare the layer sizes in the manifest with the history entries that did create a layer (in the same order), and write that instruction exactly as it appears in the history to `/home/labuser/work/day-21/big-layer.txt`.
    verification_script: |
      D=/home/labuser/work/day-21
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
      f=$D/big-layer.txt
      [ -s "$f" ] || { echo "big-layer.txt not found"; exit 1; }
      R=127.0.0.1:5050/app:1.0
      want=$(jq -rn --argjson m "$(crane manifest --insecure $R)" --argjson c "$(crane config --insecure $R)" '
        ($m.layers|map(.size)) as $s | ($s|index($s|max)) as $i
        | [$c.history[]|select(.empty_layer!=true)|.created_by][$i]')
      got=$(tr -s ' \t\n' ' ' < "$f" | sed 's/^ //;s/ $//')
      [ "$(echo "$got" | tr A-Z a-z)" = "$(echo "$want" | tr A-Z a-z)" ] || { echo "that is not the instruction that created the largest layer (compare layer sizes in the manifest with the non-empty history entries, in order)"; exit 1; }
    hint_context: |
      Hint 1: The manifest lists layer sizes in bytes (`.layers[].size`); find the biggest and note its position.
      Hint 2: History entries and layers match one to one if you skip the entries with `empty_layer: true`.
      Hint 3: Layer number N is the N-th history entry without `empty_layer`; its `created_by` field is the instruction.
    explanation_context: |
      Layers and non-empty history entries line up in order, which is how tools such as `docker history` and `dive` show you where the size comes from. Knowing which instruction owns the bytes is the first step of shrinking an image (day 24).
    solution_script: |
      D=/home/labuser/work/day-21
      R=127.0.0.1:5050/app:1.0
      jq -rn --argjson m "$(crane manifest --insecure $R)" --argjson c "$(crane config --insecure $R)" '
        ($m.layers|map(.size)) as $s | ($s|index($s|max)) as $i
        | [$c.history[]|select(.empty_layer!=true)|.created_by][$i]' > $D/big-layer.txt
  - id_key: append-layer
    title: Add your own layer on top of app:1.0
    points: 25
    is_stateful: true
    description: |
      Build the image `app:1.1` the daemon-less way: create a tar file with one file `srv/hello.txt` containing the text `hello from day 21`, and append it as a new layer on top of `app:1.0`, pushing the result to the registry as `127.0.0.1:5050/app:1.1`.

      The result must have exactly 4 layers, and the first three must be the unchanged layers of `app:1.0` (same digests).
    verification_script: |
      D=/home/labuser/work/day-21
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
      O=127.0.0.1:5050/app:1.0; N=127.0.0.1:5050/app:1.1
      crane manifest --insecure $N >/tmp/n21.json 2>/dev/null || { echo "app:1.1 is not in the registry yet"; exit 1; }
      crane manifest --insecure $O >/tmp/o21.json
      [ "$(jq '.layers|length' /tmp/n21.json)" = 4 ] || { echo "app:1.1 must have exactly 4 layers (the 3 of app:1.0 plus yours), it has $(jq '.layers|length' /tmp/n21.json)"; exit 1; }
      [ "$(jq -c '.layers[:3]|map(.digest)' /tmp/n21.json)" = "$(jq -c '.layers|map(.digest)' /tmp/o21.json)" ] || { echo "the first 3 layers of app:1.1 must be the layers of app:1.0, unchanged"; exit 1; }
      last=$(jq -r '.layers[3].digest' /tmp/n21.json)
      crane blob --insecure 127.0.0.1:5050/app@$last | zcat -f > /tmp/l21.tar 2>/dev/null
      tar -tf /tmp/l21.tar | sed 's#^\./##' | grep -qx 'srv/hello.txt' || { echo "the new layer must contain the file srv/hello.txt"; exit 1; }
      tar -xOf /tmp/l21.tar --wildcards '*srv/hello.txt' | grep -q 'day 21' || { echo "srv/hello.txt must contain the text: day 21"; exit 1; }
    hint_context: |
      Hint 1: `tar -cf hello.tar srv/hello.txt` builds a layer tarball; the path inside the tar is the path inside the image.
      Hint 2: `crane append --insecure -b BASE -f LAYER.tar -t NEWREF` adds a layer to a base image and pushes it.
      Hint 3: `crane append --insecure -b 127.0.0.1:5050/app:1.0 -f hello.tar -t 127.0.0.1:5050/app:1.1`. `crane tag` would only add a second name for the old image.
    explanation_context: |
      A new layer does not copy the old ones: the manifest of `app:1.1` lists the three digests of `app:1.0` and one more. A registry stores each blob once, so pushing a small change uploads only the new layer. This is exactly what a Dockerfile `COPY` does when you build, minus the daemon.
    solution_script: |
      D=/home/labuser/work/day-21
      rm -rf /tmp/l21 && mkdir -p /tmp/l21/srv && echo "hello from day 21" > /tmp/l21/srv/hello.txt
      tar -cf $D/hello.tar -C /tmp/l21 srv
      crane append --insecure -b 127.0.0.1:5050/app:1.0 -f $D/hello.tar -t 127.0.0.1:5050/app:1.1 >/dev/null
---

This lab has no Docker daemon: it cannot run containers, but an image is only files, and everything about how images are built, stored and shipped can be inspected without one. Today you read an image like a detective: its manifest, its layers and its history, using `crane`, `skopeo` and `jq` against a registry running on `127.0.0.1:5050`. Add `--insecure` to `crane` because the registry speaks plain HTTP. Running containers needs a real daemon and is outside this lab.

## An image is a manifest, a config and layers

A registry stores three kinds of objects. The **manifest** is a small JSON document that lists the **config** blob and the **layer** blobs, each by `sha256` digest and size. The config holds the defaults a container starts with (`Cmd`, `Env`, `User`, `ExposedPorts`, `WorkingDir`) and the build **history**. A layer is a tar file; the container's filesystem is the layers applied in order.

```bash
crane manifest --insecure 127.0.0.1:5050/app:1.0 | jq .
crane config   --insecure 127.0.0.1:5050/app:1.0 | jq '.config, .history'
skopeo inspect --tls-verify=false docker://127.0.0.1:5050/app:1.0
```

Only instructions that change files (`RUN`, `COPY`, `ADD`) produce a layer. `ENV`, `CMD`, `EXPOSE`, `WORKDIR` and `USER` change the config only, so the history has more entries than the manifest has layers. The entries flagged `empty_layer` are those metadata steps.

[[lab-task:1]]

## Size lives in layers

Each layer has a size and a digest. Because layers are immutable and content addressed, two images that share a base share its blobs, and a registry or a host stores them once. The history entry `created_by` tells you which instruction made a layer, which is how you find the step that bloats an image: a `RUN pip install` or `apt-get install` is usually the largest, and a later `rm` cannot shrink it because deleting a file in a new layer only hides it.

```bash
crane manifest --insecure R | jq '.layers[] | {digest, size}'
crane config   --insecure R | jq -r '.history[] | select(.empty_layer != true) | .created_by'
```

[[lab-task:2]]

## Adding a layer

Building an image is stacking: take a base, add a layer, write a new manifest that lists the old layer digests plus the new one. Because the old blobs already exist in the registry, only the new layer is uploaded. `crane append` does exactly this from a tar file, which is what a `COPY` in a Dockerfile boils down to.

```bash
tar -cf hello.tar srv/hello.txt
crane append --insecure -b 127.0.0.1:5050/app:1.0 -f hello.tar -t 127.0.0.1:5050/app:1.1
crane manifest --insecure 127.0.0.1:5050/app:1.1 | jq '.layers | length'
```

A tag such as `1.1` is just a movable label on a manifest; the digest is the real identity (day 25).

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
