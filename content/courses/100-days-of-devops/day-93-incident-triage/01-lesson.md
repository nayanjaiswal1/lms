---
kind: lesson
id_key: 100-days/day-93/lesson
course: 100-days-of-devops
section: day-93-incident-triage
section_title: "Day 93: Incident triage"
section_position: 111
title: "Day 93: Triage an outage from the evidence"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-93
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      # The service repo: four deploys, one of them breaks production at 10:47.
      rm -rf "$D/svc"; mkdir -p "$D/svc"; cd "$D/svc"
      export GIT_AUTHOR_NAME=dev GIT_AUTHOR_EMAIL=dev@example.com GIT_COMMITTER_NAME=dev GIT_COMMITTER_EMAIL=dev@example.com
      git init -q -b main; git config user.name student; git config user.email student@example.com
      cat > config.yaml <<'CFG'
    service: orders-svc
    log_level: info
    pool_size: 20
    queue: orders
    timeout_ms: 500
    CFG
      c() { GIT_AUTHOR_DATE="2026-03-02T$1:00Z" GIT_COMMITTER_DATE="2026-03-02T$1:00Z" git commit -qam "$2"; }
      git add config.yaml; GIT_AUTHOR_DATE="2026-03-02T09:30:00Z" GIT_COMMITTER_DATE="2026-03-02T09:30:00Z" git commit -qm "initial config"
      sed -i 's/^log_level: info/log_level: debug/' config.yaml;  c 10:05 "chore: verbose logging while we tune the cache"
      sed -i 's/^pool_size: 20/pool_size: 2/' config.yaml;        c 10:46 "perf: shrink the database pool to save memory"
      sed -i 's/^timeout_ms: 500/timeout_ms: 800/' config.yaml;   c 11:20 "tune: raise the request timeout"
      git log --format=%H --reverse > "$D/.orig/hashes.txt"
      git log --format='%cI %h %s' --reverse | sed 's/+00:00/Z/' > "$D/deploy.log"
      cd "$D"
      python3 - "$D" <<'PY'
    import random, sys
    D = sys.argv[1]; r = random.Random(93)
    eps = [("/api/orders", 35), ("/api/cart", 30), ("/api/search", 25), ("/healthz", 10)]
    pool = [e for e, w in eps for _ in range(w)]
    acc, app = [], []
    for sec in range(0, 7200):
        h, m, s = 10 + sec // 3600, sec % 3600 // 60, sec % 60
        ts = "2026-03-02T%02d:%02d:%02dZ" % (h, m, s)
        for _ in range(1 if r.random() < 0.85 else 0):
            ep = r.choice(pool)
            bad_window = sec >= 47 * 60
            p5 = {"/api/orders": 0.9, "/api/cart": 0.6}.get(ep, 0.0) if bad_window else 0.0
            blip = (31 * 60 <= sec < 32 * 60) and ep != "/healthz"      # a one minute blip, recovers by itself
            if blip and r.random() < 0.30: p5 = max(p5, 1.0)
            if r.random() < 0.01 and ep != "/healthz": p5 = 1.0         # background noise
            if r.random() < p5:
                lat = r.randint(4900, 5100) if bad_window and not blip else r.randint(300, 900)
                acc.append("%s GET %s 503 %dms" % (ts, ep, lat))
                if bad_window: app.append("%s ERROR db: pool exhausted: waited 5000ms for a connection (in_use=2 max=2)" % ts)
                else: app.append("%s ERROR upstream: connection reset by peer" % ts)
            else:
                acc.append("%s GET %s 200 %dms" % (ts, ep, r.randint(8, 60) if ep != "/api/search" else r.randint(20, 90)))
        if sec >= 5 * 60 and sec % 97 == 0:
            app.append("%s WARN cache: miss ratio %d%% above 40%%" % (ts, r.randint(41, 70)))
        if sec % 600 == 0:
            app.append("%s INFO scheduler: heartbeat ok" % ts)
    open(D + "/access.log", "w").write("\n".join(acc) + "\n")
    open(D + "/app.log", "w").write("\n".join(sorted(app)) + "\n")
    PY
      cp access.log app.log deploy.log .orig/
      cat > README.txt <<'EOF2'
    Day 93: orders-svc went down at about 10:47 on 2026-03-02 (UTC).
      access.log   one line per request: time method path status latency
      app.log      the application log
      deploy.log   when each commit of svc/ went to production
      svc/         the service configuration repository
    EOF2
      touch .seeded
    fi
  tasks:
  - id_key: timeline
    title: Find when it started and what is broken
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-93/` the checkout service `orders-svc` fell over on 2026-03-02. `access.log` has one line per request (`time method path status latency`).

      Write `/home/labuser/work/day-93/timeline.txt` with exactly two lines:

      ```
      first_bad_minute=HH:MM
      bad_endpoints=/path1,/path2
      ```

      `first_bad_minute` is the first minute (UTC) after which **every** minute has 20 percent or more 5xx responses until the end of the log. A one minute blip that recovers does not count. `bad_endpoints` are the paths with 20 percent or more 5xx responses from that minute to the end, sorted alphabetically, comma separated, no spaces.
    verification_script: |
      cd /home/labuser/work/day-93 || exit 1
      [ -f timeline.txt ] || { echo "timeline.txt not found"; exit 1; }
      python3 - <<'PY'
      import sys, collections
      def fail(m): print(m); sys.exit(1)
      per = collections.OrderedDict()
      rows = []
      for l in open(".orig/access.log"):
          t, _, ep, st, lat = l.split()
          rows.append((t, ep, st)); a = per.setdefault(t[11:16], [0, 0]); a[0] += 1; a[1] += st[0] == "5"
      bad = {m: v[1] * 5 >= v[0] for m, v in per.items()}
      mins = list(per)
      first = next(m for i, m in enumerate(mins) if all(bad[x] for x in mins[i:]))
      by = collections.defaultdict(lambda: [0, 0])
      for t, ep, st in rows:
          if t[11:16] >= first: by[ep][0] += 1; by[ep][1] += st[0] == "5"
      eps = sorted(e for e, v in by.items() if v[1] * 5 >= v[0])
      kv = {}
      for l in open("timeline.txt"):
          if "=" in l: k, v = l.strip().split("=", 1); kv[k.strip()] = v.strip()
      if kv.get("first_bad_minute") != first: fail("first_bad_minute is wrong: it is the first minute after which every minute stays at 20 percent errors or more")
      if kv.get("bad_endpoints") != ",".join(eps): fail("bad_endpoints is wrong: list the paths with 20 percent or more 5xx from that minute to the end, sorted, comma separated, no spaces")
      PY
    hint_context: |
      Hint 1: Count requests and 5xx responses per minute. The minute is characters 12 to 16 of the timestamp: `awk '{ m=substr($1,12,5); n[m]++; if ($4 ~ /^5/) e[m]++ } END { for (m in n) print m, n[m], e[m]+0 }' access.log | sort`.
      Hint 2: There is a short blip earlier that recovers by itself, and a trickle of ordinary errors all day. Look for the minute after which the ratio never drops below 20 percent again.
      Hint 3: Once you have the minute, restrict the same per-minute counting to the lines from that minute on, but group by the path (`$3`) instead of the minute.
    explanation_context: |
      Triage starts with a timeline, because the cause is always something that happened just before the first symptom. The ratio per minute separates a real outage from noise: a constant trickle of errors is normal, a blip that recovers is a retry storm or a deploy, and a ratio that jumps and stays is a change in the system. Grouping the damage by endpoint shows the blast radius, and here it also hints at the cause: the paths that need the database fail, while search, which is served from a cache, stays healthy.
    solution_script: |
      cd /home/labuser/work/day-93
      awk '{ m=substr($1,12,5); n[m]++; if ($4 ~ /^5/) e[m]++ } END { for (m in n) print m, n[m], e[m]+0 }' access.log | sort > /tmp/permin.txt
      # last minute that is below 20 percent, the next one is where the outage starts
      last_ok=$(awk '$3*5 < $2 {m=$1} END {print m}' /tmp/permin.txt)
      first=$(awk -v l="$last_ok" '$1 > l {print $1; exit}' /tmp/permin.txt)
      eps=$(awk -v f="$first" '{ m=substr($1,12,5); if (m >= f) { n[$3]++; if ($4 ~ /^5/) e[$3]++ } } END { for (p in n) if (e[p]*5 >= n[p]) print p }' access.log | sort | paste -sd, -)
      printf 'first_bad_minute=%s\nbad_endpoints=%s\n' "$first" "$eps" > timeline.txt
  - id_key: culprit
    title: Name the change that caused it
    points: 25
    is_stateful: true
    description: |
      `svc/` is the git repository of the service configuration and `deploy.log` shows when each commit went to production. Find the commit that caused the outage and the failure mode that `app.log` shows.

      Write `/home/labuser/work/day-93/culprit.txt` with two lines: the commit hash (at least 7 characters), and `cause=` followed by one of `pool_exhausted`, `disk_full`, `dns_failure`, `bad_certificate`.

      Do not choose a commit because of its message: one deploy was only noise, and one came after the outage had already started.
    verification_script: |
      cd /home/labuser/work/day-93 || exit 1
      [ -f culprit.txt ] || { echo "culprit.txt not found"; exit 1; }
      truth=$(git -C svc log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)
      [ -n "$truth" ] || { echo "cannot find the culprit in svc/ (was the history rewritten?)"; exit 1; }
      got=$(sed -n 1p culprit.txt | tr -d '[:space:]')
      case "$got" in *[!0-9a-f]*|"") echo "line 1 of culprit.txt must be a commit hash"; exit 1;; esac
      [ ${#got} -ge 7 ] || { echo "the hash needs at least 7 characters"; exit 1; }
      case "$truth" in "$got"*) ;; *) echo "that commit is not the one that started the outage"; exit 1;; esac
      grep -qx 'cause=pool_exhausted' culprit.txt || { echo "line 2 must be cause=<one of: pool_exhausted, disk_full, dns_failure, bad_certificate>, matching what app.log shows"; exit 1; }
    hint_context: |
      Hint 1: Compare the deploy times in `deploy.log` with the first bad minute you found. The suspect is the deploy right before it.
      Hint 2: `git -C svc show <hash>` shows exactly what a deploy changed. `grep ERROR app.log | head` shows what the application complained about.
      Hint 3: The error message in `app.log` names the resource that ran out. Match it to the setting that the commit changed.
    explanation_context: |
      Work backwards from the first symptom: what changed in the minutes before it? A deploy log joined with the history of the repository answers that in seconds. Two deploys are decoys on purpose. The first changed logging, which is noisy but harmless; the last came after the outage began, so it cannot be the cause. The application log then confirms the mechanism: with a database pool of 2, every slow query holds a connection and the rest wait five seconds and fail, which is exactly what `pool exhausted: waited 5000ms` says. Cause and effect must agree in time and in the log text.
    solution_script: |
      cd /home/labuser/work/day-93
      { git -C svc log -G'^pool_size: 2$' --format=%h --reverse -- config.yaml | head -1; echo cause=pool_exhausted; } > culprit.txt
  - id_key: rollback
    title: Roll back the culprit, keep everything else
    points: 25
    is_stateful: true
    description: |
      Restore service by undoing the culprit commit in `/home/labuser/work/day-93/svc` with a **new commit** that reverts it. The history must stay intact (never `reset` a shared branch), the working tree must be clean, and the changes that came before and after the culprit (`log_level: debug` and `timeout_ms: 800`) must stay.
    verification_script: |
      cd /home/labuser/work/day-93/svc || exit 1
      [ -z "$(git status --porcelain)" ] || { echo "the working tree has uncommitted changes: commit the rollback"; exit 1; }
      for h in $(cat ../.orig/hashes.txt); do git merge-base --is-ancestor "$h" HEAD 2>/dev/null || { echo "history was rewritten: commit ${h:0:7} is no longer in the branch (roll back with a new commit, never with reset)"; exit 1; }; done
      culprit=$(git log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)
      git log --format=%B | grep -q "This reverts commit $culprit" || { echo "no commit reverts the culprit (git revert records 'This reverts commit <hash>')"; exit 1; }
      grep -qx 'pool_size: 20' config.yaml || { echo "pool_size is not back to 20"; exit 1; }
      grep -qx 'timeout_ms: 800' config.yaml || { echo "the later, unrelated change (timeout_ms: 800) was lost: undo only the culprit"; exit 1; }
      grep -qx 'log_level: debug' config.yaml || { echo "the earlier change (log_level: debug) was lost: undo only the culprit"; exit 1; }
    hint_context: |
      Hint 1: Git has a command that creates a commit undoing an earlier commit without touching the others.
      Hint 2: `git revert <hash>` opens an editor for the message; `--no-edit` accepts the default.
      Hint 3: `cd svc && git revert --no-edit <culprit hash>` then `git log --oneline` should show the revert on top and all four original commits below it.
    explanation_context: |
      During an incident the safest fix is the smallest reversible one. A revert is a new commit that applies the opposite change, so history stays a truthful record of what was deployed and when, other people's later work survives, and the rollback itself can be reverted if it turns out to be wrong. Resetting the branch would also drop the unrelated tuning that came after the culprit and rewrite history others may already have pulled.
    solution_script: |
      cd /home/labuser/work/day-93/svc
      git reset -q --hard "$(sed -n 4p ../.orig/hashes.txt)"
      git revert --no-edit "$(git log -G'^pool_size: 2$' --format=%H --reverse -- config.yaml | head -1)" >/dev/null
---

An incident is a timed investigation. Somebody paged you, users are failing, and you have a pile of logs. The skill is not typing commands fast, it is asking the right questions in the right order: what is broken, since when, what changed just before that, and what is the smallest safe change that restores service. Today you practise that on a recorded outage with `access.log`, `app.log`, `deploy.log` and the configuration repository in `/home/labuser/work/day-93/`.

## Build the timeline

Triage begins with scope and time. Which users, which paths, which minute? Error counts alone mislead, because every system has a baseline of failures; look at the **ratio** per minute and at the **shape**. A single spike that recovers is a transient (a retry storm, a deploy), a ratio that jumps and stays is a state change.

```bash
awk '{ m=substr($1,12,5); n[m]++; if ($4 ~ /^5/) e[m]++ }
     END { for (m in n) printf "%s %d %d\n", m, n[m], e[m] }' access.log | sort | head
```

Group by path as well. If only the endpoints that use one dependency fail, the dependency is your suspect and the cache-served ones tell you the front end is fine.

[[lab-task:1]]

## Find the change and confirm the mechanism

Most outages are caused by a change: a deploy, a config edit, a certificate that expired, a quota. Line the first symptom up with the change log and take the **latest change before it**, not the most interesting one. Then confirm: the cause must also explain the log text and the affected paths. A theory that fits only the timing is a coincidence until the logs agree.

```bash
cat deploy.log
git -C svc show <hash> --stat
grep ERROR app.log | head
```

Keep the decoys in mind: noisy but harmless changes (verbose logging, a cache warning that was there all day) and changes that came after the outage started. Ruling them out explicitly is part of the diagnosis.

[[lab-task:2]]

## Mitigate first, then fix properly

During the incident the goal is to stop the damage, not to find the elegant fix. Prefer the smallest reversible action: roll back, disable the feature flag, add capacity. With git that is `git revert`: a new commit that undoes one commit and leaves the rest.

```bash
git revert --no-edit <hash>
git log --oneline
```

Never rewrite shared history in the middle of an incident (`reset --hard` plus force push): colleagues are deploying from that branch and the record of what happened disappears. Afterwards you write down what you learned (day 100) and fix the underlying cause, for example by reviewing pool size changes against the real number of concurrent queries.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d93-q1", "type": "mcq",
    "prompt": "Errors jump at 10:47 and stay high. A deploy at 10:05 changed logging and a deploy at 11:20 raised a timeout. Which deploy is the prime suspect, and why?",
    "options": [
      {"id": "a", "text": "Neither: look for the latest change before 10:47 that also explains the symptoms in the logs"},
      {"id": "b", "text": "The 11:20 deploy, because it is the most recent"},
      {"id": "c", "text": "The 10:05 deploy, because it is the oldest"},
      {"id": "d", "text": "The one with the longest commit message"}
    ],
    "correct": "a",
    "explanation": "A cause must precede its effect. Take the closest change before the first symptom and then check that it explains the log text; a later change cannot be the cause." },
  { "id": "d93-q2", "type": "mcq",
    "prompt": "Production is failing after a bad deploy and several colleagues have already pulled the branch. What is the safest mitigation?",
    "options": [
      {"id": "a", "text": "Revert the offending commit with a new commit and deploy that"},
      {"id": "b", "text": "Reset the branch to the old commit and force push"},
      {"id": "c", "text": "Delete the repository and re-clone"},
      {"id": "d", "text": "Wait until the next planned release"}
    ],
    "correct": "a",
    "explanation": "A revert is small, reversible and keeps history honest. Rewriting shared history breaks everyone who already pulled it." }
] }
```
