#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-08
mkdir -p "$D"
if [ ! -s "$D/port" ]; then
  p=$((20000 + RANDOM % 10000))
  echo "$p" > "$D/port"
  echo "$((p + 1))" > "$D/closedport"
  echo "tok$RANDOM$RANDOM" > "$D/.token"
fi
chmod +x "$D/server.sh"
