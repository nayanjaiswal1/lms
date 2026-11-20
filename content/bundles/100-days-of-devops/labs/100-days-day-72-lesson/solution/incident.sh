cd /home/labuser/work/day-72
start=$(grep 'Out of memory' syslog.log | head -1 | awk '{print $3}')
up=$(grep 'Out of memory' syslog.log | head -1 | sed -E 's/.*\(([^)]*)\).*/\1/')
path=$(awk -F'"' '{split($3,a," "); if (a[1] ~ /^5/) { split($2,r," "); c[r[2]]++ } } END { m=0; for (p in c) if (c[p] > m) { m=c[p]; best=p } print best }' access.log)
printf 'start=%s\nupstream=%s\npath=%s\n' "$start" "$up" "$path" > incident.txt