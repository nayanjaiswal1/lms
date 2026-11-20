setsid sleep 4000 &
p=$!
sleep 0.3
kill -STOP $p
echo $p > /home/labuser/work/day-05/stopped.pid
sleep 0.3
