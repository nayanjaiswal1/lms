! pgrep -u labuser -f '^sleep 3002$' >/dev/null &&
[ "$(tr -d '[:space:]' < /home/labuser/work/answers/signal.txt)" = 15 ]
