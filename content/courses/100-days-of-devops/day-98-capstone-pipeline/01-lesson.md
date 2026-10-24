---
kind: lesson
id_key: 100-days/day-98/lesson
course: 100-days-of-devops
section: day-98-capstone-pipeline
section_title: "Day 98: Capstone, build the pipeline"
section_position: 117
title: "Day 98: Capstone part 1, build the delivery pipeline"
position: 0
estimated_minutes: 60
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  files:
  - path: day-98/app/main.py
    content: |
      """orders-svc: a tiny orders service. PORT sets the port, ERR_EVERY=N makes every Nth /orders request fail (for tests)."""
      import http.server
      import json
      import os
      import threading
      import time
      from urllib.parse import parse_qs, urlparse

      HERE = os.path.dirname(os.path.abspath(__file__))
      VERSION = open(os.path.join(HERE, "VERSION")).read().strip()
      UNIT_PRICE = 5
      lock = threading.Lock()
      stats = {"requests": 0, "errors": 0, "orders": 0}


      def parse_qty(query):
          """'qty=3' -> 3. Anything else raises ValueError."""
          values = parse_qs(query).get("qty")
          if not values or not values[0].isdigit():
              raise ValueError("qty must be a whole number")
          return int(values[0])


      def price(qty):
          return qty * UNIT_PRICE


      class Handler(http.server.BaseHTTPRequestHandler):
          def reply(self, code, body, ctype="text/plain"):
              data = body.encode()
              self.send_response(code)
              self.send_header("Content-Type", ctype)
              self.send_header("Content-Length", str(len(data)))
              self.end_headers()
              self.wfile.write(data)
              if self.path.split("?")[0] != "/metrics":
                  with lock:
                      stats["requests"] += 1
                      stats["errors"] += code >= 500
                  line = "%s %s %s %d\n" % (time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), self.command, self.path, code)
                  os.write(2, line.encode())

          def do_GET(self):
              url = urlparse(self.path)
              if url.path == "/healthz":
                  return self.reply(200, "ok\n")
              if url.path == "/version":
                  return self.reply(200, VERSION + "\n")
              if url.path == "/metrics":
                  with lock:
                      body = "app_requests_total %d\napp_errors_total %d\napp_info{version=\"%s\"} 1\n" % (stats["requests"], stats["errors"], VERSION)
                  return self.reply(200, body)
              if url.path == "/orders":
                  try:
                      qty = parse_qty(url.query)
                  except ValueError as exc:
                      return self.reply(400, str(exc) + "\n")
                  with lock:
                      stats["orders"] += 1
                      n = stats["orders"]
                  every = int(os.environ.get("ERR_EVERY", "0"))
                  if every and n % every == 0:
                      return self.reply(500, "injected failure\n")
                  try:
                      return self.reply(200, json.dumps({"qty": qty, "total": price(qty)}) + "\n", "application/json")
                  except Exception:
                      return self.reply(500, "internal error\n")
              return self.reply(404, "not found\n")

          def log_message(self, *args):
              pass


      if __name__ == "__main__":
          http.server.ThreadingHTTPServer(("127.0.0.1", int(os.environ.get("PORT", "8000"))), Handler).serve_forever()
  - path: day-98/app/test_app.py
    content: |
      import unittest

      import main


      class AppTest(unittest.TestCase):
          def test_parse_qty(self):
              self.assertEqual(main.parse_qty("qty=3"), 3)

          def test_parse_qty_rejects_garbage(self):
              for bad in ("", "qty=abc", "qty=-1", "other=1"):
                  with self.assertRaises(ValueError):
                      main.parse_qty(bad)

          def test_price(self):
              self.assertEqual(main.price(3), 15)


      if __name__ == "__main__":
          unittest.main()
  - path: day-98/app/VERSION
    content: |
      1.0.0
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-98
    mkdir -p "$D/.orig"
    # the seeded project is copied once, so the checks always test against the pristine files
    [ -f "$D/.orig/main.py" ] || cp "$D/app/main.py" "$D/app/test_app.py" "$D/app/VERSION" "$D/.orig/"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/README.txt" <<'EOF2'
    Day 98 (capstone, part 1): build the pipeline for the orders service in app/.
      app/main.py      the service        app/test_app.py   its unit tests        app/VERSION   its version
    You write app/Makefile with the targets lint, test, build and ci.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: checks
    title: Automated checks as make targets
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-98/app/` holds a small Python service (`main.py`), its unit tests (`test_app.py`) and `VERSION`. Create `app/Makefile` with two targets:

      - `make lint`: fails if `main.py` or `test_app.py` has a syntax error (`python3 -m py_compile`) **or** if any `.py` file contains a tab character
      - `make test`: runs the unit tests (`python3 -m unittest`)

      Both must exit 0 on the clean project and non-zero on a problem. The check mutates a copy of the project: a syntax error, a tab, and a change in behaviour that a test catches.
    verification_script: |
      D=/home/labuser/work/day-98; A=$D/app
      [ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
      mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
      fresh; mk lint || { echo "make lint must pass on the clean project"; exit 1; }
      mk test || { echo "make test must pass on the clean project"; exit 1; }
      fresh; printf 'def broken(:\n' >> "$T/w/main.py"
      mk lint && { echo "make lint must fail (non-zero) when a file has a syntax error"; exit 1; }
      fresh; printf '#\tx\n' >> "$T/w/main.py"
      mk lint && { echo "make lint must fail when a .py file contains a tab character"; exit 1; }
      fresh; sed -i 's/UNIT_PRICE = 5/UNIT_PRICE = 6/' "$T/w/main.py"
      mk lint || { echo "make lint must still pass when only behaviour changed"; exit 1; }
      mk test && { echo "make test must fail when the behaviour changed (does it really run the unit tests?)"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: A Makefile recipe line must start with a **tab**, not spaces. Declare `.PHONY: lint test build ci` so make never mistakes a target for a file.
      Hint 2: `grep -P '\t' *.py` succeeds when a tab is found, so the lint check is its negation: `@! grep -nP '\t' *.py`.
      Hint 3: `lint:` then `python3 -m py_compile main.py test_app.py` and the grep line; `test:` then `python3 -m unittest -q`. Each command that fails makes the target fail.
    explanation_context: |
      The first stage of a pipeline is fast, deterministic checks that catch the obvious. Expressing them as make targets gives one command that works the same on a laptop and on a CI server, so "it passed locally" means something. The check proves the targets really can fail: a pipeline whose lint step always succeeds is worse than none because it gives false confidence.
    solution_script: |
      cd /home/labuser/work/day-98/app
      cat > Makefile <<'EOF2'
      .PHONY: lint test build ci
      VERSION := $(shell cat VERSION)

      lint:
      	@python3 -m py_compile main.py test_app.py
      	@! grep -nP '\t' *.py

      test:
      	@python3 -m unittest -q
      EOF2
  - id_key: artifact
    title: A reproducible, checksummed artifact
    points: 25
    is_stateful: true
    description: |
      Add `make build`. It must create `dist/app-<VERSION>.tar.gz` (the version is read from the `VERSION` file) containing **exactly** `main.py` and `VERSION`, and `dist/app-<VERSION>.sha256` in `sha256sum` format that verifies with `cd dist && sha256sum -c app-<VERSION>.sha256`.

      The build must be **reproducible**: building the same source twice, even at different times, gives a byte-identical archive. Fix the file times, ownership and order in `tar`, and keep `gzip` from writing a timestamp (`-n`).
    verification_script: |
      D=/home/labuser/work/day-98; A=$D/app
      [ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
      mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
      fresh; echo 3.4.5 > "$T/w/VERSION"
      mk build || { echo "make build failed"; exit 1; }
      f="$T/w/dist/app-3.4.5.tar.gz"
      [ -s "$f" ] && [ -s "$T/w/dist/app-3.4.5.sha256" ] || { echo "make build must write dist/app-<VERSION>.tar.gz and dist/app-<VERSION>.sha256 (VERSION is read from the VERSION file)"; exit 1; }
      (cd "$T/w/dist" && sha256sum -c --status app-3.4.5.sha256) || { echo "dist/app-3.4.5.sha256 does not verify with: cd dist && sha256sum -c app-3.4.5.sha256"; exit 1; }
      list=$(tar -tzf "$f" | sed 's#^\./##' | sort | tr '\n' ' ')
      [ "$list" = "VERSION main.py " ] || { echo "the archive must contain exactly main.py and VERSION, found: $list"; exit 1; }
      h1=$(sha256sum "$f" | cut -d' ' -f1)
      rm -rf "$T/w/dist"; touch -d '2021-05-05 10:00' "$T/w/main.py" "$T/w/VERSION"
      mk build
      h2=$(sha256sum "$f" | cut -d' ' -f1)
      [ "$h1" = "$h2" ] || { echo "the build is not reproducible: building the same source twice must give the same archive (fix mtime, owner and sort order in tar, and use gzip -n)"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: `tar` stores modification times, owners and file order, and `gzip` stores a timestamp in its header. All four make two builds differ.
      Hint 2: `tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-$(VERSION).tar.gz`, with `VERSION := $(shell cat VERSION)` at the top of the Makefile.
      Hint 3: Write the checksum from inside `dist/` so the file holds a bare file name: `cd dist && sha256sum app-$(VERSION).tar.gz > app-$(VERSION).sha256`.
    explanation_context: |
      An artifact is the one thing that moves through the pipeline: you build it once and deploy that exact file everywhere. A checksum lets every later stage prove it is the same file, and reproducibility lets anyone rebuild from a commit and get the same bytes, which is the basis of supply chain trust (day 91). Timestamps, user ids and directory order are the usual sources of non-determinism. Keep the archive minimal: tests and build files do not belong in a release.
    solution_script: |
      cd /home/labuser/work/day-98/app
      cat > Makefile <<'EOF2'
      .PHONY: lint test build ci
      VERSION := $(shell cat VERSION)

      lint:
      	@python3 -m py_compile main.py test_app.py
      	@! grep -nP '\t' *.py

      test:
      	@python3 -m unittest -q

      build:
      	@mkdir -p dist
      	@tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-$(VERSION).tar.gz
      	@cd dist && sha256sum app-$(VERSION).tar.gz > app-$(VERSION).sha256
      EOF2
  - id_key: ci
    title: One command that runs the whole pipeline
    points: 25
    is_stateful: true
    description: |
      Add `make ci`: it runs `lint`, then `test`, then `build`, **in that order and fail-fast** (the first failure stops the pipeline), and it exits non-zero when any stage failed. It starts every run clean (removes `dist/` and the previous report) and writes `ci-report.txt`, one line per stage:

      ```
      lint ok
      test ok
      build ok
      ```

      After a failure the stages that did not run say `skipped` (for example `lint ok`, `test FAILED`, `build skipped`). A failed run must not leave an artifact in `dist/`.
    verification_script: |
      D=/home/labuser/work/day-98; A=$D/app
      [ -f "$A/Makefile" ] || { echo "no Makefile in $A"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      fresh() { rm -rf "$T/w"; mkdir -p "$T/w"; cp "$D/.orig/main.py" "$D/.orig/test_app.py" "$D/.orig/VERSION" "$A/Makefile" "$T/w/"; }
      mk() { (cd "$T/w" && make "$@" >/dev/null 2>&1); }
      rep() { cat "$T/w/ci-report.txt" 2>/dev/null | tr '\n' '|'; }
      fresh; mk ci || { echo "make ci must pass on the clean project"; exit 1; }
      [ "$(rep)" = "lint ok|test ok|build ok|" ] || { echo "ci-report.txt for a clean run must be: lint ok / test ok / build ok (one per line), got: $(rep)"; exit 1; }
      [ -s "$T/w/dist/app-1.0.0.tar.gz" ] || { echo "a passing ci must leave dist/app-1.0.0.tar.gz"; exit 1; }
      fresh; printf 'def broken(:\n' >> "$T/w/main.py"; mkdir -p "$T/w/dist"; echo stale > "$T/w/dist/stale.tar.gz"
      mk ci && { echo "make ci must fail when lint fails"; exit 1; }
      [ "$(rep)" = "lint FAILED|test skipped|build skipped|" ] || { echo "after a lint failure ci-report.txt must be: lint FAILED / test skipped / build skipped, got: $(rep)"; exit 1; }
      [ ! -e "$T/w/dist" ] || { echo "a failed ci must leave no dist/ (start every run clean, never ship an old artifact)"; exit 1; }
      fresh; sed -i 's/UNIT_PRICE = 5/UNIT_PRICE = 6/' "$T/w/main.py"
      mk ci && { echo "make ci must fail when a test fails"; exit 1; }
      [ "$(rep)" = "lint ok|test FAILED|build skipped|" ] || { echo "after a test failure ci-report.txt must be: lint ok / test FAILED / build skipped, got: $(rep)"; exit 1; }
      [ ! -e "$T/w/dist" ] || { echo "a failed ci must not build an artifact"; exit 1; }
      exit 0
    hint_context: |
      Hint 1: Run each stage with `$(MAKE) -s lint` inside an `if ...; then ...; else ...; exit 1; fi`, so you can write the report line and stop at the first failure.
      Hint 2: Start the recipe with `rm -rf dist ci-report.txt`. On failure write the remaining stages as `skipped` before you exit.
      Hint 3: Use `echo "lint ok" >> ci-report.txt` after each success, and `printf 'lint FAILED\ntest skipped\nbuild skipped\n' >> ci-report.txt` when the first stage fails. A recipe line starting with `-` ignores errors, which is exactly what you must not do here.
    explanation_context: |
      A pipeline is a sequence of gates. Fail-fast saves time and, more importantly, guarantees that nothing downstream runs on something that failed upstream: no artifact is built from code whose tests fail. Cleaning first means a stale artifact from an earlier run can never be mistaken for the output of this one. The report makes the result readable by people and by the next tool; CI servers such as GitHub Actions or GitLab CI run exactly this kind of command, so the logic lives in the repository (day 98's "pipeline as code") and not in a web form.
    solution_script: |
      cd /home/labuser/work/day-98/app
      cat > Makefile <<'EOF2'
      .PHONY: lint test build ci
      VERSION := $(shell cat VERSION)

      lint:
      	@python3 -m py_compile main.py test_app.py
      	@! grep -nP '\t' *.py

      test:
      	@python3 -m unittest -q

      build:
      	@mkdir -p dist
      	@tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-$(VERSION).tar.gz
      	@cd dist && sha256sum app-$(VERSION).tar.gz > app-$(VERSION).sha256

      ci:
      	@rm -rf dist ci-report.txt
      	@if $(MAKE) -s lint >/dev/null 2>&1; then echo "lint ok" >> ci-report.txt; else printf 'lint FAILED\ntest skipped\nbuild skipped\n' >> ci-report.txt; exit 1; fi
      	@if $(MAKE) -s test >/dev/null 2>&1; then echo "test ok" >> ci-report.txt; else printf 'test FAILED\nbuild skipped\n' >> ci-report.txt; exit 1; fi
      	@if $(MAKE) -s build >/dev/null 2>&1; then echo "build ok" >> ci-report.txt; else echo "build FAILED" >> ci-report.txt; exit 1; fi
      EOF2
---

The last three days put the whole course together. You are handed a small service and you build everything around it: the pipeline that checks, packages and reports (today), the deployment and observation (day 99) and the incident that tests all of it (day 100). Each day starts from a clean environment seeded with the previous day's result, so mistakes cannot carry over. Work in `/home/labuser/work/day-98/app/`.

## Automated checks

A delivery pipeline turns a commit into something you can ship, and the first stages are cheap automated checks: **lint** (syntax and style rules, found without running the program) and **tests** (the program's behaviour). Put them behind one name each so people and CI run the same thing. `make` is the oldest tool for this and is on every machine; its targets are just named commands.

```make
.PHONY: lint test
lint:
	@python3 -m py_compile main.py test_app.py
test:
	@python3 -m unittest -q
```

A recipe line starts with a tab. `.PHONY` tells make these names are not files. A check that cannot fail is useless, so test your checks against deliberately broken code.

[[lab-task:1]]

## Build once, ship the same bytes

The **build** stage produces the artifact: the single file that is deployed to every environment. Build once, deploy that file everywhere, and record its checksum so every later stage can prove it is the same file. Make the build **reproducible**: same source in, same bytes out. The usual enemies are timestamps, user ids and the order in which files are listed.

```bash
tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - main.py VERSION | gzip -n > dist/app-1.0.0.tar.gz
cd dist && sha256sum app-1.0.0.tar.gz > app-1.0.0.sha256
```

The version in the file name comes from the `VERSION` file, the single source of truth, so a release is a one line change. Package only what runs: tests and build files stay out of the archive.

[[lab-task:2]]

## Fail fast and report

The pipeline is the three stages in order. **Fail fast**: the first failure stops everything, and nothing downstream runs. Start every run clean so an old artifact can never be mistaken for a new one, and write a short report, because someone will read it at 3 a.m.

```make
ci:
	@rm -rf dist ci-report.txt
	@if $(MAKE) -s lint >/dev/null 2>&1; then echo "lint ok" >> ci-report.txt; \
	 else printf 'lint FAILED\ntest skipped\nbuild skipped\n' >> ci-report.txt; exit 1; fi
```

CI services (GitHub Actions, GitLab CI, Jenkins) run commands like this one on every push. Keep the logic in the repository, in a file you can run locally, and let the CI configuration only call it.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d98-q1", "type": "mcq",
    "prompt": "Why should the pipeline build the artifact once and deploy that same file to every environment?",
    "options": [
      {"id": "a", "text": "What you tested is then exactly what runs in production; rebuilding per environment can produce different bytes"},
      {"id": "b", "text": "Building is expensive and should be avoided at all costs"},
      {"id": "c", "text": "Artifacts cannot be rebuilt"},
      {"id": "d", "text": "Each environment needs its own source code"}
    ],
    "correct": "a",
    "explanation": "A promoted artifact carries its test results with it. A rebuild in production is a different, untested artifact even from the same commit." },
  { "id": "d98-q2", "type": "mcq",
    "prompt": "A `make ci` target ignores errors with a leading minus on each recipe line and always builds. What is the effect?",
    "options": [
      {"id": "a", "text": "An artifact is produced even when lint or tests fail, so broken code can reach deployment"},
      {"id": "b", "text": "The pipeline gets faster and safer"},
      {"id": "c", "text": "Nothing; make ignores the minus"},
      {"id": "d", "text": "The tests run twice"}
    ],
    "correct": "a",
    "explanation": "Fail-fast exists so that nothing downstream runs after a failure. Ignoring errors removes the gate." }
] }
```
