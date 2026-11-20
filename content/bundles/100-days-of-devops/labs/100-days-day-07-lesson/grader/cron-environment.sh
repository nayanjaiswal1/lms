#!/bin/bash
D=/home/labuser/work/day-07
[ -x "$D/report.sh" ] || exit 1
rm -f "$D/report.out"
env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$D/report.sh" || exit 1
[ -s "$D/report.out" ] || exit 1
[ "$(cat "$D/report.out")" = "$("$D/bin/mytool")" ]
