#!/bin/bash
S=/home/labuser/work/day-10/health.sh
[ -x "$S" ] || exit 1
T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
printf 'a=1\nstatus=ok\nb=2\n' > "$T/good"
printf 'status=okay\nstatus=fail\n' > "$T/bad"
"$S" "$T/good" >"$T/out" 2>&1; [ $? = 0 ] || exit 1
[ ! -s "$T/out" ] || exit 1
"$S" "$T/bad" >/dev/null 2>&1; [ $? = 1 ] || exit 1
"$S" "$T/nothere" >/dev/null 2>&1; [ $? = 2 ]
