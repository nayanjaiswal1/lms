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
