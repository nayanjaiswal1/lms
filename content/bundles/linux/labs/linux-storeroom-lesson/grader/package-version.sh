[ "$(tr -d '[:space:]' < /home/labuser/work/answers/bash-version.txt)" = "$(dpkg-query -W -f='${Version}' bash)" ]
