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
