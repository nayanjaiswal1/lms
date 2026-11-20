#!/bin/bash
D=/home/labuser/work/day-07
crontab -l 2>/dev/null | grep -qE '^30 2 \* \* \* .*backup\.sh' || exit 1
line=$(crontab -l 2>/dev/null | grep -E '^\*/5 \* \* \* \* .*slow\.sh' | head -1)
[ -n "$line" ] || exit 1
cmd=$(echo "$line" | cut -d' ' -f6-)
rm -f "$D/slow.log"
env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" &
sleep 0.7
env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" &
wait
[ "$(wc -l < "$D/slow.log")" = 1 ]
