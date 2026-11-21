r=/home/labuser/work/vault
want="$(git -C $r rev-parse v1:config.txt)"
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/blob.txt)" = "$want" ]
