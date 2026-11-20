w=/home/labuser/work/incident
$w/bin/brewbot-check >/dev/null 2>&1 && grep -qx 'port = 8080' $w/etc/brewbot.conf && grep -qx 'workers = 4' $w/etc/brewbot.conf
