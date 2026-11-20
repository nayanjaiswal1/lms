D=/home/labuser/work/day-72
F=$D/incident.txt
[ -s "$F" ] || exit 1
for f in access.log app.jsonl syslog.log; do cmp -s "$D/$f" "$D/.orig/$f" || exit 1; done   # evidence untouched
want_start=$(grep 'Out of memory' "$D/.orig/syslog.log" | head -1 | awk '{print $3}')
want_up=$(grep 'Out of memory' "$D/.orig/syslog.log" | head -1 | sed -E 's/.*\(([^)]*)\).*/\1/')
want_path=$(awk -F'"' '{split($3,a," "); if (a[1] ~ /^5/) { split($2,r," "); c[r[2]]++ } } END { m=0; for (p in c) if (c[p] > m) { m=c[p]; best=p } print best }' "$D/.orig/access.log")
[ -n "$want_start" ] && [ -n "$want_up" ] && [ -n "$want_path" ] || exit 1
[ "$(grep -c . "$F")" = 3 ] || exit 1
grep -qx "start=$want_start" "$F" && grep -qx "upstream=$want_up" "$F" && grep -qx "path=$want_path" "$F"
