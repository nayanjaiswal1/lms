#!/bin/bash
D=/home/labuser/work/day-05
[ -s "$D/worker.pid" ] && [ -s "$D/.worker.token" ] || exit 1
p=$(tr -d '[:space:]' < "$D/worker.pid"); tok=$(cat "$D/.worker.token")
for _ in 1 2 3 4 5 6; do
  st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1)
  { [ -z "$st" ] || [ "$st" = Z ]; } && break
  sleep 1
done
[ -z "$st" ] || [ "$st" = Z ] || exit 1
grep -qx "TERM:$tok" "$D/worker.log"
