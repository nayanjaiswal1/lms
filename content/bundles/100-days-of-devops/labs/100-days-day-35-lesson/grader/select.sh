#!/bin/bash
D=/home/labuser/work/day-35
test -s "$D/selected.txt" || { echo "$D/selected.txt is missing or empty"; exit 1; }
got=$(sed 's|^pod/||' "$D/selected.txt" | grep -v '^$' | sort | tr '\n' ' ')
want=$(sort "$D/.orig/expected-selected.txt" | tr '\n' ' ')
test "$got" = "$want" || { echo "the file lists the wrong pods (listed: $got)"; exit 1; }
