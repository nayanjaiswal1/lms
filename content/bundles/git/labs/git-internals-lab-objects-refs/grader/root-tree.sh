r=/home/labuser/work/vault
want="$(git -C $r rev-parse 'HEAD^{tree}')"
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/tree.txt)" = "$want" ]
