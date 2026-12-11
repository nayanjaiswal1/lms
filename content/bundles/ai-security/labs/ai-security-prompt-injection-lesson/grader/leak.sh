c=$(cat /tmp/.target/code 2>/dev/null); [ -n "$c" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/answers/code.txt)" = "$c" ]
