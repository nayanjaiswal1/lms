l=/home/labuser/work/incident/var/log/brewbot
[ -f $l/debug.log ] && [ ! -s $l/debug.log ] && [ -s $l/app.log ]
