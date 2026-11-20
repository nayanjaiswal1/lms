w=/home/labuser/work
want=$(awk '{print $1}' $w/logbook/access.log | sort | uniq -c | sort -rn | head -1 | awk '{print $2}')
[ "$(tr -d '[:space:]' < $w/answers/top-ip.txt)" = "$want" ]
