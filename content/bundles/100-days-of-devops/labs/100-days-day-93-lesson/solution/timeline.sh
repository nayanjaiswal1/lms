cd /home/labuser/work/day-93
awk '{ m=substr($1,12,5); n[m]++; if ($4 ~ /^5/) e[m]++ } END { for (m in n) print m, n[m], e[m]+0 }' access.log | sort > /tmp/permin.txt
# last minute that is below 20 percent, the next one is where the outage starts
last_ok=$(awk '$3*5 < $2 {m=$1} END {print m}' /tmp/permin.txt)
first=$(awk -v l="$last_ok" '$1 > l {print $1; exit}' /tmp/permin.txt)
eps=$(awk -v f="$first" '{ m=substr($1,12,5); if (m >= f) { n[$3]++; if ($4 ~ /^5/) e[$3]++ } } END { for (p in n) if (e[p]*5 >= n[p]) print p }' access.log | sort | paste -sd, -)
printf 'first_bad_minute=%s\nbad_endpoints=%s\n' "$first" "$eps" > timeline.txt
