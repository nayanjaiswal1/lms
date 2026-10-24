---
kind: lesson
id_key: 100-days/day-24/lesson
course: 100-days-of-devops
section: day-24-dockerignore-size
section_title: "Day 24: .dockerignore and image size"
section_position: 28
title: "Day 24: Control the build context and keep layers lean"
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
    D=/home/labuser/work/day-24
    mkdir -p "$D"
    mk() { mkdir -p "$(dirname "$D/$1")"; printf '%s\n' "${2:-x}" > "$D/$1"; }
    probe_df() { printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n'; }
    if [ ! -e "$D/.seeded" ]; then
      for f in requirements.txt app.py src/main.py src/util.py .git/config .git/HEAD node_modules/lib/index.js node_modules/.bin/tool \
               logs/app.log logs/old.log .env .env.example README.md docs/guide.md tmp/cache.bin __pycache__/app.pyc src/__pycache__/main.pyc; do mk "ctx/$f"; done
      for f in requirements.txt src/main.py src/pkg/util.py .git/config tests/test_main.py README.md notes.txt secrets.env; do mk "ctx2/$f"; done
      probe_df > "$D/ctx/Dockerfile"
      probe_df > "$D/ctx2/Dockerfile"
      mkdir -p "$D/size"
      cat > "$D/size/Dockerfile" <<'EOT'
    FROM alpine:3.20
    RUN mkdir -p /tmp/src /opt/tool
    RUN dd if=/dev/zero of=/tmp/src/tool.bin bs=1000000 count=15 2>/dev/null
    RUN tar -czf /tmp/tool.tgz -C /tmp/src tool.bin
    RUN tar -xzf /tmp/tool.tgz -C /opt/tool
    RUN rm -rf /tmp/src /tmp/tool.tgz
    EOT
      cat > "$D/README.txt" <<'EOT'
    ctx/ and ctx2/ are build contexts whose Dockerfile copies the whole context into /ctx and lists it:
        docker build -t ctx-check ctx && docker run --rm ctx-check
    size/ holds a Dockerfile whose image is much bigger than its content.
    EOT
      touch "$D/.seeded"
    fi
    chown -R labuser:labuser "$D"
  tasks:
  - id_key: deny-list
    title: Write a .dockerignore that removes the junk and keeps what the build needs
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      `/home/labuser/work/day-24/ctx` is a build context. Its Dockerfile copies the whole context into the image, so the image shows exactly what the builder sent: run `docker build -t ctx-check ctx && docker run --rm ctx-check` in `/home/labuser/work/day-24` to list it. Create `ctx/.dockerignore` so that the image contains only: `Dockerfile`, `.dockerignore`, `requirements.txt`, `app.py`, `src/main.py`, `src/util.py`, `.env.example` and `README.md`.

      Everything else (`.git`, `node_modules`, logs, `tmp`, `.env`, compiled caches in any directory, and all other Markdown files such as `docs/guide.md`) must be ignored, also in directories that do not exist yet.
    verification_script: |
      D=/home/labuser/work/day-24
      [ -f "$D/ctx/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx/.dockerignore"; exit 1; }
      T=$(mktemp -d); tag=mf24-deny-$$
      trap 'rm -rf "$T"; docker rmi -f "$tag" >/dev/null 2>&1' EXIT
      mkdir -p "$T/c" "$T/p"
      cp -a "$D/ctx/." "$T/c/"
      # files the student never saw: junk in directories that do not exist in the lab context
      mkdir -p "$T/c/pkg/__pycache__" "$T/c/docs/deep"
      echo x > "$T/c/pkg/__pycache__/z.pyc"; echo x > "$T/c/docs/deep/more.md"; echo x > "$T/c/CHANGELOG.md"
      printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n' > "$T/p/Dockerfile"
      docker build -q -t "$tag" -f "$T/p/Dockerfile" "$T/c" >/dev/null 2>&1 || { echo "docker build of ctx fails"; exit 1; }
      got=$(docker run --rm "$tag" | sed 's#^/ctx/##' | sort)
      want=$(printf '%s\n' Dockerfile .dockerignore requirements.txt app.py src/main.py src/util.py .env.example README.md | sort)
      extra=$(comm -23 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
      missing=$(comm -13 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
      [ -z "$extra" ] || { echo "these files still reach the image but should not: $extra"; exit 1; }
      [ -z "$missing" ] || { echo "these files no longer reach the image but the build needs them: $missing"; exit 1; }
    hint_context: |
      Hint 1: Build and run `ctx-check` again after each edit: the builder applies `.dockerignore` before `COPY` sees anything. `.dockerignore` lives in the context root and patterns are relative to it.
      Hint 2: `*.md` only matches in the root; use `**/*.md` for every directory, and `**/__pycache__` for caches at any depth. A line starting with `!` re-includes something, and the last matching line wins.
      Hint 3: .git / node_modules / logs / tmp / .env / **/__pycache__ / **/*.md / !README.md
    explanation_context: |
      The build context is everything the client sends to the builder before the first instruction runs. A large context makes every build slow, and anything in it can be copied into the image by a careless `COPY . .`, including `.git` history and `.env` secrets. `.dockerignore` filters the context. Patterns are relative to the root (so `*.md` does not reach `docs/`), `**` crosses directories, and `!` makes exceptions in order. The check builds a copy of your context plus files you never saw and reads the image the real builder produced, so only a pattern that works generally passes; deleting today's junk does not.
    solution_script: |
      cat > /home/labuser/work/day-24/ctx/.dockerignore <<'EOT'
      .git
      node_modules
      logs
      tmp
      .env
      **/__pycache__
      **/*.md
      !README.md
      EOT
  - id_key: slim-layers
    title: Fix a Dockerfile that stores the same files in several layers
    points: 25
    is_stateful: true
    verify_timeout_seconds: 90
    description: |
      `/home/labuser/work/day-24/size/Dockerfile` makes a 15 MB file, packs it into an archive, unpacks it into `/opt/tool` and deletes the leftovers, each in its own layer. The deletes save nothing. Build it (`docker build -t slim size`) and compare `docker images slim` with the 15 MB of real content, then look at `docker history slim`. (The `dd` line stands in for a download: the lab has no internet.)

      Rewrite the Dockerfile so that the image still starts `FROM alpine:3.20` and still holds `/opt/tool/tool.bin` (the same 15,000,000 bytes), but `/tmp` stays empty and the image is no bigger than the base plus that one file. The temporary files must never reach a layer.

      `hadolint --failure-threshold info size/Dockerfile` must also pass.
    verification_script: |
      D=/home/labuser/work/day-24; F=$D/size/Dockerfile
      out=$(hadolint --no-color --failure-threshold info "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      tag=mf24-slim-$$; trap 'docker rmi -f "$tag" >/dev/null 2>&1' EXIT
      docker build -q -t "$tag" -f "$F" "$D/size" >/dev/null 2>&1 || { echo "docker build of size/ fails"; exit 1; }
      base=$(docker image inspect alpine:3.20 --format '{{.Size}}'); sz=$(docker image inspect "$tag" --format '{{.Size}}')
      limit=$((base + 15000000 + 2000000))
      [ "$sz" -le "$limit" ] || { echo "the image is $((sz/1000000)) MB, expected at most $((limit/1000000)) MB: temporary files are still stored in a layer (see docker history)"; exit 1; }
      info=$(docker run --rm --entrypoint sh "$tag" -c 'cat /etc/alpine-release; stat -c %s /opt/tool/tool.bin; ls -A /tmp | wc -l; sha256sum < /opt/tool/tool.bin' 2>&1) || { echo "cannot read /opt/tool/tool.bin in the image"; exit 1; }
      echo "$info" | sed -n 1p | grep -q '^3\.20' || { echo "keep FROM alpine:3.20"; exit 1; }
      [ "$(echo "$info" | sed -n 2p)" = 15000000 ] || { echo "/opt/tool/tool.bin must be the 15,000,000 byte file"; exit 1; }
      [ "$(echo "$info" | sed -n 3p)" = 0 ] || { echo "/tmp must be empty in the image"; exit 1; }
      [ "$(echo "$info" | sed -n 4p | cut -d' ' -f1)" = "$(head -c 15000000 /dev/zero | sha256sum | cut -d' ' -f1)" ] || { echo "/opt/tool/tool.bin has the wrong content"; exit 1; }
    hint_context: |
      Hint 1: A file deleted in a later layer is still stored in the earlier one (day 21). Cleanup only saves space inside the same `RUN`.
      Hint 2: Chain the commands with `&&` and a trailing backslash so one `RUN` holds the whole sequence, including the `rm`. hadolint also dislikes several `RUN` lines in a row.
      Hint 3: RUN mkdir -p /tmp/src /opt/tool && dd ... && tar -czf ... && tar -xzf ... && rm -rf /tmp/src /tmp/tool.tgz
    explanation_context: |
      Every `RUN` makes an immutable layer, so a download, its extraction and its deletion belong in one instruction. A later `rm` only hides a file; `docker history` still shows the layer that stored it and the image size still counts it. These habits routinely cut an image by hundreds of megabytes. For real packages the same rule means `apt-get update`, the install and the removal of the package lists in one `RUN`, and `--no-install-recommends`. When a build needs a compiler, a multi-stage build (day 23) is the better tool. The check builds your Dockerfile with the real builder and measures the result.
    solution_script: |
      cat > /home/labuser/work/day-24/size/Dockerfile <<'EOT'
      FROM alpine:3.20
      RUN mkdir -p /tmp/src /opt/tool \
          && dd if=/dev/zero of=/tmp/src/tool.bin bs=1000000 count=15 2>/dev/null \
          && tar -czf /tmp/tool.tgz -C /tmp/src tool.bin \
          && tar -xzf /tmp/tool.tgz -C /opt/tool \
          && rm -rf /tmp/src /tmp/tool.tgz
      EOT
  - id_key: allow-list
    title: Switch a context to an allow-list
    points: 25
    is_stateful: true
    verify_timeout_seconds: 60
    description: |
      A deny-list has to grow with every new junk file. In `/home/labuser/work/day-24/ctx2` write `.dockerignore` as an **allow-list**: ignore everything and then re-include only what the image needs. `ctx2` has the same copy-and-list Dockerfile as `ctx`; the image must contain exactly `requirements.txt`, `src/main.py` and `src/pkg/util.py`. (`Dockerfile` and `.dockerignore` are always sent to the builder, but an ignored file is not copied into the image.)

      Check it with `docker build -t ctx2-check ctx2 && docker run --rm ctx2-check`.
    verification_script: |
      D=/home/labuser/work/day-24
      [ -f "$D/ctx2/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx2/.dockerignore"; exit 1; }
      T=$(mktemp -d); tag=mf24-allow-$$
      trap 'rm -rf "$T"; docker rmi -f "$tag" >/dev/null 2>&1' EXIT
      mkdir -p "$T/c" "$T/p"
      cp -a "$D/ctx2/." "$T/c/"
      # new files that appear later and must be ignored by default
      mkdir -p "$T/c/deploy"; echo x > "$T/c/.env"; echo x > "$T/c/deploy/prod.key"; echo x > "$T/c/id_rsa"; echo x > "$T/c/extra.txt"
      printf 'FROM busybox:1.36\nCOPY . /ctx\nCMD ["find","/ctx","-type","f"]\n' > "$T/p/Dockerfile"
      docker build -q -t "$tag" -f "$T/p/Dockerfile" "$T/c" >/dev/null 2>&1 || { echo "docker build of ctx2 fails"; exit 1; }
      got=$(docker run --rm "$tag" | sed 's#^/ctx/##' | sort)
      want=$(printf '%s\n' requirements.txt src/main.py src/pkg/util.py | sort)
      extra=$(comm -23 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
      missing=$(comm -13 <(echo "$got") <(echo "$want") | head -6 | paste -sd, -)
      [ -z "$extra" ] || { echo "allow-list too wide, still in the image: $extra"; exit 1; }
      [ -z "$missing" ] || { echo "allow-list too narrow, missing from the image: $missing"; exit 1; }
    hint_context: |
      Hint 1: `*` ignores every top-level entry, directories included. Then add `!name` lines for what you want back.
      Hint 2: Re-including a directory (`!src`) brings back its whole content, including subdirectories.
      Hint 3: * / !requirements.txt / !src
    explanation_context: |
      An allow-list fails closed: a new secret file dropped in the project is ignored by default, and the check proves it by adding files you never saw. The rules are evaluated in order and the last match wins, so the broad `*` must come first and the exceptions after it. Reversing the order would ignore everything again.
    solution_script: |
      cat > /home/labuser/work/day-24/ctx2/.dockerignore <<'EOT'
      *
      !requirements.txt
      !src
      EOT
---

This lab runs a real Docker daemon. You build with `docker build`, and the checks build your files again with the same builder and read what ends up in the image. Only a few base images are preloaded (`alpine:3.20`, `busybox:1.36`, `nginx:1.27-alpine`, `python:3.12-alpine`) and there is no internet, so the Dockerfiles in this lab cannot download anything.

## The build context and .dockerignore

`docker build .` first packs the directory `.` (the **context**) and sends it to the builder. `COPY` and `ADD` can only use files from it. Everything in the context costs time on every build, and a careless `COPY . .` copies `.git`, `node_modules` and `.env` into an image layer where they stay forever.

A file named `.dockerignore` in the context root lists what to leave out. One pattern per line, relative to the root: `*` matches within one directory level, `**` matches across levels, `!` re-includes, `#` starts a comment, and the last matching line wins. `Dockerfile` and `.dockerignore` are always sent.

```
.git
node_modules
.env
**/__pycache__
**/*.md
!README.md
```

Note that `*.md` alone would only match Markdown files in the root, not `docs/guide.md`.

[[lab-task:1]]

## Smaller images: one RUN, one job

Each `RUN` writes a layer. Anything you download or install and delete in a later instruction is still in the earlier layer, so the image does not shrink. Do the whole sequence in one `RUN` so the temporary files never reach a layer: update and install and clean the package lists together, download and extract and remove the archive together. Skip optional packages with `--no-install-recommends`. When a build needs a compiler, a multi-stage build (day 23) is the better tool.

```dockerfile
RUN apt-get update \
    && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/*
```

The lab applies the same rule to files that need no network. Measure it with `docker images` and `docker history`: the size column of each layer shows where the bytes went.

[[lab-task:2]]

## Allow-lists

A deny-list names what to drop and must be extended forever. An allow-list drops everything and names what the build needs. In `.dockerignore` that is `*` first, then `!` lines. Because order matters and the last match wins, the exceptions have to come after the wildcard. Allow-lists are the safer default for projects where secrets might appear next to the code.

```
*
!requirements.txt
!src
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d24-q1",
      "type": "mcq",
      "prompt": "Your .dockerignore contains `*.log`, yet logs/app.log is still sent to the builder. Why?",
      "options": [
        {
          "id": "a",
          "text": "Patterns are relative to the context root, so *.log matches only top-level files; use **/*.log or logs"
        },
        {
          "id": "b",
          "text": ".dockerignore only works for directories"
        },
        {
          "id": "c",
          "text": "Log files cannot be ignored"
        },
        {
          "id": "d",
          "text": "The builder ignores .dockerignore unless --ignore is passed"
        }
      ],
      "correct": "a",
      "explanation": "A single * never crosses a slash. ** does."
    },
    {
      "id": "d24-q2",
      "type": "mcq",
      "prompt": "A Dockerfile downloads a 300 MB archive in one RUN and deletes it in the next RUN. What is the image size effect?",
      "options": [
        {
          "id": "a",
          "text": "None: the archive is still stored in the first layer; do both steps in one RUN"
        },
        {
          "id": "b",
          "text": "300 MB smaller"
        },
        {
          "id": "c",
          "text": "150 MB smaller"
        },
        {
          "id": "d",
          "text": "The registry removes it"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable. A later delete only hides the file."
    }
  ]
}
```
