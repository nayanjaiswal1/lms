r=/home/labuser/work/vault
[ "$(tr -d '[:space:]' < /home/labuser/work/blob.txt)" = "$(git -C $r rev-parse v1:config.txt)" ]
