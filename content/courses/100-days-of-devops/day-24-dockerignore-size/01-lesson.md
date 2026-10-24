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
  environment: mindforge/lab-docker-static:1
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
    if [ ! -e "$D/.seeded" ]; then
      for f in Dockerfile requirements.txt app.py src/main.py src/util.py .git/config .git/HEAD node_modules/lib/index.js node_modules/.bin/tool \
               logs/app.log logs/old.log .env .env.example README.md docs/guide.md tmp/cache.bin __pycache__/app.pyc src/__pycache__/main.pyc; do mk "ctx/$f"; done
      for f in Dockerfile requirements.txt src/main.py src/pkg/util.py .git/config tests/test_main.py README.md notes.txt secrets.env; do mk "ctx2/$f"; done
      cat > "$D/ctx-list" <<'EOT'
    #!/usr/bin/env python3
    """ctx-list DIR : print the files of the build context DIR that would be sent to the builder."""
    import os, re, sys
    def _rx(p):
        out, i = "", 0
        while i < len(p):
            if p.startswith("**/", i): out += "(?:.*/)?"; i += 3
            elif p.startswith("**", i): out += ".*"; i += 2
            elif p[i] == "*": out += "[^/]*"; i += 1
            elif p[i] == "?": out += "[^/]"; i += 1
            else: out += re.escape(p[i]); i += 1
        return re.compile("^" + out + "$")
    def _rules(path):
        r = []
        if os.path.exists(path):
            for l in open(path).read().splitlines():
                l = l.strip()
                if not l or l.startswith("#"): continue
                neg = l.startswith("!")
                if neg: l = l[1:].strip()
                r.append((neg, _rx(os.path.normpath(l.lstrip("/")))))
        return r
    def sent(root):
        """Files of the build context that are sent to the builder. Same rules as .dockerignore:
        patterns are relative to the context root, the last matching line wins, a match on a parent
        directory covers its contents, Dockerfile and .dockerignore are always sent."""
        rs = _rules(os.path.join(root, ".dockerignore")); out = []
        for d, ds, fs in os.walk(root):
            for f in fs:
                rel = os.path.relpath(os.path.join(d, f), root)
                if rel in (".dockerignore", "Dockerfile"):
                    out.append(rel); continue
                parts = rel.split("/"); cands = ["/".join(parts[:k]) for k in range(1, len(parts) + 1)]
                ex = False
                for neg, r in rs:
                    if any(r.match(c) for c in cands): ex = not neg
                if not ex: out.append(rel)
        return sorted(out)
    print("\n".join(sent(sys.argv[1] if len(sys.argv) > 1 else ".")))
    EOT
      chmod +x "$D/ctx-list"
      mkdir -p "$D/size"
      cat > "$D/size/Dockerfile" <<'EOT'
    FROM ubuntu:24.04
    RUN apt-get update
    RUN apt-get install -y build-essential curl
    RUN curl -fsSL -o /tmp/tool.tgz https://example.com/tool.tgz
    RUN tar -xzf /tmp/tool.tgz -C /opt
    RUN rm -rf /tmp/tool.tgz /var/lib/apt/lists/*
    EOT
      echo "Run ./ctx-list ctx to see which files a build would send. No Docker daemon here." > "$D/README.txt"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: deny-list
    title: Write a .dockerignore that removes the junk and keeps what the build needs
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-24/ctx` is a build context. Run `./ctx-list ctx` in `/home/labuser/work/day-24` to see the files that would be sent to the builder. Create `ctx/.dockerignore` so that the context contains only: `Dockerfile`, `requirements.txt`, `app.py`, `src/main.py`, `src/util.py`, `.env.example` and `README.md`.

      Everything else (`.git`, `node_modules`, logs, `tmp`, `.env`, compiled caches in any directory, and all other Markdown files such as `docs/guide.md`) must be ignored.
    verification_script: |
      D=/home/labuser/work/day-24
      [ -f "$D/ctx/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx/.dockerignore"; exit 1; }
      python3 - "$D/ctx" <<'PY'
      import os, re, sys
      def _rx(p):
          out, i = "", 0
          while i < len(p):
              if p.startswith("**/", i): out += "(?:.*/)?"; i += 3
              elif p.startswith("**", i): out += ".*"; i += 2
              elif p[i] == "*": out += "[^/]*"; i += 1
              elif p[i] == "?": out += "[^/]"; i += 1
              else: out += re.escape(p[i]); i += 1
          return re.compile("^" + out + "$")
      def _rules(path):
          r = []
          if os.path.exists(path):
              for l in open(path).read().splitlines():
                  l = l.strip()
                  if not l or l.startswith("#"): continue
                  neg = l.startswith("!")
                  if neg: l = l[1:].strip()
                  r.append((neg, _rx(os.path.normpath(l.lstrip("/")))))
          return r
      def sent(root):
          """Files of the build context that are sent to the builder. Same rules as .dockerignore:
          patterns are relative to the context root, the last matching line wins, a match on a parent
          directory covers its contents, Dockerfile and .dockerignore are always sent."""
          rs = _rules(os.path.join(root, ".dockerignore")); out = []
          for d, ds, fs in os.walk(root):
              for f in fs:
                  rel = os.path.relpath(os.path.join(d, f), root)
                  if rel in (".dockerignore", "Dockerfile"):
                      out.append(rel); continue
                  parts = rel.split("/"); cands = ["/".join(parts[:k]) for k in range(1, len(parts) + 1)]
                  ex = False
                  for neg, r in rs:
                      if any(r.match(c) for c in cands): ex = not neg
                  if not ex: out.append(rel)
          return sorted(out)
      want = {"Dockerfile", ".dockerignore", "requirements.txt", "app.py", "src/main.py", "src/util.py", ".env.example", "README.md"}
      got = set(sent(sys.argv[1]))
      extra, missing = sorted(got - want), sorted(want - got)
      if extra: fail = "these files are still sent but should not be: " + ", ".join(extra[:6])
      elif missing: fail = "these files are no longer sent but the build needs them: " + ", ".join(missing[:6])
      else: sys.exit(0)
      print(fail); sys.exit(1)
      PY
    hint_context: |
      Hint 1: Run `./ctx-list ctx` before and after each edit: it applies the same rules as the builder. `.dockerignore` lives in the context root and patterns are relative to it.
      Hint 2: `*.md` only matches in the root; use `**/*.md` for every directory, and `**/__pycache__` for caches at any depth. A line starting with `!` re-includes something, and the last matching line wins.
      Hint 3: .git / node_modules / logs / tmp / .env / **/__pycache__ / **/*.md / !README.md
    explanation_context: |
      The build context is everything the client sends to the builder before the first instruction runs. A large context makes every build slow, and anything in it can be copied into the image by a careless `COPY . .`, including `.git` history and `.env` secrets. `.dockerignore` filters the context. Patterns are relative to the root (so `*.md` does not reach `docs/`), `**` crosses directories, and `!` makes exceptions in order.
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
    description: |
      `/home/labuser/work/day-24/size/Dockerfile` installs tools in five separate layers and tries to clean up in a later one, which saves nothing. Rewrite it so that

      - `apt-get update`, the install (with `--no-install-recommends`) and the removal of `/var/lib/apt/lists` happen in the same `RUN`
      - the tool archive is downloaded with `curl`, extracted to `/opt` and deleted in one `RUN`
      - the same software is installed (`build-essential`, `curl`), with at most three `RUN` layers

      `hadolint --failure-threshold info --ignore DL3008` must pass.
    verification_script: |
      D=/home/labuser/work/day-24; F=$D/size/Dockerfile
      out=$(hadolint --no-color --failure-threshold info --ignore DL3008 "$F" 2>&1) || { echo "hadolint reports problems:"; echo "$out" | head -6; exit 1; }
      python3 - "$F" <<'PY'
      import re, json, sys, os
      def fail(m):
          print(m); sys.exit(1)
      def parse(path):
          """Dockerfile -> [{op,args,line}]; continuations joined, comments dropped."""
          out, buf, start = [], "", 0
          for i, raw in enumerate(open(path).read().split("\n"), 1):
              s = raw.strip()
              if s.startswith("#") or (not s and not buf):
                  continue
              if not buf:
                  start = i
              if raw.rstrip().endswith("\\"):
                  buf += raw.rstrip()[:-1] + " "
                  continue
              line = (buf + raw).strip(); buf = ""
              op, _, args = line.partition(" ")
              out.append(dict(op=op.upper(), args=args.strip(), line=start))
          return out
      def jarr(args):
          try:
              v = json.loads(args)
              return v if isinstance(v, list) and all(isinstance(x, str) for x in v) else None
          except Exception:
              return None
      def stages(ins):
          st = []
          for i in ins:
              if i["op"] == "FROM":
                  a = [x for x in i["args"].split() if not x.startswith("--")]
                  st.append(dict(name=a[2].lower() if len(a) >= 3 and a[1].lower() == "as" else None, base=a[0], ins=[]))
              elif st:
                  st[-1]["ins"].append(i)
          return st
      def stage_deps(st):
          """stage name -> set of earlier stage names it depends on (FROM <stage>, COPY --from=<stage>), transitive."""
          names = [s["name"] for s in st if s["name"]]
          direct = {}
          for s in st:
              d = set()
              if s["base"].lower() in names: d.add(s["base"].lower())
              for i in s["ins"]:
                  m = re.search(r"--from=(\S+)", i["args"]) if i["op"] == "COPY" else None
                  if m and m.group(1).lower() in names: d.add(m.group(1).lower())
              if s["name"]: direct[s["name"]] = d
          def closure(n, seen=()):
              out = set()
              for x in direct.get(n, ()):
                  if x not in seen: out |= {x} | closure(x, seen + (n,))
              return out
          return {n: closure(n) for n in direct}
      ins = parse(sys.argv[1]); runs = [i for i in ins if i["op"] == "RUN"]
      if not runs or ins[0]["op"] != "FROM" or not ins[0]["args"].startswith("ubuntu:"): fail("keep the ubuntu base and the RUN steps")
      if any(r["args"].strip() in ("apt-get update", "apt update") for r in runs): fail("`apt-get update` must not be a layer of its own: chain it with the install")
      ap = [r for r in runs if "apt-get install" in r["args"]]
      if len(ap) != 1 or "apt-get update" not in ap[0]["args"] or "/var/lib/apt/lists" not in ap[0]["args"] or "--no-install-recommends" not in ap[0]["args"]:
          fail("one RUN must update, install with --no-install-recommends and delete /var/lib/apt/lists in the same layer")
      for p in ("build-essential", "curl"):
          if p not in ap[0]["args"]: fail("still install " + p)
      dl = [r for r in runs if "curl" in r["args"] and "tool.tgz" in r["args"]]
      if not dl: fail("keep downloading tool.tgz with curl")
      if not any("tar" in r["args"] and "/opt" in r["args"] for r in dl): fail("download, extract to /opt and delete the archive in the SAME RUN, or the archive stays in a layer")
      if not any("rm" in r["args"].split() or " rm " in r["args"] for r in dl): fail("delete the archive in the same RUN that downloaded it")
      if len(runs) > 3: fail("merge the steps: at most 3 RUN layers are needed")
      PY
    hint_context: |
      Hint 1: A file deleted in a later layer is still stored in the earlier one (day 21). Cleanup only saves space inside the same `RUN`.
      Hint 2: Chain commands with `&&` and a trailing backslash so one `RUN` holds the whole sequence.
      Hint 3: RUN apt-get update && apt-get install -y --no-install-recommends build-essential curl ca-certificates && rm -rf /var/lib/apt/lists/* ; RUN curl ... && tar ... && rm -f /tmp/tool.tgz
    explanation_context: |
      Every `RUN` makes an immutable layer, so a download, its extraction and its deletion belong in one instruction. `apt-get update` alone in a layer is cached stale and leaves lists behind. `--no-install-recommends` skips optional packages. These habits routinely cut an image by hundreds of megabytes.
    solution_script: |
      cat > /home/labuser/work/day-24/size/Dockerfile <<'EOT'
      FROM ubuntu:24.04
      RUN apt-get update \
          && apt-get install -y --no-install-recommends build-essential curl ca-certificates \
          && rm -rf /var/lib/apt/lists/*
      RUN curl -fsSL -o /tmp/tool.tgz https://example.com/tool.tgz \
          && tar -xzf /tmp/tool.tgz -C /opt \
          && rm -f /tmp/tool.tgz
      EOT
  - id_key: allow-list
    title: Switch a context to an allow-list
    points: 25
    is_stateful: true
    description: |
      A deny-list has to grow with every new junk file. In `/home/labuser/work/day-24/ctx2` write `.dockerignore` as an **allow-list**: ignore everything and then re-include only what the image needs. The context must contain exactly `Dockerfile`, `requirements.txt`, `src/main.py` and `src/pkg/util.py` (plus `.dockerignore` itself, which is always sent).

      Check it with `./ctx-list ctx2`.
    verification_script: |
      D=/home/labuser/work/day-24
      [ -f "$D/ctx2/.dockerignore" ] || { echo "create /home/labuser/work/day-24/ctx2/.dockerignore"; exit 1; }
      python3 - "$D/ctx2" <<'PY'
      import os, re, sys
      def _rx(p):
          out, i = "", 0
          while i < len(p):
              if p.startswith("**/", i): out += "(?:.*/)?"; i += 3
              elif p.startswith("**", i): out += ".*"; i += 2
              elif p[i] == "*": out += "[^/]*"; i += 1
              elif p[i] == "?": out += "[^/]"; i += 1
              else: out += re.escape(p[i]); i += 1
          return re.compile("^" + out + "$")
      def _rules(path):
          r = []
          if os.path.exists(path):
              for l in open(path).read().splitlines():
                  l = l.strip()
                  if not l or l.startswith("#"): continue
                  neg = l.startswith("!")
                  if neg: l = l[1:].strip()
                  r.append((neg, _rx(os.path.normpath(l.lstrip("/")))))
          return r
      def sent(root):
          """Files of the build context that are sent to the builder. Same rules as .dockerignore:
          patterns are relative to the context root, the last matching line wins, a match on a parent
          directory covers its contents, Dockerfile and .dockerignore are always sent."""
          rs = _rules(os.path.join(root, ".dockerignore")); out = []
          for d, ds, fs in os.walk(root):
              for f in fs:
                  rel = os.path.relpath(os.path.join(d, f), root)
                  if rel in (".dockerignore", "Dockerfile"):
                      out.append(rel); continue
                  parts = rel.split("/"); cands = ["/".join(parts[:k]) for k in range(1, len(parts) + 1)]
                  ex = False
                  for neg, r in rs:
                      if any(r.match(c) for c in cands): ex = not neg
                  if not ex: out.append(rel)
          return sorted(out)
      want = {"Dockerfile", ".dockerignore", "requirements.txt", "src/main.py", "src/pkg/util.py"}
      got = set(sent(sys.argv[1]))
      extra, missing = sorted(got - want), sorted(want - got)
      if extra: print("allow-list too wide, still sent: " + ", ".join(extra[:6])); sys.exit(1)
      if missing: print("allow-list too narrow, no longer sent: " + ", ".join(missing[:6])); sys.exit(1)
      PY
    hint_context: |
      Hint 1: `*` ignores every top-level entry, directories included. Then add `!name` lines for what you want back.
      Hint 2: Re-including a directory (`!src`) brings back its whole content, including subdirectories.
      Hint 3: * / !requirements.txt / !src  (the Dockerfile is always sent)
    explanation_context: |
      An allow-list fails closed: a new secret file dropped in the project is ignored by default. The rules are evaluated in order and the last match wins, so the broad `*` must come first and the exceptions after it. Reversing the order would ignore everything again.
    solution_script: |
      cat > /home/labuser/work/day-24/ctx2/.dockerignore <<'EOT'
      *
      !requirements.txt
      !src
      EOT
---

This lab has no Docker daemon, so there is no `docker build`. The helper `./ctx-list` applies the rules of `.dockerignore` and prints what would be sent, and the checks read your files. The rules are the real ones.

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
