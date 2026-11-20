#!/bin/bash
D=/home/labuser/work/day-08
[ -s "$D/server.pid" ] && [ -s "$D/listener.txt" ] || exit 1
p=$(tr -d '[:space:]' < "$D/server.pid")
[[ "$p" =~ ^[0-9]+$ ]] || exit 1
ps -o args= -p "$p" 2>/dev/null | grep -q 'server\.sh' || exit 1
port=$(cat "$D/port")
name=""
for _ in 1 2 3 4 5 6 7 8; do
  name=$(ss -ltnp 2>/dev/null | awk -v want="127.0.0.1:$port" '$4==want' | grep -o 'users:(("[^"]*"' | sed 's/users:(("//; s/"$//' | head -1)
  [ -n "$name" ] && break
  sleep 0.5
done
[ -n "$name" ] || exit 1
[ "$(tr -d '[:space:]' < "$D/listener.txt")" = "$name" ]
