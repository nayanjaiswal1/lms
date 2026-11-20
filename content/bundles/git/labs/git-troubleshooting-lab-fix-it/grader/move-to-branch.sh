r=/home/labuser/work/fixit
[ "$(git -C $r log --format=%s -2 feature/report 2>/dev/null | paste -sd,)" = "Add report totals,Add report header" ] &&
[ "$(git -C $r rev-parse main)" = "$(git -C $r rev-parse origin/main)" ] &&
[ "$(git -C $r rev-parse --abbrev-ref HEAD)" = main ] &&
[ ! -f $r/report.txt ]
