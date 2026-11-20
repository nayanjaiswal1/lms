#!/bin/bash
D=/home/labuser/work/day-06
f=$D/hello.service
[ -s "$f" ] || exit 1
grep -qE '^Description=.+' "$f" || exit 1
grep -qx "ExecStart=$D/hello.sh" "$f" || exit 1
grep -qx 'Restart=on-failure' "$f" || exit 1
grep -qx 'WantedBy=multi-user.target' "$f" || exit 1
[ -x "$D/hello.sh" ] || exit 1
out=$(systemd-analyze verify "$f" 2>&1) || exit 1
[ -z "$out" ]
