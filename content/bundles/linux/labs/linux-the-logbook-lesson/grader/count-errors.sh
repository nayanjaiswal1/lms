w=/home/labuser/work
[ "$(tr -d '[:space:]' < $w/answers/errors.txt)" = "$(grep -c ERROR $w/logbook/app.log)" ]
