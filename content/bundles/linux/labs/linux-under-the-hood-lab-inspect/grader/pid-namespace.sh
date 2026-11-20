want=$(readlink /proc/self/ns/pid | tr -dc '0-9')
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/answers/pidns.txt)" = "$want" ]
