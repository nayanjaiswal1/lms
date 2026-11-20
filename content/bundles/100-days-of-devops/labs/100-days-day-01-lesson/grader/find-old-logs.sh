#!/bin/bash
D=/home/labuser/work/day-01
[ -f "$D/old-logs.txt" ] || exit 1
want=$(find "$D/logs-copy" -type f -name '*.log' -size +1k -mtime +30 | sort)
got=$(while read -r l; do [ -z "$l" ] && continue; [[ "$l" == /* ]] || l="$D/$l"; realpath -m "$l"; done < "$D/old-logs.txt" | sort)
[ -n "$want" ] && [ "$want" = "$got" ]
