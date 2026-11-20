cd /home/labuser/work/day-05
./worker.sh &
sleep 1
kill "$(cat worker.pid)"
sleep 1
