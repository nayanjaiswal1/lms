want=$(du -s /home/labuser/work/storeroom/*/ | sort -n | tail -1 | awk '{print $2}' | xargs basename)
[ "$(tr -d '[:space:]' < /home/labuser/work/answers/biggest-dir.txt)" = "$want" ]
