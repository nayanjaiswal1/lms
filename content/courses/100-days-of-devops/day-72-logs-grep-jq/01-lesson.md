---
kind: lesson
id_key: 100-days/day-72/lesson
course: 100-days-of-devops
section: day-72-logs-grep-jq
section_title: "Day 72: Logs with grep, awk and jq"
section_position: 86
title: "Day 72: Reading logs to find an incident"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-obs:1
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-72
    mkdir -p "$D/.orig"
    # gen SEED OUTDIR: deterministic access.log, app.jsonl, syslog.log for 2025-06-01 12:00-13:00 UTC with one incident
    gen() {
    python3 - "$1" "$2" <<'PY'
    import random, sys, json, os
    seed, out = int(sys.argv[1]), sys.argv[2]
    os.makedirs(out, exist_ok=True)
    r = random.Random(seed)
    base = 1748779200
    victim = r.choice(["/checkout", "/api/pay", "/api/invoices"])
    up = r.choice(["payments-db", "ledger-db", "billing-cache"])
    s = 1200 + r.randint(0, 600)
    e = s + 720
    ips = ["198.51.100.%d" % i for i in range(10, 22)]
    paths = ["/", "/api/orders", "/api/items", "/health", "/login", victim]
    hms = lambda t: "%02d:%02d:%02d" % ((base + t) // 3600 % 24, (base + t) % 3600 // 60, (base + t) % 60)
    iso = lambda t: "2025-06-01T%sZ" % hms(t)
    acc, app, sysl = [], [], []
    n = 0
    for t in range(3600):
        for _ in range(r.choice([0, 1, 1, 2])):
            p, ip = r.choice(paths), r.choice(ips)
            st = 404 if r.random() < 0.03 else (500 if r.random() < 0.004 else 200)
            if s <= t < e and p == victim and r.random() < 0.7:
                st = r.choice([502, 504])
            n += 1
            rid = "%016x" % r.getrandbits(64)
            rt = 5.0 + r.random() if st in (502, 504) else r.random() * 0.2
            acc.append('%s - - [01/Jun/2025:%s +0000] "GET %s HTTP/1.1" %d %d %.3f' % (ip, hms(t), p, st, r.randint(200, 5000), rt))
            if st in (502, 504):
                app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": "upstream timeout", "request_id": rid, "upstream": up}))
            elif r.random() < 0.1:
                app.append((t, {"ts": iso(t), "level": "INFO", "service": "api", "msg": "request handled", "request_id": rid}))
    for k, m in enumerate(["retry budget exhausted", "cache refresh failed", "retry budget exhausted", "cache refresh failed", "disk quota near limit"]):
        t = r.randint(0, 3599)
        app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": m, "request_id": "%016x" % r.getrandbits(64)}))
    for k in range(4):
        t = r.randint(0, 3599)
        app.append((t, {"ts": iso(t), "level": "WARN", "service": "api", "msg": "slow query", "request_id": "%016x" % r.getrandbits(64)}))
    noise = [("sshd[812]", "Accepted publickey for deploy from 192.0.2.7"), ("cron[301]", "(root) CMD (run-parts /etc/cron.hourly)"),
             ("systemd[1]", "Started Session 41 of user deploy."), ("nginx[640]", "worker process 702 exited normally"), ("sshd[812]", "Received disconnect from 192.0.2.7")]
    for k in range(36):
        t = r.randint(0, 3599)
        tag, m = r.choice(noise)
        sysl.append((t, "node1 %s: %s" % (tag, m)))
    sysl += [(s - 100, "node1 %s[4121]: memory usage 98%%, evicting cache" % up),
             (s - 90, "node1 kernel: Out of memory: Killed process 4121 (%s) total-vm:4096000kB" % up),
             (s - 89, "node1 systemd[1]: %s.service: Main process exited, code=killed, status=9/KILL" % up),
             (s - 60, "node1 systemd[1]: %s.service: Scheduled restart job, restart counter is at 1." % up),
             (e, "node1 %s[6001]: ready to accept connections" % up)]
    sysl.sort(key=lambda x: x[0])
    app.sort(key=lambda x: x[0])
    open(out + "/access.log", "w").write("\n".join(acc) + "\n")
    open(out + "/app.jsonl", "w").write("\n".join(json.dumps(x[1], separators=(",", ":")) for x in app) + "\n")
    open(out + "/syslog.log", "w").write("\n".join("Jun  1 %s %s" % (hms(x[0]), x[1]) for x in sysl) + "\n")
    PY
    }
    if [ ! -e "$D/.seeded" ]; then
      gen 7 "$D/.orig"
      cp "$D/.orig/access.log" "$D/.orig/app.jsonl" "$D/.orig/syslog.log" "$D/"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: errors-per-minute
    title: Count server errors per minute
    points: 25
    is_stateful: true
    description: |
      Three log files from one hour of an incident are in `/home/labuser/work/day-72/`: `access.log` (web server), `app.jsonl` (application, one JSON object per line) and `syslog.log` (host). Write an executable script `/home/labuser/work/day-72/errors-per-minute.sh` that takes an access log as its first argument and prints one line `HH:MM COUNT` for every minute that has at least one response with a 5xx status, oldest minute first. The status is the number right after the quoted request.


      The checker runs your script on this log and on a different log it generates, so a script that only replays today's numbers fails.
    verification_script: |
      D=/home/labuser/work/day-72
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUTDIR: deterministic access.log, app.jsonl, syslog.log for 2025-06-01 12:00-13:00 UTC with one incident
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json, os
      seed, out = int(sys.argv[1]), sys.argv[2]
      os.makedirs(out, exist_ok=True)
      r = random.Random(seed)
      base = 1748779200
      victim = r.choice(["/checkout", "/api/pay", "/api/invoices"])
      up = r.choice(["payments-db", "ledger-db", "billing-cache"])
      s = 1200 + r.randint(0, 600)
      e = s + 720
      ips = ["198.51.100.%d" % i for i in range(10, 22)]
      paths = ["/", "/api/orders", "/api/items", "/health", "/login", victim]
      hms = lambda t: "%02d:%02d:%02d" % ((base + t) // 3600 % 24, (base + t) % 3600 // 60, (base + t) % 60)
      iso = lambda t: "2025-06-01T%sZ" % hms(t)
      acc, app, sysl = [], [], []
      n = 0
      for t in range(3600):
          for _ in range(r.choice([0, 1, 1, 2])):
              p, ip = r.choice(paths), r.choice(ips)
              st = 404 if r.random() < 0.03 else (500 if r.random() < 0.004 else 200)
              if s <= t < e and p == victim and r.random() < 0.7:
                  st = r.choice([502, 504])
              n += 1
              rid = "%016x" % r.getrandbits(64)
              rt = 5.0 + r.random() if st in (502, 504) else r.random() * 0.2
              acc.append('%s - - [01/Jun/2025:%s +0000] "GET %s HTTP/1.1" %d %d %.3f' % (ip, hms(t), p, st, r.randint(200, 5000), rt))
              if st in (502, 504):
                  app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": "upstream timeout", "request_id": rid, "upstream": up}))
              elif r.random() < 0.1:
                  app.append((t, {"ts": iso(t), "level": "INFO", "service": "api", "msg": "request handled", "request_id": rid}))
      for k, m in enumerate(["retry budget exhausted", "cache refresh failed", "retry budget exhausted", "cache refresh failed", "disk quota near limit"]):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": m, "request_id": "%016x" % r.getrandbits(64)}))
      for k in range(4):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "WARN", "service": "api", "msg": "slow query", "request_id": "%016x" % r.getrandbits(64)}))
      noise = [("sshd[812]", "Accepted publickey for deploy from 192.0.2.7"), ("cron[301]", "(root) CMD (run-parts /etc/cron.hourly)"),
               ("systemd[1]", "Started Session 41 of user deploy."), ("nginx[640]", "worker process 702 exited normally"), ("sshd[812]", "Received disconnect from 192.0.2.7")]
      for k in range(36):
          t = r.randint(0, 3599)
          tag, m = r.choice(noise)
          sysl.append((t, "node1 %s: %s" % (tag, m)))
      sysl += [(s - 100, "node1 %s[4121]: memory usage 98%%, evicting cache" % up),
               (s - 90, "node1 kernel: Out of memory: Killed process 4121 (%s) total-vm:4096000kB" % up),
               (s - 89, "node1 systemd[1]: %s.service: Main process exited, code=killed, status=9/KILL" % up),
               (s - 60, "node1 systemd[1]: %s.service: Scheduled restart job, restart counter is at 1." % up),
               (e, "node1 %s[6001]: ready to accept connections" % up)]
      sysl.sort(key=lambda x: x[0])
      app.sort(key=lambda x: x[0])
      open(out + "/access.log", "w").write("\n".join(acc) + "\n")
      open(out + "/app.jsonl", "w").write("\n".join(json.dumps(x[1], separators=(",", ":")) for x in app) + "\n")
      open(out + "/syslog.log", "w").write("\n".join("Jun  1 %s %s" % (hms(x[0]), x[1]) for x in sysl) + "\n")
      PY
      }
      gen 99 "$T/alt"
      run() { timeout 20 bash "$@" 2>/dev/null </dev/null; }
      S=$D/errors-per-minute.sh
      [ -s "$S" ] || exit 1
      python3 - "$T/alt/access.log" > "$T/want" <<'PY'
      import sys, collections
      c = collections.Counter()
      for l in open(sys.argv[1]):
          st = l.split('"')[2].split()[0]
          if st.startswith("5"):
              c[l.split("[")[1].split()[0][12:17]] += 1
      for k in sorted(c): print(k, c[k])
      PY
      [ -s "$T/want" ] || exit 1
      run "$S" "$T/alt/access.log" > "$T/got" || exit 1
      cmp -s "$T/got" "$T/want" || exit 1
      # a second, different input: the lab's own log
      python3 - "$D/.orig/access.log" > "$T/want2" <<'PY'
      import sys, collections
      c = collections.Counter()
      for l in open(sys.argv[1]):
          if l.split('"')[2].split()[0].startswith("5"):
              c[l.split("[")[1].split()[0][12:17]] += 1
      for k in sorted(c): print(k, c[k])
      PY
      run "$S" "$D/.orig/access.log" > "$T/got2" || exit 1
      cmp -s "$T/got2" "$T/want2"
    hint_context: |
      Hint 1: A line looks like `198.51.100.10 - - [01/Jun/2025:12:00:03 +0000] "GET /login HTTP/1.1" 200 2171 0.084`. Splitting on the double quote puts the status at the start of the third field.
      Hint 2: In `awk -F'"'` the third field is ` 200 2171 0.084`, so `split($3, a, " ")` gives the status in `a[1]`; test it with `a[1] ~ /^5/`. The minute is characters 13 to 17 of the timestamp after the `[`.
      Hint 3: Count in an array (`c[minute]++`), print it in an `END` block and pipe through `sort`. Do not hard-code minutes: the checker uses another log.
    explanation_context: |
      An access log is a table in disguise: fields separated by spaces and quotes. `awk` is the right tool for "group by one column and count", and `-F'"'` is a common trick to get at the request and the status without a regex for the whole line. Counting 5xx per minute turns thousands of lines into a shape you can read: a flat line with a sudden wall of errors. The checker's second log has a different incident, so only a script that really parses the lines passes.
    solution_script: |
      cat > /home/labuser/work/day-72/errors-per-minute.sh <<'SH'
      #!/bin/bash
      # usage: errors-per-minute.sh access.log -> "HH:MM COUNT" for each minute with a 5xx
      awk -F'"' '{ split($3, a, " "); if (a[1] ~ /^5/) { split($1, b, "[ []"); t = substr(b[5], 13, 5) ; c[t]++ } }
        END { for (t in c) print t, c[t] }' "$1" | sort
      SH
      chmod +x /home/labuser/work/day-72/errors-per-minute.sh
  - id_key: error-summary
    title: Summarise errors from JSON logs
    points: 25
    is_stateful: true
    description: |
      `app.jsonl` has one JSON object per line with `ts`, `level`, `msg` and other fields. Write an executable script `/home/labuser/work/day-72/error-summary.sh` that takes a JSONL file and prints `COUNT MSG` (a single space between them) for every message at `level` `ERROR`, most frequent first and alphabetical by message when counts are equal. Only the `level` field decides: an INFO line whose text contains the word ERROR must not count.
    verification_script: |
      D=/home/labuser/work/day-72
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUTDIR: deterministic access.log, app.jsonl, syslog.log for 2025-06-01 12:00-13:00 UTC with one incident
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json, os
      seed, out = int(sys.argv[1]), sys.argv[2]
      os.makedirs(out, exist_ok=True)
      r = random.Random(seed)
      base = 1748779200
      victim = r.choice(["/checkout", "/api/pay", "/api/invoices"])
      up = r.choice(["payments-db", "ledger-db", "billing-cache"])
      s = 1200 + r.randint(0, 600)
      e = s + 720
      ips = ["198.51.100.%d" % i for i in range(10, 22)]
      paths = ["/", "/api/orders", "/api/items", "/health", "/login", victim]
      hms = lambda t: "%02d:%02d:%02d" % ((base + t) // 3600 % 24, (base + t) % 3600 // 60, (base + t) % 60)
      iso = lambda t: "2025-06-01T%sZ" % hms(t)
      acc, app, sysl = [], [], []
      n = 0
      for t in range(3600):
          for _ in range(r.choice([0, 1, 1, 2])):
              p, ip = r.choice(paths), r.choice(ips)
              st = 404 if r.random() < 0.03 else (500 if r.random() < 0.004 else 200)
              if s <= t < e and p == victim and r.random() < 0.7:
                  st = r.choice([502, 504])
              n += 1
              rid = "%016x" % r.getrandbits(64)
              rt = 5.0 + r.random() if st in (502, 504) else r.random() * 0.2
              acc.append('%s - - [01/Jun/2025:%s +0000] "GET %s HTTP/1.1" %d %d %.3f' % (ip, hms(t), p, st, r.randint(200, 5000), rt))
              if st in (502, 504):
                  app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": "upstream timeout", "request_id": rid, "upstream": up}))
              elif r.random() < 0.1:
                  app.append((t, {"ts": iso(t), "level": "INFO", "service": "api", "msg": "request handled", "request_id": rid}))
      for k, m in enumerate(["retry budget exhausted", "cache refresh failed", "retry budget exhausted", "cache refresh failed", "disk quota near limit"]):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": m, "request_id": "%016x" % r.getrandbits(64)}))
      for k in range(4):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "WARN", "service": "api", "msg": "slow query", "request_id": "%016x" % r.getrandbits(64)}))
      noise = [("sshd[812]", "Accepted publickey for deploy from 192.0.2.7"), ("cron[301]", "(root) CMD (run-parts /etc/cron.hourly)"),
               ("systemd[1]", "Started Session 41 of user deploy."), ("nginx[640]", "worker process 702 exited normally"), ("sshd[812]", "Received disconnect from 192.0.2.7")]
      for k in range(36):
          t = r.randint(0, 3599)
          tag, m = r.choice(noise)
          sysl.append((t, "node1 %s: %s" % (tag, m)))
      sysl += [(s - 100, "node1 %s[4121]: memory usage 98%%, evicting cache" % up),
               (s - 90, "node1 kernel: Out of memory: Killed process 4121 (%s) total-vm:4096000kB" % up),
               (s - 89, "node1 systemd[1]: %s.service: Main process exited, code=killed, status=9/KILL" % up),
               (s - 60, "node1 systemd[1]: %s.service: Scheduled restart job, restart counter is at 1." % up),
               (e, "node1 %s[6001]: ready to accept connections" % up)]
      sysl.sort(key=lambda x: x[0])
      app.sort(key=lambda x: x[0])
      open(out + "/access.log", "w").write("\n".join(acc) + "\n")
      open(out + "/app.jsonl", "w").write("\n".join(json.dumps(x[1], separators=(",", ":")) for x in app) + "\n")
      open(out + "/syslog.log", "w").write("\n".join("Jun  1 %s %s" % (hms(x[0]), x[1]) for x in sysl) + "\n")
      PY
      }
      gen 99 "$T/alt"
      run() { timeout 20 bash "$@" 2>/dev/null </dev/null; }
      S=$D/error-summary.sh
      [ -s "$S" ] || exit 1
      ref() { python3 - "$1" <<'PY'
      import sys, json, collections
      c = collections.Counter(json.loads(l)["msg"] for l in open(sys.argv[1]) if json.loads(l)["level"] == "ERROR")
      for m, n in sorted(c.items(), key=lambda x: (-x[1], x[0])): print(n, m)
      PY
      }
      for f in "$T/alt/app.jsonl" "$D/.orig/app.jsonl"; do
        ref "$f" > "$T/want"; [ -s "$T/want" ] || exit 1
        run "$S" "$f" > "$T/got" || exit 1
        cmp -s "$T/got" "$T/want" || exit 1
      done
      # only ERROR events count: a file with a WARN/INFO message that mentions "ERROR" in its text must not be counted
      printf '%s\n' '{"ts":"2025-06-01T12:00:00Z","level":"INFO","msg":"ERROR page cached"}' '{"ts":"2025-06-01T12:00:01Z","level":"ERROR","msg":"boom"}' > "$T/edge.jsonl"
      [ "$(run "$S" "$T/edge.jsonl")" = "1 boom" ]
    hint_context: |
      Hint 1: `jq -r 'select(.level == "ERROR") | .msg' app.jsonl` prints the message of every error. Test the field, not the line text.
      Hint 2: `sort | uniq -c` counts runs of equal lines; `sort -k1,1nr -k2` then orders by count descending and message ascending. `uniq -c` pads the count with leading spaces.
      Hint 3: Strip the padding: `sed -E 's/^ *([0-9]+) /\1 /'`. Pipeline: `jq -r ... "$1" | sort | uniq -c | sort -k1,1nr -k2 | sed -E ...`.
    explanation_context: |
      Structured logs make filtering exact: `jq` tests the `level` field, while `grep ERROR` also hits any line that merely mentions the word (a message, a user name, a URL). `sort | uniq -c | sort -rn` is the classic top-N pipeline for any stream of values. The checker includes a line that mentions ERROR at level INFO and an input with tied counts, which a text search or a bare `sort -rn` gets wrong.
    solution_script: |
      cat > /home/labuser/work/day-72/error-summary.sh <<'SH'
      #!/bin/bash
      # usage: error-summary.sh app.jsonl -> "COUNT MSG" for ERROR events, most frequent first
      jq -r 'select(.level == "ERROR") | .msg' "$1" | sort | uniq -c | sort -k1,1nr -k2 | sed -E 's/^ *([0-9]+) /\1 /'
      SH
      chmod +x /home/labuser/work/day-72/error-summary.sh
  - id_key: window
    title: Slice a syslog by time and unit
    points: 25
    is_stateful: true
    description: |
      `journalctl --since` and `--until` and `-u UNIT` are not available on a plain log file, so build the same thing. Write an executable script `/home/labuser/work/day-72/window.sh` used as `window.sh syslog.log START END [UNIT]`. It prints the complete lines whose time (`HH:MM:SS`, the third field) is between START and END inclusive and, if UNIT is given, whose tag equals UNIT. The tag is the fifth field without its trailing colon and without a `[pid]` suffix: `sshd[812]:` has the tag `sshd`, `kernel:` has the tag `kernel`. A UNIT must match the whole tag, not part of it or the message text.
    verification_script: |
      D=/home/labuser/work/day-72
      T=$(mktemp -d)
      trap 'rm -rf "$T"' EXIT
      # gen SEED OUTDIR: deterministic access.log, app.jsonl, syslog.log for 2025-06-01 12:00-13:00 UTC with one incident
      gen() {
      python3 - "$1" "$2" <<'PY'
      import random, sys, json, os
      seed, out = int(sys.argv[1]), sys.argv[2]
      os.makedirs(out, exist_ok=True)
      r = random.Random(seed)
      base = 1748779200
      victim = r.choice(["/checkout", "/api/pay", "/api/invoices"])
      up = r.choice(["payments-db", "ledger-db", "billing-cache"])
      s = 1200 + r.randint(0, 600)
      e = s + 720
      ips = ["198.51.100.%d" % i for i in range(10, 22)]
      paths = ["/", "/api/orders", "/api/items", "/health", "/login", victim]
      hms = lambda t: "%02d:%02d:%02d" % ((base + t) // 3600 % 24, (base + t) % 3600 // 60, (base + t) % 60)
      iso = lambda t: "2025-06-01T%sZ" % hms(t)
      acc, app, sysl = [], [], []
      n = 0
      for t in range(3600):
          for _ in range(r.choice([0, 1, 1, 2])):
              p, ip = r.choice(paths), r.choice(ips)
              st = 404 if r.random() < 0.03 else (500 if r.random() < 0.004 else 200)
              if s <= t < e and p == victim and r.random() < 0.7:
                  st = r.choice([502, 504])
              n += 1
              rid = "%016x" % r.getrandbits(64)
              rt = 5.0 + r.random() if st in (502, 504) else r.random() * 0.2
              acc.append('%s - - [01/Jun/2025:%s +0000] "GET %s HTTP/1.1" %d %d %.3f' % (ip, hms(t), p, st, r.randint(200, 5000), rt))
              if st in (502, 504):
                  app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": "upstream timeout", "request_id": rid, "upstream": up}))
              elif r.random() < 0.1:
                  app.append((t, {"ts": iso(t), "level": "INFO", "service": "api", "msg": "request handled", "request_id": rid}))
      for k, m in enumerate(["retry budget exhausted", "cache refresh failed", "retry budget exhausted", "cache refresh failed", "disk quota near limit"]):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "ERROR", "service": "api", "msg": m, "request_id": "%016x" % r.getrandbits(64)}))
      for k in range(4):
          t = r.randint(0, 3599)
          app.append((t, {"ts": iso(t), "level": "WARN", "service": "api", "msg": "slow query", "request_id": "%016x" % r.getrandbits(64)}))
      noise = [("sshd[812]", "Accepted publickey for deploy from 192.0.2.7"), ("cron[301]", "(root) CMD (run-parts /etc/cron.hourly)"),
               ("systemd[1]", "Started Session 41 of user deploy."), ("nginx[640]", "worker process 702 exited normally"), ("sshd[812]", "Received disconnect from 192.0.2.7")]
      for k in range(36):
          t = r.randint(0, 3599)
          tag, m = r.choice(noise)
          sysl.append((t, "node1 %s: %s" % (tag, m)))
      sysl += [(s - 100, "node1 %s[4121]: memory usage 98%%, evicting cache" % up),
               (s - 90, "node1 kernel: Out of memory: Killed process 4121 (%s) total-vm:4096000kB" % up),
               (s - 89, "node1 systemd[1]: %s.service: Main process exited, code=killed, status=9/KILL" % up),
               (s - 60, "node1 systemd[1]: %s.service: Scheduled restart job, restart counter is at 1." % up),
               (e, "node1 %s[6001]: ready to accept connections" % up)]
      sysl.sort(key=lambda x: x[0])
      app.sort(key=lambda x: x[0])
      open(out + "/access.log", "w").write("\n".join(acc) + "\n")
      open(out + "/app.jsonl", "w").write("\n".join(json.dumps(x[1], separators=(",", ":")) for x in app) + "\n")
      open(out + "/syslog.log", "w").write("\n".join("Jun  1 %s %s" % (hms(x[0]), x[1]) for x in sysl) + "\n")
      PY
      }
      gen 99 "$T/alt"
      run() { timeout 20 bash "$@" 2>/dev/null </dev/null; }
      S=$D/window.sh
      [ -s "$S" ] || exit 1
      ref() { python3 - "$@" <<'PY'
      import sys, re
      f, a, b = sys.argv[1:4]
      u = sys.argv[4] if len(sys.argv) > 4 else None
      for l in open(f):
          p = l.split(None, 5)
          tag = re.sub(r"\[\d+\]$", "", p[4].rstrip(":"))
          if a <= p[2] <= b and (u is None or tag == u):
              sys.stdout.write(l)
      PY
      }
      # the incident window of the alt log starts between 12:20 and 12:30; use fixed windows that always contain events
      chk() { ref "$@" > "$T/want"; run "$S" "$@" > "$T/got" || return 1; cmp -s "$T/got" "$T/want"; }
      for f in "$T/alt/syslog.log" "$D/.orig/syslog.log"; do
        chk "$f" 12:00:00 12:59:59 || exit 1
        chk "$f" 12:15:00 12:35:00 || exit 1
        chk "$f" 12:15:00 12:35:00 kernel || exit 1
        chk "$f" 12:00:00 12:59:59 systemd || exit 1
        chk "$f" 12:00:00 12:59:59 sshd || exit 1
      done
      # the unit filter must be exact: a prefix is not a match
      [ -n "$(ref "$T/alt/syslog.log" 12:00:00 12:59:59 sshd)" ] || exit 1
      [ -z "$(run "$S" "$T/alt/syslog.log" 12:00:00 12:59:59 ssh)" ]
    hint_context: |
      Hint 1: A line is `Jun  1 12:25:14 node1 kernel: Out of memory ...`. With awk's default field splitting the time is `$3` and the tag is `$5`.
      Hint 2: Zero padded times compare correctly as strings, so `$3 >= a && $3 <= b` works. Pass the arguments with `-v a="$2" -v b="$3" -v u="${4:-}"`.
      Hint 3: Normalise the tag before comparing: `tag = $5; sub(/:$/, "", tag); sub(/\[[0-9]+\]$/, "", tag)`, then `u == "" || tag == u`.
    explanation_context: |
      Incident analysis is mostly narrowing: pick the minutes around the symptom, then one component. Comparing `HH:MM:SS` strings works because the fields are zero padded, and matching the tag exactly (rather than `grep sshd`) avoids pulling in lines that only mention the unit in their text. The checker uses different logs and a prefix of a unit name, which must match nothing.
    solution_script: |
      cat > /home/labuser/work/day-72/window.sh <<'SH'
      #!/bin/bash
      # usage: window.sh syslog.log START END [UNIT]   (times HH:MM:SS, inclusive)
      awk -v a="$2" -v b="$3" -v u="${4:-}" '{
        tag = $5; sub(/:$/, "", tag); sub(/\[[0-9]+\]$/, "", tag)
        if ($3 >= a && $3 <= b && (u == "" || tag == u)) print
      }' "$1"
      SH
      chmod +x /home/labuser/work/day-72/window.sh
  - id_key: incident
    title: Find the cause of the incident
    points: 25
    is_stateful: true
    description: |
      Use your three scripts on the real logs and work out what happened. Write `/home/labuser/work/day-72/incident.txt` with exactly three lines: `start=HH:MM:SS` (the time of the first event in `syslog.log` that is the root cause, not the first symptom), `upstream=NAME` (the component that failed, as it appears in that event) and `path=/PATH` (the request path with the most 5xx responses in `access.log`). Do not edit the three log files.
    verification_script: |
      D=/home/labuser/work/day-72
      F=$D/incident.txt
      [ -s "$F" ] || exit 1
      for f in access.log app.jsonl syslog.log; do cmp -s "$D/$f" "$D/.orig/$f" || exit 1; done   # evidence untouched
      want_start=$(grep 'Out of memory' "$D/.orig/syslog.log" | head -1 | awk '{print $3}')
      want_up=$(grep 'Out of memory' "$D/.orig/syslog.log" | head -1 | sed -E 's/.*\(([^)]*)\).*/\1/')
      want_path=$(awk -F'"' '{split($3,a," "); if (a[1] ~ /^5/) { split($2,r," "); c[r[2]]++ } } END { m=0; for (p in c) if (c[p] > m) { m=c[p]; best=p } print best }' "$D/.orig/access.log")
      [ -n "$want_start" ] && [ -n "$want_up" ] && [ -n "$want_path" ] || exit 1
      [ "$(grep -c . "$F")" = 3 ] || exit 1
      grep -qx "start=$want_start" "$F" && grep -qx "upstream=$want_up" "$F" && grep -qx "path=$want_path" "$F"
    hint_context: |
      Hint 1: Start with `errors-per-minute.sh access.log` to find when the 5xx wall begins, then look at `app.jsonl` for what the errors say.
      Hint 2: The error messages name an upstream. Look in `syslog.log` for what happened to that component shortly before the first errors: `window.sh syslog.log 12:15:00 12:35:00`.
      Hint 3: The root cause is the host killing the process for using too much memory (`grep -i 'out of memory' syslog.log`). The path with the most 5xx: `awk -F'"' '...'` or reuse your first script's idea, counting `$2`'s second word instead of the minute.
    explanation_context: |
      Symptoms and causes appear in different logs at different times: users see 5xx on one path, the application reports an upstream timeout, and a minute and a half earlier the kernel killed that upstream for running out of memory. Working backwards from the first error to the first unusual event on the host is the core of log analysis. The checker recomputes the answers from the untouched originals, so there is nothing to copy.
    solution_script: |
      cd /home/labuser/work/day-72
      start=$(grep 'Out of memory' syslog.log | head -1 | awk '{print $3}')
      up=$(grep 'Out of memory' syslog.log | head -1 | sed -E 's/.*\(([^)]*)\).*/\1/')
      path=$(awk -F'"' '{split($3,a," "); if (a[1] ~ /^5/) { split($2,r," "); c[r[2]]++ } } END { m=0; for (p in c) if (c[p] > m) { m=c[p]; best=p } print best }' access.log)
      printf 'start=%s\nupstream=%s\npath=%s\n' "$start" "$up" "$path" > incident.txt
---

Metrics tell you that something is wrong; logs tell you what. Most of the time they are plain text files, and the fastest way to understand an incident is a handful of small tools used well. Today you get one hour of logs from three sources and a service that broke part way through it.

## The three kinds of log you will meet

A web server writes an access log: one line per request, fixed columns (client, time, request, status, size, duration). An application writes events, ideally as JSON, one per line (JSONL). The host writes a system log (syslog, or the journal): time, host, a tag such as `sshd[812]` or `kernel`, and a message. `journalctl` queries the journal with `--since`, `--until` and `-u UNIT`; on a plain syslog file you do the same with a few lines of `awk`. The working tools are `grep` for a quick search, `awk` for columns and counting, `sort | uniq -c` for top-N, and `jq` for JSON.

## Counting what matters: errors over time

A log of thousands of lines is unreadable, but a count per minute is not. The status code is the number after the quoted request; any status from 500 to 599 is a server error. Grouping by minute shows when a problem started, which is the first thing you need to know.

```bash
awk -F'"' '{split($3, a, " "); print a[1]}' access.log | sort | uniq -c    # status histogram
```

[[lab-task:1]]

## Structured logs and `jq`

When each line is JSON, you filter on fields rather than guessing with text patterns: `jq -c 'select(.level == "ERROR")' app.jsonl`. Counting messages is the same top-N pipeline as before. The advantage over `grep` is exactness: `grep ERROR` also matches a message that merely contains the word.

[[lab-task:2]]

## Time windows and units

Once you know when it started, narrow to the minutes around it, and then to one component. `journalctl --since "12:15" --until "12:35" -u payments-db` is the shape of that question. A log file with zero padded timestamps lets you compare times as strings, and the tag field plays the role of the unit.

[[lab-task:3]]

## Putting it together

Work backwards from the symptom. What path is failing? What does the application say the cause is? What did the host log just before the first error? The answer is usually a single line in the log you were not looking at first.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d72-q1", "type": "mcq",
    "prompt": "The first 5xx appears at 12:26. The kernel log shows a process killed for memory at 12:25. Which is the root cause and which is the symptom?",
    "options": [
      {"id": "a", "text": "The killed process is the cause; the 5xx responses are the symptom"},
      {"id": "b", "text": "The 5xx responses are the cause; the kill is the symptom"},
      {"id": "c", "text": "Both are causes of each other"},
      {"id": "d", "text": "Neither; log order says nothing about causes"}
    ],
    "correct": "a",
    "explanation": "The earlier host event explains the later user-visible errors. You still confirm the link by checking that the failing upstream is the process that was killed." },
  { "id": "d72-q2", "type": "mcq",
    "prompt": "Why is `jq 'select(.level == \"ERROR\")'` better than `grep ERROR` on a JSON log?",
    "options": [
      {"id": "a", "text": "It tests the level field, so INFO lines that mention the word are not matched"},
      {"id": "b", "text": "It is always faster"},
      {"id": "c", "text": "It sorts the output by time"},
      {"id": "d", "text": "It works on logs that are not JSON"}
    ],
    "correct": "a",
    "explanation": "Field tests are exact; a text search matches every line that contains the word anywhere." }
] }
```
