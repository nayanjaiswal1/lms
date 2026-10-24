---
kind: lesson
id_key: 100-days/day-100/lesson
course: 100-days-of-devops
section: day-100-capstone-incident
section_title: "Day 100: Capstone, incident and postmortem"
section_position: 119
title: "Day 100: Capstone part 3, handle an incident and write the postmortem"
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
  - path: day-100/app/main.py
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
  - path: day-100/app/VERSION
    content: |
      1.0.0
  - path: day-100/deploy.sh
    content: |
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
  - path: day-100/scrape.sh
    content: |
      #!/bin/bash
      # usage: scrape.sh [METRICS_URL]  prints OK|WARNING|CRITICAL error_ratio=N.NN%  exit 0|1|2, UNKNOWN exit 3
      url=${1:-http://127.0.0.1:${PORT:-18990}/metrics}
      m=$(curl -sf --max-time 2 "$url") || { echo "UNKNOWN cannot read $url"; exit 3; }
      req=$(echo "$m" | awk '$1 == "app_requests_total" {print $2}'); err=$(echo "$m" | awk '$1 == "app_errors_total" {print $2}')
      awk -v r="${req:-0}" -v e="${err:-0}" 'BEGIN { p = (r > 0) ? 100 * e / r : 0; s = (p >= 5) ? "CRITICAL" : (p >= 1) ? "WARNING" : "OK"; printf "%s error_ratio=%.2f%%\n", s, p; exit (s == "CRITICAL") ? 2 : (s == "WARNING") ? 1 : 0 }'
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-100
    mkdir -p "$D/.orig" "$D/artifacts" "$D/.svc"
    chmod +x "$D/deploy.sh" "$D/scrape.sh"
    if [ ! -e "$D/.seeded" ]; then
      cp "$D/app/main.py" "$D/.orig/main.py"
      W=$(mktemp -d)
      mkart() { mkdir -p "$W/$1"; cp "${2:-$D/.orig/main.py}" "$W/$1/main.py"; echo "$1" > "$W/$1/VERSION"
        tar --sort=name --mtime='2020-01-01 00:00:00' --owner=0 --group=0 --numeric-owner -cf - -C "$W/$1" main.py VERSION | gzip -n > "$D/artifacts/app-$1.tar.gz"; }
      python3 - "$D/.orig/main.py" "$W/buggy.py" <<'PY'
    import sys
    s = open(sys.argv[1]).read()
    t = s.replace("def price(qty):\n    return qty * UNIT_PRICE", "def price(qty):\n    if qty > 10:\n        raise OverflowError(\"bulk pricing table is missing\")\n    return qty * UNIT_PRICE")
    assert t != s
    open(sys.argv[2], "w").write(t)
    PY
      mkart 1.0.0; mkart 1.1.0; mkart 1.2.0 "$W/buggy.py"
      rm -rf "$W/buggy.py"
      echo "PORT=18991" > "$D/app.env"
      cat > "$D/.svc/traffic.sh" <<'EOF2'
    #!/bin/bash
    # synthetic customers: one order request every 0.25 s, the quantity cycles through a fixed list
    port=$1; i=0; qtys=(1 2 12 3 15 4 5 20 6 7)
    while true; do curl -s -o /dev/null --max-time 1 "http://127.0.0.1:$port/orders?qty=${qtys[$((i % 10))]}"; i=$((i + 1)); sleep 0.25; done
    EOF2
      cat > "$D/postmortem-template.md" <<'EOF2'
    # Postmortem: <short title>

    ## Summary
    (two or three sentences: what happened, for how long, how it ended)

    ## Impact
    Failed requests: 
    Started: 
    Mitigated: 
    (who was affected and how)

    ## Timeline
    - HH:MM:SS what happened (one line per event, times in UTC)

    ## Root cause
    (the technical cause, and why it was not caught before production)

    ## Resolution
    (what stopped the damage, and what the permanent fix is)

    ## What went well
    (things that worked: detection, tools, people)

    ## What went wrong
    (things that made it worse or slower: gaps in tests, alerts, process)

    ## Action items
    - owner: <team or role> due: <date> action: <a concrete, checkable change>
    EOF2
      cat > "$D/README.txt" <<'EOF2'
    Day 100 (capstone, part 3): an incident, and the postmortem.
    Customers are using the orders service on port 18991 (releases/ + current, deployed with deploy.sh, watched with scrape.sh).
      logs/app.log      every request: time method path status       deploy.log   every deploy and rollback
      artifacts/        app-1.0.0, app-1.1.0, app-1.2.0           postmortem-template.md   the template to fill in
    Something is wrong. Find out what, stop the damage, then write it up.
    EOF2
      # history: 1.0.0, then 1.1.0, a few seconds of healthy traffic, then the bad release 1.2.0 goes out
      (cd "$D" && ./deploy.sh artifacts/app-1.0.0.tar.gz >/dev/null && ./deploy.sh artifacts/app-1.1.0.tar.gz >/dev/null)
      nohup bash "$D/.svc/traffic.sh" 18991 >/dev/null 2>&1 < /dev/null &
      sleep 3
      (cd "$D" && ./deploy.sh artifacts/app-1.2.0.tar.gz >/dev/null)
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: findings
    title: Diagnose from the evidence
    points: 25
    is_stateful: true
    description: |
      The orders service is live on port 18991 and customers are complaining. `logs/app.log` has one line per request (`time method path status`, UTC) and `deploy.log` lists the deploys. Do not guess: read the evidence.

      Write `/home/labuser/work/day-100/findings.txt` with four lines:

      ```
      culprit_release=<the release that caused it>
      bad_endpoint=<the one path whose requests fail, without the query string>
      first_error=<HH:MM:SS of the first response with a status of 500 or more>
      trigger=<qty_over_10 | every_request | random>
      ```

      `trigger` says which requests fail: only those whose `qty` is above 10, every request, or random ones. Compare the failed requests with the ones that succeeded.
    verification_script: |
      D=/home/labuser/work/day-100
      export PORT=18991
      errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
      cd "$D" || exit 1
      [ -f findings.txt ] || { echo "findings.txt not found"; exit 1; }
      python3 - <<'PY'
      import re, sys
      def fail(m): print(m); sys.exit(1)
      bad = []
      for l in open("logs/app.log"):
          m = re.match(r"^(\S+)T(\d\d:\d\d:\d\d)Z (\S+) (\S+) (\d{3})$", l.strip())
          if m and int(m.group(5)) >= 500: bad.append((m.group(2), m.group(4)))
      if not bad: fail("no failed requests in logs/app.log yet: wait a few seconds")
      first = bad[0][0]
      kv = dict(l.strip().split("=", 1) for l in open("findings.txt") if "=" in l)
      if kv.get("first_error") != first: fail("first_error is the time (HH:MM:SS, UTC) of the first response with a 5xx status in logs/app.log")
      paths = {p.split("?")[0] for _, p in bad}
      if kv.get("bad_endpoint") != sorted(paths)[0] or len(paths) != 1: fail("bad_endpoint is the one path whose requests fail (for example /something)")
      qs = [int(re.search(r"qty=(\d+)", p).group(1)) for _, p in bad]
      trig = "qty_over_10" if all(q > 10 for q in qs) else "unknown"
      if kv.get("trigger") not in ("qty_over_10", "every_request", "random"): fail("trigger must be one of: qty_over_10, every_request, random")
      if kv.get("trigger") != trig: fail("trigger is wrong: compare the quantities of the failed requests with the ones that succeeded")
      dep = [l.split() for l in open("deploy.log")]
      if kv.get("culprit_release") != "1.2.0": fail("culprit_release is wrong: which release was deployed right when the failures started? (see deploy.log)")
      PY
    hint_context: |
      Hint 1: `awk '$4 >= 500' logs/app.log | head` shows the failed requests. The time is field 1 (characters 12 to 19), the path with its query is field 3, the status is field 4.
      Hint 2: Compare `deploy.log` with the time of the first failure: which release went out right then? Then list the successful requests with a large `qty` from the time before that release.
      Hint 3: Cut the query off with `awk '{split($3, a, "?"); print a[1]}'`. For the trigger, look at the `qty` values of the failures and of the successes with `grep 'qty=' | sort | uniq -c`.
    explanation_context: |
      Diagnosis is evidence first, theory second. The three facts you extract answer the questions every responder needs: when did it start (the first failure), what is affected (one endpoint, not the whole service), and what changed (the deploy that coincides with the start). The trigger is the key to the mechanism: failures that follow a property of the request, here a large quantity, point at code, not at infrastructure, and a pattern like that is a gift because it also tells you how to reproduce and test it.
    solution_script: |
      cd /home/labuser/work/day-100
      first=$(awk '$4 >= 500 {print substr($1, 12, 8); exit}' logs/app.log)
      ep=$(awk '$4 >= 500 {split($3, a, "?"); print a[1]; exit}' logs/app.log)
      printf 'culprit_release=1.2.0\nbad_endpoint=%s\nfirst_error=%s\ntrigger=qty_over_10\n' "$ep" "$first" > findings.txt
  - id_key: mitigate
    title: Stop the damage
    points: 25
    is_stateful: true
    description: |
      Restore service now, with the tools you built. The check calls the live service: large quantities must succeed again, the running process must not be the bad release, failures must stop being logged, and `releases/1.2.0` must stay on disk for the postmortem.

      You have `./deploy.sh ARTIFACT` and the artifacts in `artifacts/`. The permanent fix (restoring bulk pricing) comes later; first stop the damage with the smallest safe action.
    verification_script: |
      D=/home/labuser/work/day-100
      export PORT=18991
      errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
      cd "$D" || exit 1
      cur=$(basename "$(readlink -f current)")
      [ "$cur" != 1.2.0 ] || { echo "current still points at the bad release 1.2.0"; exit 1; }
      [ "$(curl -sf --max-time 2 "http://127.0.0.1:$PORT/version")" != 1.2.0 ] || { echo "the running service is still 1.2.0 (switching the link is not enough, the process must be replaced)"; exit 1; }
      for q in 12 20 50 3; do
        [ "$(curl -s -o /dev/null -w '%{http_code}' --max-time 2 "http://127.0.0.1:$PORT/orders?qty=$q")" = 200 ] || { echo "GET /orders?qty=$q still fails"; exit 1; }
      done
      [ -d releases/1.2.0 ] || { echo "keep releases/1.2.0 on disk: the post-mortem needs it"; exit 1; }
      sleep 1.2
      n1=$(errs | wc -l); sleep 1; n2=$(errs | wc -l)
      [ "$n1" = "$n2" ] || { echo "failures are still being logged"; exit 1; }
    hint_context: |
      Hint 1: The last good release is the one before the culprit. Its artifact is in `artifacts/`.
      Hint 2: Switching the `current` symlink is not enough: the old process still has the bad code loaded. Your deploy script restarts the service for you.
      Hint 3: `./deploy.sh artifacts/app-1.1.0.tar.gz`, then `curl localhost:18991/version` and `curl "localhost:18991/orders?qty=20"`.
    explanation_context: |
      During an incident the goal is to stop the damage with the smallest reversible step, not to fix the bug. Rolling back to the previous known good release is that step: it is fast, it was already tested in production, and it can be undone. The bad release stays on disk because the postmortem and the real fix need it. Verifying with a live request, not by reading a symlink, is the habit that separates "I think it is fixed" from "it is fixed".
    solution_script: |
      cd /home/labuser/work/day-100
      ./deploy.sh artifacts/app-1.1.0.tar.gz
  - id_key: postmortem
    title: Write the blameless postmortem
    points: 25
    is_stateful: true
    description: |
      Copy `postmortem-template.md` to `postmortem.md` and fill it in from the evidence in the logs. The check parses it:

      - all eight sections are present and have real content;
      - `Impact` has `Failed requests: N` (the number of 5xx responses in `logs/app.log`, within 2), `Started: HH:MM:SS` (the first failed request) and `Mitigated: HH:MM:SS` (the last failed request), UTC;
      - `Timeline` has at least 3 lines `- HH:MM:SS text` in time order, including the Started and Mitigated times and a mention of the deploy of `1.2.0`;
      - `Root cause` names the release `1.2.0` and the mechanism;
      - `Action items` has at least 3 lines, each with `owner:` and `due:`, and at least one that prevents a repeat (a test, canary, alert or check);
      - it is **blameless**: no names to blame, no words like careless or lazy.
    verification_script: |
      D=/home/labuser/work/day-100
      export PORT=18991
      errs() { grep -E ' [0-9]+$' "$D/logs/app.log" 2>/dev/null | awk '$4 >= 500 {print}'; }
      cd "$D" || exit 1
      [ -f postmortem.md ] || { echo "postmortem.md not found (start from postmortem-template.md)"; exit 1; }
      python3 - <<'PY'
      import re, sys
      def fail(m): print(m); sys.exit(1)
      errs = []
      for l in open("logs/app.log"):
          m = re.match(r"^(\S+)T(\d\d:\d\d:\d\d)Z (\S+) (\S+) (\d{3})$", l.strip())
          if m and int(m.group(5)) >= 500: errs.append(m.group(2))
      if not errs: fail("no failed requests recorded")
      sec = lambda t: int(t[:2]) * 3600 + int(t[3:5]) * 60 + int(t[6:8])
      text = open("postmortem.md").read()
      low = text.lower()
      for w in ("blame", "careless", "lazy", "stupid", "idiot", "incompetent", "fault of", "should have known"):
          if w in low: fail("the postmortem must be blameless: describe what the system and process allowed, not who to blame (found '%s')" % w)
      parts = re.split(r"^## +(.+?)\s*$", text, flags=re.M)
      secs = {parts[i].strip().lower(): parts[i + 1] for i in range(1, len(parts) - 1, 2)}
      need = ["summary", "impact", "timeline", "root cause", "resolution", "what went well", "what went wrong", "action items"]
      for n in need:
          if n not in secs: fail("missing section: ## " + n.title())
          body = "\n".join(l for l in secs[n].split("\n") if l.strip() and not l.strip().startswith("("))
          if len(re.sub(r"\s", "", body)) < 25: fail("section '%s' is empty or too short" % n)
      imp = secs["impact"]
      def field(name, pat):
          m = re.search(r"^%s:[ \t]*(%s)[ \t]*$" % (name, pat), imp, re.M)
          if not m: fail("Impact needs a line '%s: <value>'" % name)
          return m.group(1)
      failed = int(field("Failed requests", r"\d+"))
      if abs(failed - len(errs)) > 2: fail("Failed requests is wrong: count the responses with status 5xx in logs/app.log (expected about %d)" % len(errs))
      st = field("Started", r"\d\d:\d\d:\d\d"); mi = field("Mitigated", r"\d\d:\d\d:\d\d")
      if abs(sec(st) - sec(errs[0])) > 2: fail("Started must be the time of the first failed request (UTC)")
      if abs(sec(mi) - sec(errs[-1])) > 2: fail("Mitigated must be the time of the last failed request (UTC)")
      tl = re.findall(r"^- (\d\d:\d\d:\d\d)[ \t]+(.+)$", secs["timeline"], re.M)
      if len(tl) < 3: fail("the timeline needs at least 3 lines like: - 14:05:09 what happened")
      ts = [sec(t) for t, _ in tl]
      if ts != sorted(ts): fail("timeline entries must be in time order")
      if not any(abs(t - sec(st)) <= 2 for t in ts) or not any(abs(t - sec(mi)) <= 2 for t in ts): fail("the timeline must include the Started and the Mitigated times")
      if not any("1.2.0" in d for _, d in tl): fail("the timeline must mention the deploy of 1.2.0")
      rc = secs["root cause"].lower()
      if "1.2.0" not in rc or not any(w in rc for w in ("qty", "quantity", "bulk", "pricing")): fail("Root cause must name the release (1.2.0) and the mechanism (large quantities / the bulk pricing path)")
      acts = [l for l in secs["action items"].split("\n") if l.strip().startswith("-")]
      if len(acts) < 3: fail("list at least 3 action items, one per line starting with '-'")
      for a in acts:
          if "owner:" not in a.lower() or "due:" not in a.lower(): fail("every action item needs 'owner:' and 'due:' (bad line: %s)" % a.strip()[:60])
      if not any(re.search(r"test|canary|alert|monitor|check", a, re.I) for a in acts): fail("at least one action item must prevent a repeat (a test, a canary, an alert or a check)")
      PY
    hint_context: |
      Hint 1: Count the failures with `awk '$4 >= 500' logs/app.log | wc -l` and get the first and last times from the same list.
      Hint 2: Write the root cause as a chain: what changed (1.2.0 changed pricing), why it broke (quantities above ten raised an error), and why it reached production (no test covered it).
      Hint 3: Good action items are concrete and checkable: "add unit tests for quantities above ten", "alert on the error ratio", "roll new releases out to a canary first". Give each an owner (a team or role, not a person to blame) and a due date.
    explanation_context: |
      A postmortem turns an incident into learning. Blameless means you ask how the system allowed the mistake, not who made it: people act reasonably on what they know, so the fix is a better test, alert or process, not a better person. The facts (counts, times) come from the logs so everyone agrees on what happened. The action items are the point of the whole exercise: each one has an owner and a date, and at least one prevents the same failure from reaching production again. Share it widely; a postmortem nobody reads prevents nothing.
    solution_script: |
      cd /home/labuser/work/day-100
      n=$(awk '$4 >= 500' logs/app.log | wc -l)
      first=$(awk '$4 >= 500 {print substr($1, 12, 8); exit}' logs/app.log)
      last=$(awk '$4 >= 500 {t = substr($1, 12, 8)} END {print t}' logs/app.log)
      cat > postmortem.md <<EOF2
      # Postmortem: orders failed for large quantities after release 1.2.0

      ## Summary
      Release 1.2.0 of the orders service made every order with a quantity above ten fail with a 500 error. It was rolled back by redeploying 1.1.0, after which orders succeeded again.

      ## Impact
      Failed requests: $n
      Started: $first
      Mitigated: $last
      Customers ordering more than ten items received an error; smaller orders were not affected.

      ## Timeline
      - $first first failed request after the deploy of 1.2.0
      - $first the error is visible in logs/app.log, no alert fired
      - $last the rollback to 1.1.0 is live and the last failed request is logged

      ## Root cause
      Release 1.2.0 changed the pricing function so that a quantity above ten raised an exception (the bulk pricing table was missing). The unit tests only covered small quantities, so the pipeline did not catch it.

      ## Resolution
      We redeployed artifact 1.1.0 with deploy.sh. The permanent fix is to restore bulk pricing and to cover it with tests.

      ## What went well
      Logs made the cause clear within minutes, the artifacts of earlier releases were kept, and the scripted deploy made the rollback a single command.

      ## What went wrong
      No test covered large quantities, the health check only looked at /healthz, and no alert fired on the rising error ratio, so the failures were found by reading logs.

      ## Action items
      - owner: orders team due: next sprint action: add unit tests for quantities above ten
      - owner: platform team due: next sprint action: add an alert on the error ratio using scrape.sh
      - owner: platform team due: next sprint action: deploy new releases to a canary first and roll back automatically on errors
      EOF2
---

This is the end of the course, and it is a test of everything in it. A release went out an hour ago, customers are complaining, and the pipeline, the deployment and the monitor you built in the last two days are all you have. You will find out what happened, stop the damage, and write down what the team should learn. The environment is seeded with the result of day 99: a deployed service on port 18991, background traffic, and the logs. Work in `/home/labuser/work/day-100/`.

## Diagnose: when, where, what changed

Start with the facts, in this order: **when** did it start, **what** is affected, **what changed** just before. The log gives the first two directly; the deploy history gives the third. Narrow before you theorise: one endpoint failing for some requests is a very different problem from the whole service being down, and a failure that depends on a property of the request (a large quantity, a certain user) points at code, not at the machine.

```bash
awk '$4 >= 500' logs/app.log | head          # the first failures
cat deploy.log                                # what changed, and when
grep 'qty=' logs/app.log | sort | uniq -c     # which requests succeed, which fail
```

Resist the urge to fix before you understand. A fix based on a guess costs time and can make things worse.

[[lab-task:1]]

## Mitigate: smallest safe step

Stopping the damage and fixing the bug are two different jobs. First **mitigate**: the smallest reversible action that makes users stop failing. A rollback to the last known good release is usually that action: it is quick, it was already running in production, and it is itself easy to undo. Do the real fix afterwards, calmly, with tests. Verify mitigation with a real request against the live service (not by reading a config file), and keep the evidence (the bad release, the logs) for the postmortem.

```bash
./deploy.sh artifacts/app-1.1.0.tar.gz
curl "http://127.0.0.1:18991/orders?qty=20"
```

Tell people what is happening while you work: a short, regular status message ("investigating", "mitigated, monitoring") is part of incident response, and so is writing down times as they happen.

[[lab-task:2]]

## Learn: the blameless postmortem

After the incident, write a postmortem within a few days while memory is fresh. Its job is learning, not punishment: a **blameless** postmortem asks how the system, tests and process allowed the mistake to reach production, because people act reasonably on the information they have. Good ones share a structure: summary, impact (with numbers from the logs), a timeline, root cause, resolution, what went well, what went wrong, and **action items** with an owner and a date. At least one action should stop the same failure from shipping again, for example a test for the case that was missed.

```text
Failed requests: 1387        Started: 14:05:09        Mitigated: 14:12:41
- owner: orders team  due: next sprint  action: add unit tests for quantities above ten
```

Facts come from evidence (counts and times from the logs), judgements come from discussion, and every action item is concrete enough that someone can tick it off. That is the end of the 100 days: you can now build, ship, run and, when it breaks, explain a service.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d100-q1", "type": "mcq",
    "prompt": "An incident is caused by a release. What should the first action of the responder be?",
    "options": [
      {"id": "a", "text": "Stop the damage with the smallest reversible step, usually a rollback to the last good release, and then investigate"},
      {"id": "b", "text": "Write the permanent fix and deploy it as quickly as possible"},
      {"id": "c", "text": "Find out who wrote the change"},
      {"id": "d", "text": "Wait for the postmortem meeting"}
    ],
    "correct": "a",
    "explanation": "Mitigation comes before root-cause fixing: it limits the impact quickly and safely. The real fix and the learning follow when users are no longer hurt." },
  { "id": "d100-q2", "type": "mcq",
    "prompt": "Which action item is best for a postmortem?",
    "options": [
      {"id": "a", "text": "Owner: orders team, due: next sprint, add unit tests for quantities above ten so this case fails the pipeline"},
      {"id": "b", "text": "Be more careful when deploying"},
      {"id": "c", "text": "Remind the developer not to break things"},
      {"id": "d", "text": "Nothing: the incident is over"}
    ],
    "correct": "a",
    "explanation": "A good action item is specific, checkable, owned and dated, and changes the system so the failure cannot silently repeat. Asking people to be more careful is not a control." }
] }
```
