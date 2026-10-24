---
kind: lesson
id_key: 100-days/day-99/lesson
course: 100-days-of-devops
section: day-99-capstone-deploy
section_title: "Day 99: Capstone, deploy and observe"
section_position: 118
title: "Day 99: Capstone part 2, deploy safely and watch the service"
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
  - path: day-99/app/main.py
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
  - path: day-99/app/test_app.py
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
  - path: day-99/app/VERSION
    content: |
      1.0.0
  - path: day-99/app/Makefile
    content: |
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
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-99
    mkdir -p "$D/.orig" "$D/artifacts"
    [ -f "$D/.orig/main.py" ] || cp "$D/app/main.py" "$D/app/VERSION" "$D/.orig/"
    if [ ! -e "$D/.seeded" ]; then
      # artifacts built the way day 98's pipeline builds them; the broken one crashes at start
      W=$(mktemp -d)
      mkart() { mkdir -p "$W/$1"; cp "$D/.orig/main.py" "$W/$1/main.py"; echo "$1" > "$W/$1/VERSION"; [ -z "${2:-}" ] || printf '%s\n' "$2" > "$W/$1/main.py"
        tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - -C "$W/$1" main.py VERSION | gzip -n > "$D/artifacts/app-$1.tar.gz"; }
      mkart 1.0.0; mkart 1.1.0; mkart 2.0.0-broken 'import sys; sys.exit("cannot load the pricing table")'
      rm -rf "$W"
      echo "PORT=18990" > "$D/app.env"
      cat > "$D/README.txt" <<'EOF2'
    Day 99 (capstone, part 2): deploy the orders service and watch it.
      app/            the project from day 98 (main.py, VERSION, Makefile)
      artifacts/      built artifacts: app-1.0.0, app-1.1.0 and app-2.0.0-broken (it crashes at start)
      app.env         PORT=18990
    You write deploy.sh and scrape.sh in this directory. The service exposes /healthz, /version, /orders?qty=N and /metrics.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: deploy
    title: Deploy an artifact as a new release
    points: 25
    is_stateful: true
    description: |
      Yesterday's pipeline produced artifacts; `artifacts/` holds `app-1.0.0.tar.gz`, `app-1.1.0.tar.gz` and the broken `app-2.0.0-broken.tar.gz`. Write `/home/labuser/work/day-99/deploy.sh` (executable). Usage: `./deploy.sh ARTIFACT.tar.gz`, run from the script's directory; the port comes from `$PORT` (default: the value in `app.env`, 18990).

      1. Unpack the artifact into `releases/<version>/` (the version is the content of the `VERSION` file **inside** the artifact). Never overwrite a different version, and keep old releases.
      2. Stop the running service (its pid is in `run/app.pid`), point the symlink `current` at the new release **atomically**, and start `python3 main.py` from `current` in the background with its output appended to `logs/app.log` and its pid written to `run/app.pid`.
      3. Wait (at most `$HEALTH_TIMEOUT` seconds, default 5) until `/healthz` answers 200 **and** `/version` returns the new version. Print `deployed <version>` and exit 0, or print an error and exit 1.
    verification_script: |
      D=/home/labuser/work/day-99
      T=$(mktemp -d); export PORT=19990 HEALTH_TIMEOUT=2
      listener() { ss -ltnp "sport = :$PORT" 2>/dev/null | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2; }
      cleanup() { p=$(listener); [ -n "$p" ] && kill "$p" 2>/dev/null; sleep 0.1; rm -rf "$T"; }
      trap cleanup EXIT
      [ -x "$D/deploy.sh" ] || { echo "deploy.sh is missing or not executable"; exit 1; }
      mkdir -p "$T/r"; cp "$D/deploy.sh" "$T/r/"
      mkart() { # mkart VERSION [main.py to use instead of the real one]
        local d=$T/src-$1; mkdir -p "$d"; cp "${2:-$D/.orig/main.py}" "$d/main.py"; echo "$1" > "$d/VERSION"
        tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - -C "$d" main.py VERSION | gzip -n > "$T/art-$1.tar.gz"
      }
      up() { curl -sf --max-time 1 "http://127.0.0.1:$PORT/$1"; }
      deploy() { (cd "$T/r" && HEALTH_TIMEOUT=${2:-$HEALTH_TIMEOUT} ./deploy.sh "$T/art-$1.tar.gz" 2>&1); }
      cur() { basename "$(readlink -f "$T/r/current")"; }
      mkart 4.1.0; mkart 4.2.0
      out=$(deploy 4.1.0); rc=$?
      [ "$rc" = 0 ] || { echo "deploying a good artifact must exit 0, got $rc: $out"; exit 1; }
      [ "$(up version)" = 4.1.0 ] || { echo "after the deploy the service must answer 4.1.0 on /version (port $PORT)"; exit 1; }
      [ "$(cur)" = 4.1.0 ] || { echo "current must point at releases/4.1.0"; exit 1; }
      p1=$(listener); [ -n "$p1" ] || { echo "nothing is listening on port $PORT"; exit 1; }
      out=$(deploy 4.2.0); rc=$?
      [ "$rc" = 0 ] || { echo "deploying the next good artifact must exit 0, got $rc: $out"; exit 1; }
      [ "$(up version)" = 4.2.0 ] && [ "$(cur)" = 4.2.0 ] || { echo "after deploying 4.2.0 the service and current must both be at 4.2.0"; exit 1; }
      [ -d "$T/r/releases/4.1.0" ] || { echo "old releases must stay on disk so you can roll back"; exit 1; }
      p2=$(listener); [ "$p2" != "$p1" ] && ! kill -0 "$p1" 2>/dev/null || { echo "the old process must be stopped and replaced by a new one"; exit 1; }
      [ -e "$T/r/current" ] && [ -L "$T/r/current" ] || { echo "current must be a symlink to the live release"; exit 1; }
    hint_context: |
      Hint 1: `tar -xzf ARTIFACT -C releases/.new.XXXX` into a temporary directory first, read its `VERSION`, then `mv` it to `releases/<version>`. Switch with `ln -sfn releases/VER current.tmp && mv -T current.tmp current`.
      Hint 2: Start the service with `(cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid")`. Use a `;` after `cd`, not `&&`: the `&` would then put the whole `cd ... && python3` list in a background subshell and `$!` would be the subshell, not Python. Use absolute paths for the log and pid file because `current` is a symlink (`..` is not your root).
      Hint 3: Poll in a loop: `curl -sf http://127.0.0.1:$PORT/healthz` and compare `curl -s .../version` with the version; give up when the time is over or when `kill -0 "$(cat run/app.pid)"` says the process is gone.
    explanation_context: |
      A deploy is a small state machine: unpack beside the live version, switch atomically, restart, and only then call it done after the new version proves itself. Matching the version string, not just a 200 from `/healthz`, matters: if the old process were still holding the port, the health check would pass for the wrong release. Keeping every release directory makes the next rollback a symlink change. The pid file lets the next deploy stop exactly the process this one started.
    solution_script: |
      cd /home/labuser/work/day-99
      cat > deploy.sh <<'EOF2'
      #!/bin/bash
      # usage: deploy.sh ARTIFACT.tar.gz   run in the deployment root; env: PORT (default 18990), HEALTH_TIMEOUT seconds (default 5)
      cd "$(dirname "$(readlink -f "$0")")" || exit 1
      root=$PWD
      [ -f app.env ] && . ./app.env
      PORT=${PORT:-18990}; export PORT
      timeout=${HEALTH_TIMEOUT:-5}
      art=$1
      [ -f "$art" ] || { echo "artifact not found: $art" >&2; exit 2; }
      mkdir -p releases run logs
      tmp=$(mktemp -d releases/.new.XXXXXX)
      tar -xzf "$art" -C "$tmp" 2>/dev/null && [ -s "$tmp/VERSION" ] || { rm -rf "$tmp"; echo "cannot unpack $art" >&2; exit 2; }
      version=$(cat "$tmp/VERSION")
      rm -rf "releases/$version"; mv "$tmp" "releases/$version"
      prev=$(readlink current 2>/dev/null | sed 's#^releases/##')

      log() { echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*" >> deploy.log; }
      stop() {
        [ -f run/app.pid ] || return 0
        pid=$(cat run/app.pid); kill "$pid" 2>/dev/null
        for _ in $(seq 20); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
        rm -f run/app.pid
      }
      start() { (cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid"); }
      switch() { ln -sfn "releases/$1" current.tmp && mv -T current.tmp current; }
      healthy() { # healthy VERSION: the process is alive, /healthz is 200 and /version matches, within the timeout
        local end=$(( $(date +%s%N) / 1000000 + timeout * 1000 ))
        while [ $(( $(date +%s%N) / 1000000 )) -lt "$end" ]; do
          kill -0 "$(cat run/app.pid 2>/dev/null)" 2>/dev/null || return 1
          curl -sf --max-time 1 "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1 \
            && [ "$(curl -sf --max-time 1 "http://127.0.0.1:$PORT/version" 2>/dev/null)" = "$1" ] && return 0
          sleep 0.1
        done
        return 1
      }

      stop; switch "$version"; start
      if healthy "$version"; then
        log "deployed $version"; echo "deployed $version"; exit 0
      fi
      echo "deploy of $version failed" >&2
      exit 1
      EOF2
      chmod +x deploy.sh
  - id_key: rollback
    title: Roll back automatically when the new version is unhealthy
    points: 25
    is_stateful: true
    description: |
      Extend `deploy.sh`: when the new version does not become healthy (it crashes at start, or it runs but `/healthz` does not answer 200) it must **go back automatically**:

      - stop the failed process, point `current` back at the previous release, start that release, and wait until it is healthy again;
      - print `deploy of <version> failed, rolled back to <previous>` and exit **1**;
      - keep the failed release directory for the post-mortem.

      Try it with `./deploy.sh artifacts/app-1.0.0.tar.gz` then `./deploy.sh artifacts/app-2.0.0-broken.tar.gz`. The check deploys an artifact that crashes and one that stays up but is unhealthy, and expects the previous version to be serving when the script returns.
    verification_script: |
      D=/home/labuser/work/day-99
      T=$(mktemp -d); export PORT=19990 HEALTH_TIMEOUT=2
      listener() { ss -ltnp "sport = :$PORT" 2>/dev/null | grep -o 'pid=[0-9]*' | head -n1 | cut -d= -f2; }
      cleanup() { p=$(listener); [ -n "$p" ] && kill "$p" 2>/dev/null; sleep 0.1; rm -rf "$T"; }
      trap cleanup EXIT
      [ -x "$D/deploy.sh" ] || { echo "deploy.sh is missing or not executable"; exit 1; }
      mkdir -p "$T/r"; cp "$D/deploy.sh" "$T/r/"
      mkart() { # mkart VERSION [main.py to use instead of the real one]
        local d=$T/src-$1; mkdir -p "$d"; cp "${2:-$D/.orig/main.py}" "$d/main.py"; echo "$1" > "$d/VERSION"
        tar --sort=name --mtime=@0 --owner=0 --group=0 --numeric-owner -cf - -C "$d" main.py VERSION | gzip -n > "$T/art-$1.tar.gz"
      }
      up() { curl -sf --max-time 1 "http://127.0.0.1:$PORT/$1"; }
      deploy() { (cd "$T/r" && HEALTH_TIMEOUT=${2:-$HEALTH_TIMEOUT} ./deploy.sh "$T/art-$1.tar.gz" 2>&1); }
      cur() { basename "$(readlink -f "$T/r/current")"; }
      printf 'import sys\nsys.exit(1)\n' > "$T/crash.py"
      printf 'import http.server, os\nclass H(http.server.BaseHTTPRequestHandler):\n    def do_GET(self):\n        self.send_response(500); self.end_headers()\nhttp.server.HTTPServer(("127.0.0.1", int(os.environ["PORT"])), H).serve_forever()\n' > "$T/sick.py"
      mkart 4.1.0; mkart 5.0.0 "$T/crash.py"; mkart 5.0.1 "$T/sick.py"
      out=$(deploy 4.1.0 4); [ $? = 0 ] || { echo "the first good deploy failed: $out"; exit 1; }
      out=$(deploy 5.0.0); rc=$?
      [ "$rc" != 0 ] || { echo "deploying an artifact that crashes at start must exit non-zero"; exit 1; }
      [ "$(cur)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.0, current must point at 4.1.0 again, not at $(cur)"; exit 1; }
      [ "$(up version)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.0 the old version 4.1.0 must be serving again"; exit 1; }
      out=$(deploy 5.0.1 1); rc=$?
      [ "$rc" != 0 ] || { echo "deploying an artifact whose /healthz fails must exit non-zero"; exit 1; }
      [ "$(cur)" = 4.1.0 ] || { echo "after the failed deploy of 5.0.1, current must point at 4.1.0 again, not at $(cur)"; exit 1; }
      [ "$(up version)" = 4.1.0 ] && up healthz >/dev/null || { echo "after the failed deploy of 5.0.1 the old version must be healthy and serving"; exit 1; }
      [ -d "$T/r/releases/5.0.1" ] || { echo "keep the failed release on disk for the post-mortem"; exit 1; }
    hint_context: |
      Hint 1: Remember the previous release before you switch: `prev=$(readlink current | sed 's#^releases/##')`. If it is empty (first deploy) there is nothing to roll back to.
      Hint 2: A crashed process is detected faster than a timeout: inside the wait loop, stop waiting as soon as `kill -0 "$(cat run/app.pid)"` fails.
      Hint 3: After a failed health check run `stop`, then `switch "$prev"`, `start`, and wait for health with the previous version string. Only then print the message and `exit 1`.
    explanation_context: |
      The safest deploy is one that undoes itself. A health gate with an automatic rollback turns most bad releases into a short blip that nobody has to wake up for, which is exactly what Kubernetes rolling updates and load balancer health checks do for you at scale. The two failure modes in the check are different on purpose: a crash is visible at once, a service that starts but answers errors needs the health check. The exit status 1 tells the pipeline that the deploy did not succeed even though the service is fine again.
    solution_script: |
      cd /home/labuser/work/day-99
      cat > deploy.sh <<'EOF2'
      #!/bin/bash
      # usage: deploy.sh ARTIFACT.tar.gz   run in the deployment root; env: PORT (default 18990), HEALTH_TIMEOUT seconds (default 5)
      cd "$(dirname "$(readlink -f "$0")")" || exit 1
      root=$PWD
      [ -f app.env ] && . ./app.env
      PORT=${PORT:-18990}; export PORT
      timeout=${HEALTH_TIMEOUT:-5}
      art=$1
      [ -f "$art" ] || { echo "artifact not found: $art" >&2; exit 2; }
      mkdir -p releases run logs
      tmp=$(mktemp -d releases/.new.XXXXXX)
      tar -xzf "$art" -C "$tmp" 2>/dev/null && [ -s "$tmp/VERSION" ] || { rm -rf "$tmp"; echo "cannot unpack $art" >&2; exit 2; }
      version=$(cat "$tmp/VERSION")
      rm -rf "releases/$version"; mv "$tmp" "releases/$version"
      prev=$(readlink current 2>/dev/null | sed 's#^releases/##')

      log() { echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) $*" >> deploy.log; }
      stop() {
        [ -f run/app.pid ] || return 0
        pid=$(cat run/app.pid); kill "$pid" 2>/dev/null
        for _ in $(seq 20); do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
        rm -f run/app.pid
      }
      start() { (cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid"); }
      switch() { ln -sfn "releases/$1" current.tmp && mv -T current.tmp current; }
      healthy() { # healthy VERSION: the process is alive, /healthz is 200 and /version matches, within the timeout
        local end=$(( $(date +%s%N) / 1000000 + timeout * 1000 ))
        while [ $(( $(date +%s%N) / 1000000 )) -lt "$end" ]; do
          kill -0 "$(cat run/app.pid 2>/dev/null)" 2>/dev/null || return 1
          curl -sf --max-time 1 "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1 \
            && [ "$(curl -sf --max-time 1 "http://127.0.0.1:$PORT/version" 2>/dev/null)" = "$1" ] && return 0
          sleep 0.1
        done
        return 1
      }

      stop; switch "$version"; start
      if healthy "$version"; then
        log "deployed $version"; echo "deployed $version"; exit 0
      fi
      echo "deploy of $version failed" >&2
      stop
      if [ -n "$prev" ] && [ "$prev" != "$version" ] && [ -d "releases/$prev" ]; then
        switch "$prev"; start
        healthy "$prev" && { log "rollback to $prev after failed $version"; echo "deploy of $version failed, rolled back to $prev"; } || echo "rollback to $prev failed too" >&2
      fi
      exit 1
      EOF2
      chmod +x deploy.sh
  - id_key: scrape
    title: Turn the metrics into an alert
    points: 25
    is_stateful: true
    description: |
      The service exposes Prometheus style text on `/metrics`: `app_requests_total` and `app_errors_total` (responses with status 500 or more). Write `/home/labuser/work/day-99/scrape.sh` (executable): `./scrape.sh [METRICS_URL]` (default `http://127.0.0.1:${PORT:-18990}/metrics`). It computes the error ratio `errors / requests` in percent (0 when there are no requests) and prints exactly one line:

      - `OK error_ratio=N.NN%` and exit 0 below 1 percent
      - `WARNING error_ratio=N.NN%` and exit 1 from 1 percent up to (not including) 5 percent
      - `CRITICAL error_ratio=N.NN%` and exit 2 from 5 percent up
      - `UNKNOWN <reason>` and exit 3 when the metrics cannot be read
    verification_script: |
      D=/home/labuser/work/day-99
      export PORT=19995
      [ -x "$D/scrape.sh" ] || { echo "scrape.sh is missing or not executable"; exit 1; }
      T=$(mktemp -d); mkdir -p "$T/app"; cp "$D/.orig/main.py" "$D/.orig/VERSION" "$T/app/"
      trap 'kill $(jobs -p) 2>/dev/null; rm -rf "$T"' EXIT
      run_case() { # run_case ERR_EVERY expected_exit expected_state expected_ratio
        ERR_EVERY=$1 python3 "$T/app/main.py" 2>/dev/null & local srv=$!
        for i in $(seq 40); do curl -sf --max-time 1 "http://127.0.0.1:$PORT/metrics" >/dev/null 2>&1 && break; sleep 0.05; done
        ab -q -n 100 -c 1 "http://127.0.0.1:$PORT/orders?qty=1" >/dev/null 2>&1
        out=$("$D/scrape.sh" 2>&1); rc=$?
        kill "$srv" 2>/dev/null; wait "$srv" 2>/dev/null
        [ "$rc" = "$2" ] || { echo "with $4 percent errors the exit status must be $2 ($3), got $rc: $out"; exit 1; }
        [ "$out" = "$3 error_ratio=$4%" ] || { echo "with $4 percent errors print exactly: $3 error_ratio=$4% (got: $out)"; exit 1; }
      }
      run_case 0 0 OK 0.00
      run_case 50 1 WARNING 2.00
      run_case 10 2 CRITICAL 10.00
      out=$("$D/scrape.sh" 2>&1); rc=$?
      [ "$rc" = 3 ] || { echo "when the metrics endpoint cannot be read, exit 3 and print UNKNOWN (got $rc: $out)"; exit 1; }
      case "$out" in UNKNOWN*) ;; *) echo "print a line starting with UNKNOWN when the endpoint is unreachable"; exit 1;; esac
      exit 0
    hint_context: |
      Hint 1: `curl -sf --max-time 2 URL` exits non-zero when the endpoint cannot be read. Pick a counter with `awk '$1 == "app_requests_total" {print $2}'`.
      Hint 2: Let `awk` do the arithmetic and the formatting in one place: `printf "%s error_ratio=%.2f%%\n"`. In `awk` the exit status can be set with `exit N`.
      Hint 3: These exit codes (0 OK, 1 warning, 2 critical, 3 unknown) are the convention of Nagios style checks, so any monitoring system can run the script as is.
    explanation_context: |
      Metrics only help when something reads them and decides. The error ratio is one of the three golden signals (rate, errors, duration) and is symptom based: it measures what users feel, not a guess about the cause. Two thresholds give a warning you can look at in daytime and a critical that wakes someone up. The fourth state matters as much: an alert that cannot read its data must say UNKNOWN, never OK, otherwise a broken monitor looks like a healthy system. The check starts the real service with injected failures at three different rates and also runs the script with nothing listening.
    solution_script: |
      cd /home/labuser/work/day-99
      cat > scrape.sh <<'EOF2'
      #!/bin/bash
      # usage: scrape.sh [METRICS_URL]  prints OK|WARNING|CRITICAL error_ratio=N.NN%  exit 0|1|2, UNKNOWN exit 3
      url=${1:-http://127.0.0.1:${PORT:-18990}/metrics}
      m=$(curl -sf --max-time 2 "$url") || { echo "UNKNOWN cannot read $url"; exit 3; }
      req=$(echo "$m" | awk '$1 == "app_requests_total" {print $2}'); err=$(echo "$m" | awk '$1 == "app_errors_total" {print $2}')
      awk -v r="${req:-0}" -v e="${err:-0}" 'BEGIN { p = (r > 0) ? 100 * e / r : 0; s = (p >= 5) ? "CRITICAL" : (p >= 1) ? "WARNING" : "OK"; printf "%s error_ratio=%.2f%%\n", s, p; exit (s == "CRITICAL") ? 2 : (s == "WARNING") ? 1 : 0 }'
      EOF2
      chmod +x scrape.sh
---

Yesterday you built the pipeline. Today the artifact meets production. You will write the deployment (with automatic rollback) and a monitor, so that the service can be released safely and its health can be judged by a script instead of by a feeling. The environment is seeded with yesterday's project; work in `/home/labuser/work/day-99/`.

## Deploying a release

A release is one directory per version under `releases/`, and a symlink `current` that points at the live one. A deploy unpacks the new version next to the old one, switches the symlink atomically, restarts the process, and then **proves the new version is the one answering**: a `200` on `/healthz` is not enough if the old process might still hold the port, so also compare `/version`.

```text
releases/1.0.0/   releases/1.1.0/        current -> releases/1.1.0
run/app.pid       logs/app.log           app.env (PORT=18990)
```

Configuration comes from the environment (`app.env`), never from the artifact, so the same artifact runs everywhere. Start the process in the background with its output going to a log, record its pid so the next deploy can stop exactly that process, and keep old releases: they are your rollback.

```bash
(cd current; nohup python3 main.py >> "$root/logs/app.log" 2>&1 < /dev/null & echo $! > "$root/run/app.pid")
```

[[lab-task:1]]

## Health gates and automatic rollback

Every deploy can fail: the new version crashes at start, or starts and answers errors. A **health gate** turns that into a controlled outcome. After starting, wait (with a timeout) for the service to be healthy; if it does not become healthy, stop it, point `current` back at the previous release, start that, wait for health again, and report the failure with a non-zero exit so the pipeline stops. Detect a crashed process directly instead of waiting for the full timeout.

```text
deploy 5.0.0 -> start -> process died      -> rollback to 4.1.0 -> healthy -> exit 1
deploy 5.0.1 -> start -> /healthz is 500   -> timeout -> rollback to 4.1.0 -> healthy -> exit 1
```

Keep the failed release on disk so someone can study it later (day 100). This is what Kubernetes does with a `Deployment` and a readiness probe: a rolling update halts when new pods do not become ready.

[[lab-task:2]]

## Observe: from metrics to an alert

A running service must report on itself. Prometheus style text (`name value`, one per line) is the simplest format: counters that only go up. A **ratio** of two counters, errors over requests, is a symptom based signal: it says what users experience. Turn it into a decision with thresholds: a **warning** to look at during the day and a **critical** that pages someone.

```text
app_requests_total 1200
app_errors_total 18          ->  1.50 percent  ->  WARNING
```

Monitoring scripts use a simple contract (the Nagios convention): exit 0 OK, 1 warning, 2 critical, 3 unknown. `UNKNOWN` deserves care: when the monitor cannot read the data it must say so, never print OK, or a broken monitor looks like a healthy system.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d99-q1", "type": "mcq",
    "prompt": "After a deploy the health check on port 8000 returns 200, but it is the old process still holding the port because the new one failed to bind. What guards against this mistake?",
    "options": [
      {"id": "a", "text": "Check that /version reports the new version as well as /healthz being 200, and watch the new process"},
      {"id": "b", "text": "Trust any 200 from /healthz"},
      {"id": "c", "text": "Wait a fixed ten seconds and assume it worked"},
      {"id": "d", "text": "Restart the machine"}
    ],
    "correct": "a",
    "explanation": "A generic 200 only proves that something answers. Comparing the version proves the right release answers, and checking the new process catches a failed start." },
  { "id": "d99-q2", "type": "mcq",
    "prompt": "A monitoring script cannot reach the metrics endpoint. What should it report?",
    "options": [
      {"id": "a", "text": "UNKNOWN (exit 3): a monitor that cannot see must not claim the system is fine"},
      {"id": "b", "text": "OK, because there are no errors to count"},
      {"id": "c", "text": "CRITICAL, always"},
      {"id": "d", "text": "Nothing; it should exit silently with 0"}
    ],
    "correct": "a",
    "explanation": "Missing data is not good news. Reporting UNKNOWN keeps a broken monitor from hiding a real outage." }
] }
```
