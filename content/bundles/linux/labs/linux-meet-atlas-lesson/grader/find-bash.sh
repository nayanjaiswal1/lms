p=$(tr -d '[:space:]' < /home/labuser/work/answers/bash-path.txt)
[ -x "$p" ] && [ "$(basename "$p")" = bash ]
