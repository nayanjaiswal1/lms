r=/home/labuser/work/notes
[ "$(tr -d '[:space:]' < /home/labuser/work/first.txt)" = "$(git -C $r rev-list --max-parents=0 HEAD)" ]
