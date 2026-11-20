cd /home/labuser/work/day-08
setsid ./server.sh >/dev/null 2>&1 &
echo $! > server.pid
sleep 1
port=$(cat port)
ss -ltnp | awk -v want="127.0.0.1:$port" '$4==want' | grep -o 'users:(("[^"]*"' | sed 's/users:(("//; s/"$//' | head -1 > listener.txt
