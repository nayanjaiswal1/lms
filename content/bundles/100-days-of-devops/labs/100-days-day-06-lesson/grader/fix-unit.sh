#!/bin/bash
D=/home/labuser/work/day-06
f=$D/broken.service
[ -s "$f" ] || exit 1
grep -qx "ExecStart=$D/hello.sh" "$f" || exit 1
grep -qE '^Restart=(on-failure|always|on-abnormal)$' "$f" || exit 1
grep -qE '^Description=Broken demo service$' "$f" || exit 1
out=$(systemd-analyze verify "$f" 2>&1) || exit 1
[ -z "$out" ]
