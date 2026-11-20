cd /home/labuser/work/day-05
./stubborn.sh &
sleep 1
kill "$(cat stubborn.pid)"
sleep 1
kill -9 "$(cat stubborn.pid)"
sleep 1