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
