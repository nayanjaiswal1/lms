a=/home/labuser/work/answers
[ "$(tr -d '[:space:]' < $a/failed-unit.txt)" = brewbot.service ] &&
[ "$(tr -d '[:space:]' < $a/restarts.txt)" = 3 ]
