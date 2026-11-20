#!/bin/bash
D=/home/labuser/work/day-02
[ -s "$D/access.log" ] && [ -f "$D/top-ips.txt" ] || exit 1
want=$(cut -d' ' -f1 "$D/access.log" | sort | uniq -c | sort -rn | head -3 | awk '{print $2}')
got=$(awk 'NF{print $NF}' "$D/top-ips.txt")
[ "$want" = "$got" ]
