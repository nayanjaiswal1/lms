cd /home/labuser/work/day-97
awk -F, 'NR > 1 && $2 > max { max = $2 } END { printf "%.0f\n", max }' results.csv > /tmp/max97
knee=$(awk -F, -v m="$(cat /tmp/max97)" 'NR > 1 && $2 >= 0.75 * m { print $1; exit }' results.csv)
printf 'knee_concurrency=%s\nmax_rps=%s\n' "$knee" "$(cat /tmp/max97)" > knee.txt
