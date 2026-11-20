r=/home/labuser/work/vault
[ "$(tr -d '[:space:]' < /home/labuser/work/tree.txt)" = "$(git -C $r rev-parse 'HEAD^{tree}')" ]
