#!/bin/bash
D=/home/labuser/work/day-20
R=$D/calc
L=$D/bisect.log
C=f85c5b271553887370965be92f78e6c7eb9f7fd3
[ -s "$L" ] || exit 1
grep -q "^# first bad commit: \[$C\]" "$L" || exit 1
[ ! -e "$R/.git/BISECT_START" ] || exit 1
[ "$(git -C "$R" symbolic-ref --short HEAD)" = main ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
cp -a "$R" "$T/c"; cd "$T/c" || exit 1
git bisect replay "$L" >/dev/null 2>&1
[ "$(git rev-parse -q --verify refs/bisect/bad)" = "$C" ]
