d=/home/labuser/work/scripts/reports
for n in 1 2 3 4 5; do [ "$(cat $d/report-$n.txt)" = "Report $n" ] || exit 1; done
