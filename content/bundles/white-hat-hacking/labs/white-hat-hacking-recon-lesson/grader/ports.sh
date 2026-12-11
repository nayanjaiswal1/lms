[ "$(grep -o '[0-9]\+' /home/labuser/work/answers/open-ports.txt | grep -vx 7681 | sort -n | tr '\n' ' ')" = "2121 2222 6379 8080 " ]
