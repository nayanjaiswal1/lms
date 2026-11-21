r=/home/labuser/work/notes
want="$(git -C $r rev-list --max-parents=0 HEAD)"
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/first.txt)" = "$want" ]
