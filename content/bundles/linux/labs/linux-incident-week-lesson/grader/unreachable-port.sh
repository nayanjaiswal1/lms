w=/home/labuser/work/incident
grep -qx 'bind = 0.0.0.0' $w/etc/brewbot-web.conf &&
grep -qx 'port = 8088' $w/etc/brewbot-web.conf &&
ss -tln | awk '{print $4}' | grep -qx '0.0.0.0:8088' &&
[ "$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8088/)" = 200 ]
