want=$(du -s /home/labuser/work/storeroom/*/ 2>/dev/null | sort -n | tail -1 | awk '{print $2}' | xargs -r basename)
[ -n "$want" ] && [ "$(tr -d '[:space:]' < /home/labuser/work/answers/biggest-dir.txt)" = "$want" ]
