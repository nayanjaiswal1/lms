r=/home/labuser/work/notes
[ "$(cat $r/report.txt)" = "Quarterly report: revenue up 12 percent" ] &&
[ -z "$(git -C $r status --porcelain)" ]
