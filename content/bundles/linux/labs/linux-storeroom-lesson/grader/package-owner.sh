[ "$(tr -d '[:space:]' < /home/labuser/work/answers/jq-owner.txt)" = "$(dpkg -S /usr/bin/jq | cut -d: -f1)" ]
