#!/bin/bash
D=/home/labuser/work/day-04
[ -f "$D/suid.txt" ] || exit 1
want=$(find "$D/bin-audit" -type f -perm -4000 -printf '%f\n' | sort)
[ -n "$want" ] && [ "$want" = "$(grep . "$D/suid.txt" | xargs -n1 basename | sort)" ]
