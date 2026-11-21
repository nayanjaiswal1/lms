w=/home/labuser/work
want=$(awk '{print $1}' $w/logbook/access.log 2>/dev/null | sort | uniq -c | sort -rn | head -1 | awk '{print $2}')
[ -n "$want" ] && [ "$(tr -d '[:space:]' < $w/answers/top-ip.txt)" = "$want" ]
