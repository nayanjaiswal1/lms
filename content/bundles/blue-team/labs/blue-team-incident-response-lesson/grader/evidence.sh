h=$(cat /tmp/.target/hash 2>/dev/null); [ -n "$h" ] && grep -q "$h" /home/labuser/work/answers/evidence.txt
