#!/bin/bash
D=/home/labuser/work/day-02
[ -s "$D/access.log" ] && [ -f "$D/errors.txt" ] || exit 1
want=$(awk '$9 ~ /^5[0-9][0-9]$/' "$D/access.log" | sort)
[ -n "$want" ] && [ "$want" = "$(sort "$D/errors.txt")" ]
