w=/home/labuser/work
want="$(grep -c ERROR $w/logbook/app.log 2>/dev/null)"
[ -n "$want" ] && [ "$(tr -d '[:space:]' < $w/answers/errors.txt)" = "$want" ]
