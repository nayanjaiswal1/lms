#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-01
mkdir -p "$D/maze" "$D/logs-copy/nested"
if [ ! -e "$D/.seeded" ]; then
  names=(alpha beta gamma delta omega sigma kappa theta)
  # one needle hidden four levels deep, plus decoy branches; names are random per session
  p="$D/maze"
  for i in 1 2 3 4; do p="$p/${names[RANDOM % 8]}-$RANDOM"; done
  mkdir -p "$p"
  echo "you found it" > "$p/needle.txt"
  for i in 1 2 3 4 5; do
    q="$D/maze/${names[RANDOM % 8]}-$RANDOM/${names[RANDOM % 8]}-$RANDOM"
    mkdir -p "$q"
    echo "decoy" > "$q/decoy.txt"
  done
  head -c 5000 /dev/zero | tr '\0' 'a' > "$D/logs-copy/app1.log"
  head -c 5000 /dev/zero | tr '\0' 'b' > "$D/logs-copy/app2.log"
  head -c 200  /dev/zero | tr '\0' 'c' > "$D/logs-copy/db.log"
  head -c 8000 /dev/zero | tr '\0' 'd' > "$D/logs-copy/web.log"
  head -c 5000 /dev/zero | tr '\0' 'e' > "$D/logs-copy/notes.txt"
  head -c 3000 /dev/zero | tr '\0' 'f' > "$D/logs-copy/nested/old.log"
  touch -d '45 days ago' "$D/logs-copy/app1.log"
  touch -d '5 days ago'  "$D/logs-copy/app2.log"
  touch -d '60 days ago' "$D/logs-copy/db.log"
  touch -d '90 days ago' "$D/logs-copy/web.log"
  touch -d '50 days ago' "$D/logs-copy/notes.txt"
  touch -d '35 days ago' "$D/logs-copy/nested/old.log"
  touch "$D/.seeded"
fi
