#!/bin/bash
D=/home/labuser/work/day-08
[ -s "$D/ports.txt" ] || exit 1
o=$(cat "$D/port"); c=$(cat "$D/closedport")
ok=0
for _ in 1 2 3 4 5 6; do
  nc -z -w 1 127.0.0.1 "$o" 2>/dev/null && { ok=1; break; }
  sleep 0.5
done
[ "$ok" = 1 ] || exit 1
nc -z -w 1 127.0.0.1 "$c" 2>/dev/null && exit 1
[ "$(sed 's/[[:space:]]\+/ /g; s/ $//' "$D/ports.txt")" = "$(printf '%s open\n%s closed' "$o" "$c")" ]
