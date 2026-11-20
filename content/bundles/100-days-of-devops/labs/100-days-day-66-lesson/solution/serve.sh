cd /home/labuser/work/day-66
setsid python3 -m http.server 8066 --bind 127.0.0.1 --directory /home/labuser/work/day-66/www >/dev/null 2>&1 </dev/null &
sleep 1
