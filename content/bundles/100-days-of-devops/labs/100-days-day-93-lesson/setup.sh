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
