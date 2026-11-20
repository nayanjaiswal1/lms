#!/bin/bash
D=/home/labuser/work/day-02
[ -s "$D/access.log" ] && [ -f "$D/bytes.txt" ] || exit 1
want=$(awk '$9 == 200 { s += $10 } END { print s + 0 }' "$D/access.log")
[ "$(tr -d '[:space:]' < "$D/bytes.txt")" = "$want" ]
