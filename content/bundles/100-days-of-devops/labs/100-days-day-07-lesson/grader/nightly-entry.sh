#!/bin/bash
D=/home/labuser/work/day-07
line=$(crontab -l 2>/dev/null | grep -E '^30 2 \* \* \* .*backup\.sh' | head -1)
[ -n "$line" ] || exit 1
cmd=$(echo "$line" | cut -d' ' -f6-)
rm -f "$D/backup.log"
env -i PATH=/usr/bin:/bin HOME=/home/labuser /bin/sh -c "$cmd" || exit 1
grep -qx 'backup ok' "$D/backup.log"
