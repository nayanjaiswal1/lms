[ -f /home/labuser/work/incident/.incident-started ] &&
! pgrep -u labuser -f '^bash /home/labuser/work/incident/bin/brewbot-worker$' >/dev/null
