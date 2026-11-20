#!/bin/bash
L=/home/labuser/work/day-11/legacy
A=/home/labuser/work/day-11/answers.txt
[ "$(git -C "$L" rev-parse HEAD)" = 280907a6b87be84c9b78343b9bd9756903179adb ] || exit 1
[ -f "$A" ] || exit 1
w1=$(git -C "$L" log --diff-filter=A --format=%H -- retry.conf)
w2=$(git -C "$L" rev-list --count --author=Bob HEAD)
w3=$(git -C "$L" log -1 --format=%s -- app.sh)
[ -n "$w1" ] && [ -n "$w3" ] || exit 1
[ "$(wc -l < "$A")" = 3 ] || exit 1
grep -qxF "added-retry=$w1" "$A" && grep -qxF "bob-commits=$w2" "$A" && grep -qxF "last-app-change=$w3" "$A"
