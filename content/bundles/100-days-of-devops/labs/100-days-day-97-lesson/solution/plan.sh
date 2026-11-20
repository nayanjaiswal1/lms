cd /home/labuser/work/day-97
max=$(awk -F, 'NR > 1 && $2 > m { m = $2 } END { print m }' results.csv)
n=$(awk -v m="$max" 'BEGIN { x = 300 / (m * 0.7); n = int(x); if (n < x) n++; print n }')
printf 'instances=%s\nheadroom_percent=30\n' "$n" > plan.txt